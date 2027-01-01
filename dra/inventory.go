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

	resourceapi "k8s.io/api/resource/v1"
	"k8s.io/utils/ptr"

	"github.com/homeplaneio/homeplane-runtime/contract"
)

// A PoolInventory is one pool's current device set. Most providers have a
// single static pool ("lan", "cloud", a gateway name); homematic has one
// pool per CCU session.
type PoolInventory struct {
	Pool    string
	Devices []resourceapi.Device
}

// An Inventory yields the current device snapshot. Implementations own
// HOW devices are found — mDNS browse, UDP scan with a grace window,
// gateway node enumeration, cloud account listing, CCU callbacks — and
// any in-round retention policy. An empty device list for a pool means "I
// know nothing right now": the publisher keeps that pool's existing
// slices untouched (the never-wipe rule), so one missed discovery round
// cannot break allocations.
type Inventory interface {
	Snapshot(ctx context.Context) ([]PoolInventory, error)
}

// SinglePool adapts the common one-static-pool case to Inventory.
func SinglePool(pool string, fn func(ctx context.Context) ([]resourceapi.Device, error)) Inventory {
	return singlePool{pool: pool, fn: fn}
}

type singlePool struct {
	pool string
	fn   func(ctx context.Context) ([]resourceapi.Device, error)
}

func (s singlePool) Snapshot(ctx context.Context) ([]PoolInventory, error) {
	devices, err := s.fn(ctx)
	if err != nil {
		return nil, err
	}
	return []PoolInventory{{Pool: s.pool, Devices: devices}}, nil
}

// A DeviceBuilder assembles one DRA device with typo-proof shared
// attribute names; vendor extras go through String/Int/Bool/Version under
// the provider's own qualified names.
type DeviceBuilder struct {
	name  string
	attrs map[resourceapi.QualifiedName]resourceapi.DeviceAttribute
}

// NewDevice starts a device with the given (already DNS-safe) name — see
// Driver.DeviceName / DeviceNameCompact.
func NewDevice(name string) *DeviceBuilder {
	return &DeviceBuilder{name: name, attrs: map[resourceapi.QualifiedName]resourceapi.DeviceAttribute{}}
}

// Kind sets the homeplane.io/kind attribute.
func (b *DeviceBuilder) Kind(k contract.Kind) *DeviceBuilder {
	return b.String(contract.AttrKind, string(k))
}

// ID sets the homeplane.io/id attribute.
func (b *DeviceBuilder) ID(id string) *DeviceBuilder { return b.String(contract.AttrID, id) }

// Address sets the homeplane.io/address attribute.
func (b *DeviceBuilder) Address(a string) *DeviceBuilder {
	return b.String(contract.AttrAddress, a)
}

// Model sets the homeplane.io/model attribute.
func (b *DeviceBuilder) Model(m string) *DeviceBuilder { return b.String(contract.AttrModel, m) }

// Room sets the homeplane.io/room attribute.
func (b *DeviceBuilder) Room(r string) *DeviceBuilder { return b.String(contract.AttrRoom, r) }

// Name sets the homeplane.io/name attribute.
func (b *DeviceBuilder) Name(n string) *DeviceBuilder { return b.String(contract.AttrName, n) }

// Interface sets the homeplane.io/interface attribute.
func (b *DeviceBuilder) Interface(i string) *DeviceBuilder {
	return b.String(contract.AttrInterface, i)
}

// Firmware sets the homeplane.io/firmware attribute as a version value,
// normalized to semver (see NormalizeVersion).
func (b *DeviceBuilder) Firmware(v string) *DeviceBuilder {
	return b.Version(contract.AttrFirmware, v)
}

// String sets a string attribute.
func (b *DeviceBuilder) String(name string, v string) *DeviceBuilder {
	b.attrs[resourceapi.QualifiedName(name)] = resourceapi.DeviceAttribute{StringValue: ptr.To(v)}
	return b
}

// Int sets an integer attribute.
func (b *DeviceBuilder) Int(name string, v int64) *DeviceBuilder {
	b.attrs[resourceapi.QualifiedName(name)] = resourceapi.DeviceAttribute{IntValue: ptr.To(v)}
	return b
}

// Bool sets a boolean attribute.
func (b *DeviceBuilder) Bool(name string, v bool) *DeviceBuilder {
	b.attrs[resourceapi.QualifiedName(name)] = resourceapi.DeviceAttribute{BoolValue: ptr.To(v)}
	return b
}

// Version sets a version attribute, normalizing the value to semver.
func (b *DeviceBuilder) Version(name string, v string) *DeviceBuilder {
	b.attrs[resourceapi.QualifiedName(name)] = resourceapi.DeviceAttribute{VersionValue: ptr.To(NormalizeVersion(v))}
	return b
}

// Build returns the assembled device.
func (b *DeviceBuilder) Build() resourceapi.Device {
	return resourceapi.Device{Name: b.name, Attributes: b.attrs}
}
