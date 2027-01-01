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
	"encoding/json"
	"testing"

	resourceapi "k8s.io/api/resource/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"

	"github.com/homeplaneio/homeplane-runtime/contract"
)

func allocatedClaim(name string, d Driver, pool, device string) *resourceapi.ResourceClaim {
	return &resourceapi.ResourceClaim{
		ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: name},
		Status: resourceapi.ResourceClaimStatus{
			Allocation: &resourceapi.AllocationResult{
				Devices: resourceapi.DeviceAllocationResult{
					Results: []resourceapi.DeviceRequestAllocationResult{{
						Request: "device", Driver: d.Name(), Pool: pool, Device: device,
					}},
				},
			},
		},
	}
}

func publishedSlice(d Driver, pool string, devices ...resourceapi.Device) *resourceapi.ResourceSlice {
	return &resourceapi.ResourceSlice{
		ObjectMeta: metav1.ObjectMeta{
			Name:   d.SliceName(pool, 0),
			Labels: map[string]string{d.PoolLabel(): pool},
		},
		Spec: resourceapi.ResourceSliceSpec{
			Driver:  d.Name(),
			Pool:    resourceapi.ResourcePool{Name: pool, Generation: 1, ResourceSliceCount: 1},
			Devices: devices,
		},
	}
}

func TestReconcileWritesClaimStatus(t *testing.T) {
	claim := allocatedClaim("kitchen", testDriver, "lan", "acme-aa")
	slice := publishedSlice(testDriver, "lan", lightDevice("acme-aa", "10.0.0.1"))
	kube := fake.NewClientBuilder().
		WithScheme(testScheme(t)).
		WithObjects(claim, slice).
		WithStatusSubresource(&resourceapi.ResourceClaim{}).
		Build()

	on := true
	r := &claimReconciler{
		kube:   kube,
		driver: testDriver,
		resync: defaultResync,
		log:    logging.NewNopLogger(),
		reader: StatusReaderFunc(func(_ context.Context, dev ResolvedDevice, _ contract.Data) (contract.Data, Health, error) {
			if dev.Address() != "10.0.0.1" {
				t.Errorf("resolved address = %q, want 10.0.0.1", dev.Address())
			}
			if dev.Kind() != contract.KindLight {
				t.Errorf("resolved kind = %q", dev.Kind())
			}
			d := contract.Data{contract.KeyKind: string(dev.Kind()), contract.KeyAddress: dev.Address()}
			if err := d.SetStatus(contract.LightStatus{Power: &on}); err != nil {
				return nil, Health{}, err
			}
			return d, Health{Reachable: true}, nil
		}),
	}

	res, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "default", Name: "kitchen"}})
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if res.RequeueAfter != defaultResync {
		t.Errorf("RequeueAfter = %v, want %v", res.RequeueAfter, defaultResync)
	}

	got := &resourceapi.ResourceClaim{}
	if err := kube.Get(context.Background(), types.NamespacedName{Namespace: "default", Name: "kitchen"}, got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(got.Status.Devices) != 1 {
		t.Fatalf("devices = %d, want 1", len(got.Status.Devices))
	}
	dev := got.Status.Devices[0]
	if dev.Driver != "acme.homeplane.io" || dev.Pool != "lan" || dev.Device != "acme-aa" {
		t.Errorf("device coords = %s/%s/%s", dev.Driver, dev.Pool, dev.Device)
	}
	if len(dev.Conditions) != 1 || dev.Conditions[0].Type != "Reachable" || dev.Conditions[0].Status != metav1.ConditionTrue {
		t.Errorf("conditions = %+v", dev.Conditions)
	}
	payload := map[string]any{}
	if err := json.Unmarshal(dev.Data.Raw, &payload); err != nil {
		t.Fatalf("Unmarshal data: %v", err)
	}
	if payload["kind"] != "light" || payload["address"] != "10.0.0.1" || payload["power"] != true {
		t.Errorf("payload = %v", payload)
	}
}

func TestReconcileSkipsForeignClaims(t *testing.T) {
	other := Driver{Vendor: "othervendor"}
	claim := allocatedClaim("kitchen", other, "lan", "othervendor-aa")
	kube := fake.NewClientBuilder().
		WithScheme(testScheme(t)).
		WithObjects(claim).
		WithStatusSubresource(&resourceapi.ResourceClaim{}).
		Build()

	r := &claimReconciler{
		kube: kube, driver: testDriver, resync: defaultResync, log: logging.NewNopLogger(),
		reader: StatusReaderFunc(func(context.Context, ResolvedDevice, contract.Data) (contract.Data, Health, error) {
			t.Fatal("reader called for a foreign claim")
			return nil, Health{}, nil
		}),
	}
	res, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "default", Name: "kitchen"}})
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if res.RequeueAfter != 0 {
		t.Errorf("foreign claim requeued after %v, want 0", res.RequeueAfter)
	}
}

