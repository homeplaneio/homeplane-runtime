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
	"testing"

	"github.com/homeplaneio/homeplane-runtime/contract"
)

func TestDriverNames(t *testing.T) {
	d := Driver{Vendor: "shelly"}
	if d.Name() != "shelly.homeplane.io" {
		t.Errorf("Name = %q", d.Name())
	}
	if d.PoolLabel() != "shelly.homeplane.io/pool" {
		t.Errorf("PoolLabel = %q", d.PoolLabel())
	}
	if got := d.SliceName("lan", 0); got != "shelly-lan-0" {
		t.Errorf("SliceName = %q", got)
	}
}

// The name helpers must reproduce the exact bytes the providers always
// published: device names are allocation-stable identity.
func TestDeviceNameMatchesShelly(t *testing.T) {
	d := Driver{Vendor: "shelly"}
	// shelly.DNSDeviceName("AABBCC", "switch:0") == "shelly-aabbcc-switch-0"
	if got := d.DeviceName("AABBCC", "switch:0"); got != "shelly-aabbcc-switch-0" {
		t.Errorf("DeviceName = %q, want shelly-aabbcc-switch-0", got)
	}
}

func TestDeviceNameCompactMatchesGovee(t *testing.T) {
	d := Driver{Vendor: "govee"}
	// govee.DNSDeviceName("31:79:F1:66:00:86:67:6D") == "govee-3179f1660086676d"
	if got := d.DeviceNameCompact("31:79:F1:66:00:86:67:6D"); got != "govee-3179f1660086676d" {
		t.Errorf("DeviceNameCompact = %q, want govee-3179f1660086676d", got)
	}
}

func TestDeviceBuilderAttributes(t *testing.T) {
	dev := NewDevice("acme-aa").
		Kind(contract.KindLight).
		ID("AA").
		Address("10.0.0.1").
		Model("H61B5").
		Firmware("1.06.24").
		Int("acme.homeplane.io/gen", 2).
		Build()
	if dev.Name != "acme-aa" {
		t.Errorf("name = %q", dev.Name)
	}
	if got := AttrString(dev, contract.AttrKind); got != "light" {
		t.Errorf("kind = %q", got)
	}
	if got := AttrString(dev, contract.AttrAddress); got != "10.0.0.1" {
		t.Errorf("address = %q", got)
	}
	if got := AttrString(dev, contract.AttrModel); got != "H61B5" {
		t.Errorf("model = %q", got)
	}
	if fw := dev.Attributes["homeplane.io/firmware"]; fw.VersionValue == nil || *fw.VersionValue != "1.6.24" {
		t.Errorf("firmware = %+v, want normalized 1.6.24", fw)
	}
	if gen, ok := AttrInt(dev, "acme.homeplane.io/gen"); !ok || gen != 2 {
		t.Errorf("gen = %d (%v)", gen, ok)
	}
}
