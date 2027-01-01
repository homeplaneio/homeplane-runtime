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
	"bytes"
	"context"
	"encoding/json"
	"time"

	resourceapi "k8s.io/api/resource/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/source"

	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"

	"github.com/homeplaneio/homeplane-runtime/contract"
)

// defaultResync is how often an allocated claim is re-polled when the
// provider does not override it. Vendor events (nudges) remain the fast
// path; the resync is the safety net for missed pushes and poll-only
// transports.
const defaultResync = 30 * time.Second

// A ResolvedDevice is one allocated device plus its published slice
// attributes (the slices are the inventory).
type ResolvedDevice struct {
	Result resourceapi.DeviceRequestAllocationResult
	Attrs  map[resourceapi.QualifiedName]resourceapi.DeviceAttribute
}

// Kind is the device's homeplane.io/kind attribute.
func (d ResolvedDevice) Kind() contract.Kind {
	return contract.Kind(d.StringAttr(contract.AttrKind))
}

// ID is the device's homeplane.io/id attribute.
func (d ResolvedDevice) ID() string { return d.StringAttr(contract.AttrID) }

// Address is the device's homeplane.io/address attribute.
func (d ResolvedDevice) Address() string { return d.StringAttr(contract.AttrAddress) }

// StringAttr reads a string attribute by name ("" when absent).
func (d ResolvedDevice) StringAttr(name string) string {
	if a, ok := d.Attrs[resourceapi.QualifiedName(name)]; ok && a.StringValue != nil {
		return *a.StringValue
	}
	return ""
}

// IntAttr reads an integer attribute by name.
func (d ResolvedDevice) IntAttr(name string) (int64, bool) {
	if a, ok := d.Attrs[resourceapi.QualifiedName(name)]; ok && a.IntValue != nil {
		return *a.IntValue, true
	}
	return 0, false
}

// Health is a device's reachability outcome for one read.
type Health struct {
	// Reachable builds the Reachable condition (True/False).
	Reachable bool
	// Reason overrides the condition reason (defaults:
	// "Reachable"/"NotReachable").
	Reason string
	// Message is the optional condition message (e.g. the fetch error).
	Message string
	// Conditions, when non-nil, replaces the built-in Reachable condition
	// entirely — for providers publishing richer condition sets (e.g.
	// homematic's Reachable + LowBattery with Unknown states). A zero
	// LastTransitionTime is stamped with now.
	Conditions []metav1.Condition
}

// A StatusReader builds one allocated device's flat contract payload.
// The reader owns the full payload including the "kind" and "address"
// keys (which provider identifier serves as address is a per-provider
// convention). prev is the previously published payload (nil on first
// publish) so the reader implements its own carry semantics — providers
// genuinely differ there (a button publishes its press store even when
// the reachability poll fails; a motion sensor forces motion=false on an
// unobservable input), so the library never auto-carries.
//
// An error means "no payload could be built at all" (e.g. the device is
// not in the live inventory): the device is skipped this round and
// retried on the next resync, keeping its previous published status.
type StatusReader interface {
	ReadStatus(ctx context.Context, dev ResolvedDevice, prev contract.Data) (contract.Data, Health, error)
}

// StatusReaderFunc adapts a function to StatusReader.
type StatusReaderFunc func(ctx context.Context, dev ResolvedDevice, prev contract.Data) (contract.Data, Health, error)

// ReadStatus implements StatusReader.
func (f StatusReaderFunc) ReadStatus(ctx context.Context, dev ResolvedDevice, prev contract.Data) (contract.Data, Health, error) {
	return f(ctx, dev, prev)
}

// ClaimStatusOptions tune the generic claim-status controller.
type ClaimStatusOptions struct {
	// Resync is the periodic re-poll interval. Default: 30 seconds.
	Resync time.Duration
	// Watches are extra trigger sources beyond the ResourceClaim watch
	// and the Nudger, e.g. WatchAddressedObject for MR-driven re-polls.
	Watches []WatchSource
}

// SetupClaimStatus adds a controller that writes live device state into
// the status of ResourceClaims allocated against the driver. The payload
// is the vendor-neutral flat device contract built by the reader. It
// always returns a Nudger; providers without push events simply never
// call it.
//
// RBAC: needs get/list/watch on resourceclaims and update/patch on
// resourceclaims/status.
func SetupClaimStatus(mgr ctrl.Manager, o controller.Options, d Driver, reader StatusReader, opts ClaimStatusOptions) (*Nudger, error) {
	if opts.Resync <= 0 {
		opts.Resync = defaultResync
	}
	r := &claimReconciler{
		kube:   mgr.GetClient(),
		driver: d,
		reader: reader,
		resync: opts.Resync,
		log:    o.Logger.WithValues("controller", "dra/claimstatus"),
	}

	nudger := newNudger()
	b := ctrl.NewControllerManagedBy(mgr).
		Named("dra-claimstatus").
		WithOptions(o.ForControllerRuntime()).
		For(&resourceapi.ResourceClaim{}).
		WatchesRawSource(source.Channel(nudger.events, nudger.mapper(mgr.GetClient(), d)))
	for _, w := range opts.Watches {
		b = w(mgr, d, b)
	}
	return nudger, b.Complete(r)
}

type claimReconciler struct {
	kube   client.Client
	driver Driver
	reader StatusReader
	resync time.Duration
	log    logging.Logger
}

