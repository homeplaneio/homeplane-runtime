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
	"testing"
	"time"

	resourceapi "k8s.io/api/resource/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"

	"github.com/homeplaneio/homeplane-runtime/contract"
)

var testDriver = Driver{Vendor: "acme"}

func testScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatalf("AddToScheme: %v", err)
	}
	if err := resourceapi.AddToScheme(scheme); err != nil {
		t.Fatalf("resource AddToScheme: %v", err)
	}
	return scheme
}

func lightDevice(name, ip string) resourceapi.Device {
	return NewDevice(name).Kind(contract.KindLight).ID(name).Address(ip).Model("A1").Build()
}

func fixedInventory(devices ...resourceapi.Device) Inventory {
	return SinglePool("lan", func(context.Context) ([]resourceapi.Device, error) {
		return devices, nil
	})
}

func listSlices(t *testing.T, kube client.Client) []resourceapi.ResourceSlice {
	t.Helper()
	slices := &resourceapi.ResourceSliceList{}
	if err := kube.List(context.Background(), slices); err != nil {
		t.Fatalf("List: %v", err)
	}
	return slices.Items
}

func TestPublishCreatesSlice(t *testing.T) {
	kube := fake.NewClientBuilder().WithScheme(testScheme(t)).Build()
	p := NewPublisher(kube, testDriver, fixedInventory(lightDevice("acme-aa", "10.0.0.1")), logging.NewNopLogger(), PublisherOptions{})

	if err := p.Publish(context.Background()); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	slices := listSlices(t, kube)
	if len(slices) != 1 {
		t.Fatalf("got %d slices, want 1", len(slices))
	}
	s := slices[0]
	if s.Name != "acme-lan-0" {
		t.Errorf("slice name = %q, want acme-lan-0", s.Name)
	}
	if got := s.Labels["acme.homeplane.io/pool"]; got != "lan" {
		t.Errorf("pool label = %q, want lan", got)
	}
	if s.Spec.Driver != "acme.homeplane.io" {
		t.Errorf("driver = %q", s.Spec.Driver)
	}
	if s.Spec.Pool.Generation != 1 {
		t.Errorf("generation = %d, want 1", s.Spec.Pool.Generation)
	}
	if s.Spec.AllNodes == nil || !*s.Spec.AllNodes {
		t.Error("AllNodes not true")
	}
	if len(s.Spec.Devices) != 1 || s.Spec.Devices[0].Name != "acme-aa" {
		t.Errorf("devices = %+v", s.Spec.Devices)
	}
}

func TestPublishUnchangedIsNoOp(t *testing.T) {
	kube := fake.NewClientBuilder().WithScheme(testScheme(t)).Build()
	p := NewPublisher(kube, testDriver, fixedInventory(lightDevice("acme-aa", "10.0.0.1")), logging.NewNopLogger(), PublisherOptions{})

	for range 3 {
		if err := p.Publish(context.Background()); err != nil {
			t.Fatalf("Publish: %v", err)
		}
	}
	slices := listSlices(t, kube)
	if len(slices) != 1 || slices[0].Spec.Pool.Generation != 1 {
		t.Fatalf("generation = %d after unchanged republish, want 1", slices[0].Spec.Pool.Generation)
	}
}

func TestPublishBumpsGenerationOnChange(t *testing.T) {
	kube := fake.NewClientBuilder().WithScheme(testScheme(t)).Build()
	devices := []resourceapi.Device{lightDevice("acme-aa", "10.0.0.1")}
	inv := SinglePool("lan", func(context.Context) ([]resourceapi.Device, error) { return devices, nil })
	p := NewPublisher(kube, testDriver, inv, logging.NewNopLogger(), PublisherOptions{})

	if err := p.Publish(context.Background()); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	devices = append(devices, lightDevice("acme-bb", "10.0.0.2"))
	if err := p.Publish(context.Background()); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	slices := listSlices(t, kube)
	if len(slices) != 1 {
		t.Fatalf("got %d slices, want 1", len(slices))
	}
	if slices[0].Spec.Pool.Generation != 2 {
		t.Errorf("generation = %d, want 2", slices[0].Spec.Pool.Generation)
	}
	if len(slices[0].Spec.Devices) != 2 {
		t.Errorf("devices = %d, want 2", len(slices[0].Spec.Devices))
	}
}

