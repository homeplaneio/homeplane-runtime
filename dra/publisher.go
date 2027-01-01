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
	"reflect"
	"sort"
	"strings"
	"time"

	resourceapi "k8s.io/api/resource/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"
)

// PublisherOptions tune the generic publisher.
type PublisherOptions struct {
	// Resync is the periodic republish interval. Default: 1 minute.
	Resync time.Duration
	// RetainWindow, when > 0, enables the restart warmup: until the
	// publisher has been running this long, devices already published in
	// slices but absent from the snapshot are retained (union by device
	// name), so a fresh provider with no discovery history cannot shrink
	// the pool. Providers whose discovery is lossy (e.g. govee's UDP
	// multicast scan) set this to their unseen-grace period.
	RetainWindow time.Duration
}

// A Publisher keeps ResourceSlices in sync with an Inventory. It is a
// controller-runtime Runnable: it publishes on a fixed interval and on
// Trigger. It owns chunking to the per-slice device limit, pool
// generation bookkeeping, the unchanged no-op check, stale-slice
// deletion, and the never-wipe rule for empty snapshots.
//
// RBAC: needs create/update/patch/delete + get/list/watch on
// resourceslices.
type Publisher struct {
	kube    client.Client
	driver  Driver
	inv     Inventory
	log     logging.Logger
	resync  time.Duration
	retain  time.Duration
	trigger chan struct{}
	started time.Time
}

// NewPublisher returns a Publisher reconciling the driver's slices from
// the inventory.
func NewPublisher(kube client.Client, d Driver, inv Inventory, log logging.Logger, opts PublisherOptions) *Publisher {
	if opts.Resync <= 0 {
		opts.Resync = time.Minute
	}
	return &Publisher{
		kube:    kube,
		driver:  d,
		inv:     inv,
		log:     log,
		resync:  opts.Resync,
		retain:  opts.RetainWindow,
		trigger: make(chan struct{}, 1),
	}
}

// Trigger requests an immediate republish (coalesced). Discoverers call
// it after each round so slices follow discovery without waiting out the
// resync interval.
func (p *Publisher) Trigger() {
	select {
	case p.trigger <- struct{}{}:
	default:
	}
}