func (r *claimReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	claim := &resourceapi.ResourceClaim{}
	if err := r.kube.Get(ctx, req.NamespacedName, claim); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	if claim.Status.Allocation == nil {
		return ctrl.Result{}, nil
	}

	changed := false
	ours := false
	for _, res := range claim.Status.Allocation.Devices.Results {
		if res.Driver != r.driver.Name() {
			continue
		}
		ours = true
		status, err := r.deviceStatus(ctx, res, prevData(claim, res))
		if err != nil {
			r.log.Debug("cannot build device status", "claim", req.NamespacedName, "device", res.Device, "error", err)
			continue
		}
		if mergeDeviceStatus(claim, status) {
			changed = true
		}
	}
	if !ours {
		return ctrl.Result{}, nil
	}
	// Requeue for the periodic safety resync even when nothing changed,
	// so the claim keeps tracking the device without relying on events.
	if !changed {
		return ctrl.Result{RequeueAfter: r.resync}, nil
	}
	return ctrl.Result{RequeueAfter: r.resync}, errors.Wrap(r.kube.Status().Update(ctx, claim), "cannot update ResourceClaim status")
}

// resolve finds the allocated device's slice attributes: the published
// ResourceSlices are the inventory.
func (r *claimReconciler) resolve(ctx context.Context, res resourceapi.DeviceRequestAllocationResult) (ResolvedDevice, error) {
	slices := &resourceapi.ResourceSliceList{}
	if err := r.kube.List(ctx, slices, client.MatchingLabels{r.driver.PoolLabel(): res.Pool}); err != nil {
		return ResolvedDevice{}, errors.Wrap(err, "cannot list ResourceSlices")
	}
	for i := range slices.Items {
		for _, d := range slices.Items[i].Spec.Devices {
			if d.Name == res.Device {
				return ResolvedDevice{Result: res, Attrs: d.Attributes}, nil
			}
		}
	}
	return ResolvedDevice{}, errors.Errorf("device %s not in any %s slice", res.Device, res.Pool)
}

// deviceStatus builds the AllocatedDeviceStatus for one allocation
// result: resolve the device from its slice, have the reader build the
// payload and health, and assemble the conditions.
func (r *claimReconciler) deviceStatus(ctx context.Context, res resourceapi.DeviceRequestAllocationResult, prev contract.Data) (*resourceapi.AllocatedDeviceStatus, error) {
	dev, err := r.resolve(ctx, res)
	if err != nil {
		return nil, err
	}

	payload, health, err := r.reader.ReadStatus(ctx, dev, prev)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return &resourceapi.AllocatedDeviceStatus{
		Driver:     res.Driver,
		Pool:       res.Pool,
		Device:     res.Device,
		Conditions: health.conditions(metav1.Now()),
		Data:       &runtime.RawExtension{Raw: data},
	}, nil
}

func (h Health) conditions(now metav1.Time) []metav1.Condition {
	if h.Conditions != nil {
		out := make([]metav1.Condition, len(h.Conditions))
		copy(out, h.Conditions)
		for i := range out {
			if out[i].LastTransitionTime.IsZero() {
				out[i].LastTransitionTime = now
			}
		}
		return out
	}
	reachable := metav1.Condition{
		Type: contract.ConditionReachable, Status: metav1.ConditionTrue, Reason: "Reachable", LastTransitionTime: now,
	}
	if !h.Reachable {
		reachable.Status = metav1.ConditionFalse
		reachable.Reason = "NotReachable"
	}
	if h.Reason != "" {
		reachable.Reason = h.Reason
	}
	reachable.Message = h.Message
	return []metav1.Condition{reachable}
}

// mergeDeviceStatus inserts or replaces the entry for the device and
// reports whether anything changed. LastTransitionTime is carried over
// for conditions whose status did not flip, so repeated merges converge.
func mergeDeviceStatus(claim *resourceapi.ResourceClaim, status *resourceapi.AllocatedDeviceStatus) bool {
	for i := range claim.Status.Devices {
		d := &claim.Status.Devices[i]
		if d.Driver != status.Driver || d.Pool != status.Pool || d.Device != status.Device {
			continue
		}
		for j := range status.Conditions {
			for k := range d.Conditions {
				if d.Conditions[k].Type == status.Conditions[j].Type && d.Conditions[k].Status == status.Conditions[j].Status {
					status.Conditions[j].LastTransitionTime = d.Conditions[k].LastTransitionTime
				}
			}
		}
		if equalDeviceStatus(d, status) {
			return false
		}
		claim.Status.Devices[i] = *status
		return true
	}
	claim.Status.Devices = append(claim.Status.Devices, *status)
	return true
}

// prevData returns the previously published data payload for one
// allocation result, or nil when there is none (or it does not parse).
func prevData(claim *resourceapi.ResourceClaim, res resourceapi.DeviceRequestAllocationResult) contract.Data {
	for i := range claim.Status.Devices {
		d := &claim.Status.Devices[i]
		if d.Driver != res.Driver || d.Pool != res.Pool || d.Device != res.Device || d.Data == nil {
			continue
		}
		out := contract.Data{}
		if err := json.Unmarshal(d.Data.Raw, &out); err != nil {
			return nil
		}
		return out
	}
	return nil
}

func equalDeviceStatus(a, b *resourceapi.AllocatedDeviceStatus) bool {
	if len(a.Conditions) != len(b.Conditions) {
		return false
	}
	for i := range a.Conditions {
		if a.Conditions[i].Type != b.Conditions[i].Type || a.Conditions[i].Status != b.Conditions[i].Status {
			return false
		}
	}
	var ar, br []byte
	if a.Data != nil {
		ar = a.Data.Raw
	}
	if b.Data != nil {
		br = b.Data.Raw
	}
	return bytes.Equal(ar, br)
}