func TestPublishEmptyInventoryKeepsSlices(t *testing.T) {
	kube := fake.NewClientBuilder().WithScheme(testScheme(t)).Build()
	devices := []resourceapi.Device{lightDevice("acme-aa", "10.0.0.1")}
	inv := SinglePool("lan", func(context.Context) ([]resourceapi.Device, error) { return devices, nil })
	p := NewPublisher(kube, testDriver, inv, logging.NewNopLogger(), PublisherOptions{})

	if err := p.Publish(context.Background()); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	// One lost discovery round must not wipe the slices.
	devices = nil
	if err := p.Publish(context.Background()); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if slices := listSlices(t, kube); len(slices) != 1 {
		t.Fatalf("empty inventory wiped slices: %d left, want 1", len(slices))
	}
}

func TestPublishRetainWindowKeepsPublishedDevices(t *testing.T) {
	kube := fake.NewClientBuilder().WithScheme(testScheme(t)).Build()
	full := fixedInventory(lightDevice("acme-aa", "10.0.0.1"), lightDevice("acme-bb", "10.0.0.2"))
	if err := NewPublisher(kube, testDriver, full, logging.NewNopLogger(), PublisherOptions{}).Publish(context.Background()); err != nil {
		t.Fatalf("seed Publish: %v", err)
	}

	// A restarted publisher that has only found one device yet must not
	// shrink the pool within its retain window...
	partial := fixedInventory(lightDevice("acme-aa", "10.0.0.1"))
	p := NewPublisher(kube, testDriver, partial, logging.NewNopLogger(), PublisherOptions{RetainWindow: time.Hour})
	if err := p.Publish(context.Background()); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	slices := listSlices(t, kube)
	if got := len(slices[0].Spec.Devices); got != 2 {
		t.Fatalf("retain window: %d devices, want 2", got)
	}

	// ...but one past the window publishes only what it sees.
	p2 := NewPublisher(kube, testDriver, partial, logging.NewNopLogger(), PublisherOptions{})
	if err := p2.Publish(context.Background()); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	slices = listSlices(t, kube)
	if got := len(slices[0].Spec.Devices); got != 1 {
		t.Fatalf("past retain window: %d devices, want 1", got)
	}
}

func TestPublishMultiPool(t *testing.T) {
	kube := fake.NewClientBuilder().WithScheme(testScheme(t)).Build()
	inv := inventoryFunc(func(context.Context) ([]PoolInventory, error) {
		return []PoolInventory{
			{Pool: "pc-ns-ccu3", Devices: []resourceapi.Device{lightDevice("acme-aa", "10.0.0.1")}},
			{Pool: "pc-ns-ccu2", Devices: []resourceapi.Device{lightDevice("acme-bb", "10.0.0.2")}},
		}, nil
	})
	p := NewPublisher(kube, testDriver, inv, logging.NewNopLogger(), PublisherOptions{})
	if err := p.Publish(context.Background()); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	slices := listSlices(t, kube)
	if len(slices) != 2 {
		t.Fatalf("got %d slices, want 2 (one per pool)", len(slices))
	}
	pools := map[string]bool{}
	for _, s := range slices {
		pools[s.Spec.Pool.Name] = true
	}
	if !pools["pc-ns-ccu3"] || !pools["pc-ns-ccu2"] {
		t.Fatalf("pools = %v", pools)
	}
}

type inventoryFunc func(ctx context.Context) ([]PoolInventory, error)

func (f inventoryFunc) Snapshot(ctx context.Context) ([]PoolInventory, error) { return f(ctx) }

func TestUnionByName(t *testing.T) {
	scanned := []resourceapi.Device{lightDevice("acme-aa", "10.0.0.1")}
	existing := []resourceapi.ResourceSlice{{Spec: resourceapi.ResourceSliceSpec{Devices: []resourceapi.Device{
		lightDevice("acme-aa", "10.0.0.1"),
		lightDevice("acme-bb", "10.0.0.2"),
	}}}}
	got := unionByName(scanned, existing)
	if len(got) != 2 {
		t.Fatalf("got %d devices, want 2", len(got))
	}
	if got[0].Name != "acme-aa" || got[1].Name != "acme-bb" {
		t.Fatalf("got %q, %q; want acme-aa, acme-bb", got[0].Name, got[1].Name)
	}
}

func TestNormalizeVersion(t *testing.T) {
	cases := map[string]string{
		"1.06.24": "1.6.24", // leading zeros are not semver
		"3.05.00": "3.5.0",
		"2":       "2.0.0",
		"1.2.3":   "1.2.3",
	}
	for in, want := range cases {
		if got := NormalizeVersion(in); got != want {
			t.Errorf("NormalizeVersion(%q) = %q, want %q", in, got, want)
		}
	}
}