func TestReconcileReaderErrorKeepsPreviousStatus(t *testing.T) {
	claim := allocatedClaim("kitchen", testDriver, "lan", "acme-aa")
	prev, _ := json.Marshal(map[string]any{"kind": "light", "address": "10.0.0.1", "power": true})
	claim.Status.Devices = []resourceapi.AllocatedDeviceStatus{{
		Driver: testDriver.Name(), Pool: "lan", Device: "acme-aa",
		Conditions: []metav1.Condition{{Type: "Reachable", Status: metav1.ConditionTrue, Reason: "Reachable", LastTransitionTime: metav1.Now()}},
		Data:       &runtime.RawExtension{Raw: prev},
	}}
	slice := publishedSlice(testDriver, "lan", lightDevice("acme-aa", "10.0.0.1"))
	kube := fake.NewClientBuilder().
		WithScheme(testScheme(t)).
		WithObjects(claim, slice).
		WithStatusSubresource(&resourceapi.ResourceClaim{}).
		Build()

	r := &claimReconciler{
		kube: kube, driver: testDriver, resync: defaultResync, log: logging.NewNopLogger(),
		reader: StatusReaderFunc(func(context.Context, ResolvedDevice, contract.Data) (contract.Data, Health, error) {
			return nil, Health{}, errors.New("device not in live inventory")
		}),
	}
	if _, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "default", Name: "kitchen"}}); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	got := &resourceapi.ResourceClaim{}
	if err := kube.Get(context.Background(), types.NamespacedName{Namespace: "default", Name: "kitchen"}, got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	payload := map[string]any{}
	if err := json.Unmarshal(got.Status.Devices[0].Data.Raw, &payload); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if payload["power"] != true {
		t.Errorf("previous payload lost on reader error: %v", payload)
	}
}

func TestReconcilePassesPrevData(t *testing.T) {
	claim := allocatedClaim("kitchen", testDriver, "lan", "acme-aa")
	prev, _ := json.Marshal(map[string]any{"kind": "light", "address": "10.0.0.1", "lastMotionSeq": 7})
	claim.Status.Devices = []resourceapi.AllocatedDeviceStatus{{
		Driver: testDriver.Name(), Pool: "lan", Device: "acme-aa",
		Data: &runtime.RawExtension{Raw: prev},
	}}
	slice := publishedSlice(testDriver, "lan", lightDevice("acme-aa", "10.0.0.1"))
	kube := fake.NewClientBuilder().
		WithScheme(testScheme(t)).
		WithObjects(claim, slice).
		WithStatusSubresource(&resourceapi.ResourceClaim{}).
		Build()

	var gotSeq int64
	r := &claimReconciler{
		kube: kube, driver: testDriver, resync: defaultResync, log: logging.NewNopLogger(),
		reader: StatusReaderFunc(func(_ context.Context, dev ResolvedDevice, prev contract.Data) (contract.Data, Health, error) {
			gotSeq, _ = prev.Int64("lastMotionSeq")
			return contract.Data{contract.KeyKind: "light", contract.KeyAddress: dev.Address()}, Health{Reachable: true}, nil
		}),
	}
	if _, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "default", Name: "kitchen"}}); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if gotSeq != 7 {
		t.Errorf("prev lastMotionSeq = %d, want 7", gotSeq)
	}
}

func TestMergeDeviceStatusConvergence(t *testing.T) {
	claim := &resourceapi.ResourceClaim{}
	data, _ := json.Marshal(map[string]any{"power": true})
	status := func() *resourceapi.AllocatedDeviceStatus {
		return &resourceapi.AllocatedDeviceStatus{
			Driver: "acme.homeplane.io", Pool: "lan", Device: "acme-aa",
			Conditions: []metav1.Condition{{Type: "Reachable", Status: metav1.ConditionTrue, Reason: "Reachable", LastTransitionTime: metav1.Now()}},
			Data:       &runtime.RawExtension{Raw: data},
		}
	}
	if !mergeDeviceStatus(claim, status()) {
		t.Fatal("first merge reported no change")
	}
	if mergeDeviceStatus(claim, status()) {
		t.Fatal("identical merge reported a change")
	}
	flipped := status()
	flipped.Conditions[0].Status = metav1.ConditionFalse
	if !mergeDeviceStatus(claim, flipped) {
		t.Fatal("condition flip reported no change")
	}
}

func TestHealthConditions(t *testing.T) {
	now := metav1.Now()

	got := Health{Reachable: true}.conditions(now)
	if len(got) != 1 || got[0].Status != metav1.ConditionTrue || got[0].Reason != "Reachable" {
		t.Errorf("reachable conditions = %+v", got)
	}

	got = Health{Reachable: false, Reason: "FetchFailed", Message: "boom"}.conditions(now)
	if got[0].Status != metav1.ConditionFalse || got[0].Reason != "FetchFailed" || got[0].Message != "boom" {
		t.Errorf("unreachable conditions = %+v", got)
	}

	// A full override (homematic's Reachable + LowBattery) passes through,
	// zero transition times stamped.
	override := Health{Conditions: []metav1.Condition{
		{Type: "Reachable", Status: metav1.ConditionUnknown, Reason: "Unknown"},
		{Type: "LowBattery", Status: metav1.ConditionFalse, Reason: "NotLowBattery"},
	}}
	got = override.conditions(now)
	if len(got) != 2 || got[1].Type != "LowBattery" {
		t.Fatalf("override conditions = %+v", got)
	}
	for _, c := range got {
		if c.LastTransitionTime.IsZero() {
			t.Errorf("condition %s has zero LastTransitionTime", c.Type)
		}
	}
}