// Start implements manager.Runnable.
func (p *Publisher) Start(ctx context.Context) error {
	tick := time.NewTicker(p.resync)
	defer tick.Stop()
	for {
		if err := p.Publish(ctx); err != nil && ctx.Err() == nil {
			p.log.Info("publishing ResourceSlices failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		case <-p.trigger:
		}
	}
}

// Publish takes one snapshot and reconciles every pool in it. Pools
// absent from the snapshot are left untouched (a vanished gateway
// session's slices linger rather than break allocations).
func (p *Publisher) Publish(ctx context.Context) error {
	pools, err := p.inv.Snapshot(ctx)
	if err != nil {
		return errors.Wrap(err, "cannot snapshot inventory")
	}
	now := time.Now()
	if p.started.IsZero() {
		p.started = now
	}
	var firstErr error
	for _, pool := range pools {
		if err := p.publishPool(ctx, pool, now); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (p *Publisher) publishPool(ctx context.Context, pi PoolInventory, now time.Time) error {
	devices := sortedByName(pi.Devices)

	// Never publish an empty inventory: one missed discovery round (or an
	// unread provider config) must not wipe the slices and any
	// allocations. Stale devices linger until discovery sees something.
	if len(devices) == 0 {
		p.log.Debug("empty inventory, keeping existing ResourceSlices", "pool", pi.Pool)
		return nil
	}

	existing := &resourceapi.ResourceSliceList{}
	if err := p.kube.List(ctx, existing, client.MatchingLabels{p.driver.PoolLabel(): pi.Pool}); err != nil {
		return errors.Wrap(err, "cannot list ResourceSlices")
	}
	sort.Slice(existing.Items, func(i, j int) bool { return existing.Items[i].Name < existing.Items[j].Name })

	// A fresh publisher has no discovery history: within the retain
	// window, keep every already-published device even if the snapshot
	// has not found it yet, so a restart cannot shrink the pool.
	if p.retain > 0 && now.Sub(p.started) < p.retain {
		devices = unionByName(devices, existing.Items)
	}

	// Chunk to the per-slice device limit.
	chunks := chunkDevices(devices)

	// Unchanged? Compare the flattened device list and slice count.
	current, generation := publishedState(existing.Items)
	if len(existing.Items) == len(chunks) && reflect.DeepEqual(current, devices) {
		return nil
	}

	generation++
	p.log.Info("publishing ResourceSlices", "pool", pi.Pool, "devices", len(devices), "slices", len(chunks), "generation", generation)

	for i, chunk := range chunks {
		if err := p.upsertSlice(ctx, pi.Pool, generation, i, len(chunks), chunk); err != nil {
			return err
		}
	}
	return p.deleteStaleSlices(ctx, pi.Pool, existing.Items, len(chunks))
}

// chunkDevices splits the device list to the per-slice device limit.
func chunkDevices(devices []resourceapi.Device) [][]resourceapi.Device {
	chunks := [][]resourceapi.Device{}
	for start := 0; start < len(devices); start += resourceapi.ResourceSliceMaxDevices {
		end := min(start+resourceapi.ResourceSliceMaxDevices, len(devices))
		chunks = append(chunks, devices[start:end])
	}
	return chunks
}

// publishedState flattens the existing slices into their device list and
// the highest pool generation.
func publishedState(existing []resourceapi.ResourceSlice) ([]resourceapi.Device, int64) {
	var devices []resourceapi.Device
	var generation int64
	for i := range existing {
		devices = append(devices, existing[i].Spec.Devices...)
		generation = max(generation, existing[i].Spec.Pool.Generation)
	}
	return devices, generation
}

func (p *Publisher) upsertSlice(ctx context.Context, pool string, generation int64, index, count int, devices []resourceapi.Device) error {
	slice := &resourceapi.ResourceSlice{
		ObjectMeta: metav1.ObjectMeta{
			Name:   p.driver.SliceName(pool, index),
			Labels: map[string]string{p.driver.PoolLabel(): pool},
		},
		Spec: resourceapi.ResourceSliceSpec{
			Driver: p.driver.Name(),
			Pool: resourceapi.ResourcePool{
				Name:               pool,
				Generation:         generation,
				ResourceSliceCount: int64(count),
			},
			AllNodes: ptr.To(true),
			Devices:  devices,
		},
	}
	got := &resourceapi.ResourceSlice{}
	err := p.kube.Get(ctx, client.ObjectKeyFromObject(slice), got)
	switch {
	case kerrors.IsNotFound(err):
		return errors.Wrap(p.kube.Create(ctx, slice), "cannot create ResourceSlice")
	case err != nil:
		return errors.Wrap(err, "cannot get ResourceSlice")
	default:
		got.Labels = slice.Labels
		got.Spec = slice.Spec
		return errors.Wrap(p.kube.Update(ctx, got), "cannot update ResourceSlice")
	}
}

// deleteStaleSlices removes slices beyond the current chunk count.
func (p *Publisher) deleteStaleSlices(ctx context.Context, pool string, existing []resourceapi.ResourceSlice, count int) error {
	for i := range existing {
		keep := false
		for j := range count {
			if existing[i].Name == p.driver.SliceName(pool, j) {
				keep = true
				break
			}
		}
		if !keep {
			if err := p.kube.Delete(ctx, &existing[i]); err != nil && !kerrors.IsNotFound(err) {
				return errors.Wrap(err, "cannot delete stale ResourceSlice")
			}
		}
	}
	return nil
}

// unionByName adds devices published in the existing slices that the
// given list is missing, keeping the list sorted by name.
func unionByName(devices []resourceapi.Device, existing []resourceapi.ResourceSlice) []resourceapi.Device {
	have := map[string]bool{}
	for _, d := range devices {
		have[d.Name] = true
	}
	for i := range existing {
		for _, d := range existing[i].Spec.Devices {
			if !have[d.Name] {
				have[d.Name] = true
				devices = append(devices, d)
			}
		}
	}
	sort.Slice(devices, func(i, j int) bool { return devices[i].Name < devices[j].Name })
	return devices
}

func sortedByName(devices []resourceapi.Device) []resourceapi.Device {
	out := make([]resourceapi.Device, len(devices))
	copy(out, devices)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// NormalizeVersion coerces vendor firmware strings into semver for the
// DRA version attribute type: leading zeros stripped, padded/truncated to
// three parts ("1.06.24" -> "1.6.24", "2" -> "2.0.0").
func NormalizeVersion(v string) string {
	parts := strings.Split(v, ".")
	for i, part := range parts {
		trimmed := strings.TrimLeft(part, "0")
		if trimmed == "" {
			trimmed = "0"
		}
		parts[i] = trimmed
	}
	for len(parts) < 3 {
		parts = append(parts, "0")
	}
	return strings.Join(parts[:3], ".")
}
