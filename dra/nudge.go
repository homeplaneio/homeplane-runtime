/*
Copyright 2026 The Homeplane Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package dra

import (
	"context"
	"sync/atomic"

	resourceapi "k8s.io/api/resource/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	xpmeta "github.com/crossplane/crossplane-runtime/v2/pkg/meta"

	"github.com/homeplaneio/homeplane-runtime/contract"
)

// A Nudger re-enqueues claims out of band, so vendor events reach rules
// at event latency instead of resync latency. Vendor event sources (a
// websocket monitor, a gateway callback server, a cloud poller) stay in
// the provider and call All or Devices.
type Nudger struct {
	events     chan event.GenericEvent
	allPending atomic.Bool
}

func newNudger() *Nudger {
	return &Nudger{events: make(chan event.GenericEvent, 64)}
}

// All re-enqueues every claim (the reconciler filters down to claims
// allocated against this driver). Calls are coalesced: an All already in
// flight absorbs further ones.
func (n *Nudger) All() {
	if !n.allPending.CompareAndSwap(false, true) {
		return
	}
	n.send("")
}

// Devices re-enqueues only the claims whose allocation references one of
// the named DRA devices (slice device names). Providers that can map a
// vendor event to a device compute its candidate name(s) and pass them
// here.
func (n *Nudger) Devices(names ...string) {
	for _, name := range names {
		n.send(name)
	}
}

// send enqueues one nudge event carrying the device name ("" = all).
// Non-blocking: with a full channel the nudge is dropped and the
// periodic resync covers it.
func (n *Nudger) send(name string) {
	obj := &metav1.PartialObjectMetadata{ObjectMeta: metav1.ObjectMeta{Name: name}}
	obj.SetGroupVersionKind(resourceapi.SchemeGroupVersion.WithKind("ResourceClaim"))
	select {
	case n.events <- event.GenericEvent{Object: obj}:
	default:
	}
}

// mapper turns a nudge event into reconcile requests: all claims for the
// coalesced All event, or the claims allocated to the named device.
func (n *Nudger) mapper(kube client.Client, d Driver) handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, obj client.Object) []reconcile.Request {
		if name := obj.GetName(); name != "" {
			return claimsForDevices(ctx, kube, d, map[string]bool{name: true})
		}
		n.allPending.Store(false)
		claims := &resourceapi.ResourceClaimList{}
		if err := kube.List(ctx, claims); err != nil {
			return nil
		}
		out := make([]reconcile.Request, 0, len(claims.Items))
		for i := range claims.Items {
			c := &claims.Items[i]
			out = append(out, reconcile.Request{NamespacedName: types.NamespacedName{Namespace: c.Namespace, Name: c.Name}})
		}
		return out
	})
}

// deviceNamesByAddress returns the names of this driver's slice devices
// whose homeplane.io/address attribute equals address.
func deviceNamesByAddress(ctx context.Context, kube client.Client, d Driver, address string) map[string]bool {
	slices := &resourceapi.ResourceSliceList{}
	if err := kube.List(ctx, slices, client.HasLabels{d.PoolLabel()}); err != nil {
		return nil
	}
	names := map[string]bool{}
	for i := range slices.Items {
		for _, dev := range slices.Items[i].Spec.Devices {
			if a, ok := dev.Attributes[resourceapi.QualifiedName(contract.AttrAddress)]; ok && a.StringValue != nil && *a.StringValue == address {
				names[dev.Name] = true
			}
		}
	}
	return names
}

// claimsForDevices returns reconcile requests for the claims whose
// allocation references one of this driver's named devices.
func claimsForDevices(ctx context.Context, kube client.Client, d Driver, names map[string]bool) []reconcile.Request {
	if len(names) == 0 {
		return nil
	}
	claims := &resourceapi.ResourceClaimList{}
	if err := kube.List(ctx, claims); err != nil {
		return nil
	}
	var out []reconcile.Request
	for i := range claims.Items {
		c := &claims.Items[i]
		if c.Status.Allocation == nil {
			continue
		}
		for _, res := range c.Status.Allocation.Devices.Results {
			if res.Driver == d.Name() && names[res.Device] {
				out = append(out, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(c)})
				break
			}
		}
	}
	return out
}

// A WatchSource adds an extra trigger source to the claim-status
// controller at setup time.
type WatchSource func(mgr ctrl.Manager, d Driver, b *builder.Builder) *builder.Builder

// WatchAddressedObject watches a managed-resource type and re-enqueues
// the claims allocated to the device whose homeplane.io/address slice
// attribute equals the MR's crossplane external-name. This closes the
// write-to-status gap: the moment an MR's observed state changes (e.g.
// right after the provider applied a spec), the matching claim re-polls
// the device instead of waiting out the resync interval.
func WatchAddressedObject(obj client.Object) WatchSource {
	return func(mgr ctrl.Manager, d Driver, b *builder.Builder) *builder.Builder {
		kube := mgr.GetClient()
		return b.Watches(obj, handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request {
			address := xpmeta.GetExternalName(o)
			if address == "" {
				return nil
			}
			return claimsForDevices(ctx, kube, d, deviceNamesByAddress(ctx, kube, d, address))
		}))
	}
}
