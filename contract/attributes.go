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

// Package contract is the single source of truth for the homeplane device
// contract (see design/device-contract.md): the shared DRA slice attribute names,
// the device kinds, and each kind's flat claim-data payload. Providers,
// the allocator, and function-home-compose (via the generated kinds.json)
// all consume these definitions instead of their own string literals.
//
// This package deliberately depends on nothing beyond the standard
// library, so contract consumers never drag in controller-runtime.
package contract

// Shared DRA slice attribute names. Only static facts go into slices; live
// state never does. These names are common across all providers so claims
// select devices the same way regardless of vendor. Vendor-specific extras
// (e.g. shelly's component or gen) stay in the provider under its own
// qualified names.
const (
	// AttrKind is the homeplane device kind, one of the Kind constants.
	AttrKind = "homeplane.io/kind"
	// AttrID is the vendor's stable device id.
	AttrID = "homeplane.io/id"
	// AttrAddress is the identifier used as the MR external-name (an IP,
	// a device id, a channel address — whatever the provider keys on).
	AttrAddress = "homeplane.io/address"
	// AttrModel is the vendor model name or SKU.
	AttrModel = "homeplane.io/model"
	// AttrFirmware is the device firmware, normalized to semver.
	AttrFirmware = "homeplane.io/firmware"
	// AttrRoom is the device's room when the vendor knows it.
	AttrRoom = "homeplane.io/room"
	// AttrName is the device's human-readable vendor name when known.
	AttrName = "homeplane.io/name"
	// AttrInterface is the vendor transport/interface when one gateway
	// serves several (e.g. homematic's BidCos vs HmIP).
	AttrInterface = "homeplane.io/interface"
)

// Claim-data payload keys every kind carries alongside its fields.
const (
	// KeyKind is the payload's device kind field.
	KeyKind = "kind"
	// KeyAddress is the payload's device address field (= AttrAddress or
	// AttrID per provider convention; it matches the MR external-name).
	KeyAddress = "address"
)

// Claim condition types providers publish on allocated devices.
const (
	// ConditionReachable reports whether the device currently answers.
	ConditionReachable = "Reachable"
	// ConditionLowBattery reports a battery device's low-battery flag.
	ConditionLowBattery = "LowBattery"
)
