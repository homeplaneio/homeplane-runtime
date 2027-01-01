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

package contract

// A Kind is a homeplane device kind: the value of the homeplane.io/kind
// slice attribute and the claim data's "kind" field. The Home API XR kind
// is the capitalized form.
type Kind string

// The homeplane device kinds.
const (
	KindLight          Kind = "light"
	KindSwitch         Kind = "switch"
	KindCover          Kind = "cover"
	KindThermostat     Kind = "thermostat"
	KindWallThermostat Kind = "wallthermostat"
	KindContact        Kind = "contact"
	KindButton         Kind = "button"
	KindBattery        Kind = "battery"
	KindSmartMeter     Kind = "smartmeter"
	KindSolar          Kind = "solar"
	KindMotionSensor   Kind = "motionsensor"
	KindCamera         Kind = "camera"
	KindPanel          Kind = "panel"
	KindWaterHeater    Kind = "waterheater"
	KindGasMeter       Kind = "gasmeter"
	KindEvCharger      Kind = "evcharger"
	KindSensor         Kind = "sensor"
	KindWeather        Kind = "weather"
	KindWashingMachine Kind = "washingmachine"
	KindDryer          Kind = "dryer"
	KindDishwasher     Kind = "dishwasher"
	KindCoffeeMaker    Kind = "coffeemaker"
	KindWarmingDrawer  Kind = "warmingdrawer"
	KindArchive        Kind = "archive"
	KindCollection     Kind = "collection"
)

// Kinds lists every kind in a stable order (the kinds.json / fields order).
func Kinds() []Kind {
	out := make([]Kind, len(kindOrder))
	copy(out, kindOrder)
	return out
}

// Known reports whether k is a contract kind.
func Known(k Kind) bool {
	_, ok := kindShapes[k]
	return ok
}
