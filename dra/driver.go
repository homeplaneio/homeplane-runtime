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

// Package dra is the generic DRA driver side every homeplane provider
// shares: publishing discovered devices as ResourceSlices and writing
// live state into the status of allocated ResourceClaims. A provider
// supplies its Driver identity, an Inventory (how devices are found), and
// a StatusReader (how one device's live payload is built); everything
// else — slice chunking and generation bookkeeping, the claim reconcile
// skeleton, status merging, nudge plumbing — lives here.
package dra

import (
	"fmt"
	"strings"
)

// A Driver is a provider's DRA identity. Everything string-parametric
// (driver name, pool label, slice and device name prefixes) derives from
// the vendor prefix, so publisher and claim-status agree by construction.
type Driver struct {
	// Vendor is the short provider prefix, e.g. "shelly".
	Vendor string
}

// Name is the DRA driver name devices are published under, e.g.
// "shelly.homeplane.io". It matches the provider's API group so the
// homeplane registry resolves it to the provider.
func (d Driver) Name() string { return d.Vendor + ".homeplane.io" }

// PoolLabel is the label key marking ResourceSlices managed by this
// provider with their pool, e.g. "shelly.homeplane.io/pool".
func (d Driver) PoolLabel() string { return d.Name() + "/pool" }

// SliceName is the deterministic ResourceSlice name for one chunk of a
// pool, e.g. "shelly-lan-0".
func (d Driver) SliceName(pool string, index int) string {
	return fmt.Sprintf("%s-%s-%d", d.Vendor, pool, index)
}

// DeviceName builds a DNS-label-safe DRA device name by joining the parts
// with "-" and mapping every character outside [a-z0-9] to "-", e.g.
// shelly ("AABBCC", "switch:0") -> "shelly-aabbcc-switch-0".
//
// Device names are allocation-stable identity: a migrating provider MUST
// keep producing the exact names it published before, so pick the helper
// (or keep a provider-local one) that matches the existing bytes.
func (d Driver) DeviceName(parts ...string) string {
	raw := strings.ToLower(strings.Join(parts, "-"))
	return d.Vendor + "-" + strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			return r
		default:
			return '-'
		}
	}, raw)
}

// DeviceNameCompact builds a DNS-label-safe DRA device name by joining
// the parts and DROPPING every character outside [a-z0-9], e.g.
// govee ("31:79:F1:66:00:86:67:6D") -> "govee-3179f1660086676d".
func (d Driver) DeviceNameCompact(parts ...string) string {
	raw := strings.ToLower(strings.Join(parts, ""))
	return d.Vendor + "-" + strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			return r
		default:
			return -1
		}
	}, raw)
}
