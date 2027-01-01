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

import (
	"reflect"
	"strings"
)

// kindShape ties a kind to its payload structs. A nil Spec means the kind
// is observe-only.
type kindShape struct {
	Status any
	Spec   any
}

// kindOrder is the stable kind order for kinds.json and Kinds().
var kindOrder = []Kind{
	KindLight, KindSwitch, KindCover, KindThermostat, KindWallThermostat,
	KindContact, KindButton, KindBattery, KindSmartMeter, KindSolar,
	KindMotionSensor, KindCamera, KindPanel, KindWaterHeater, KindGasMeter,
	KindEvCharger, KindSensor, KindWeather, KindWashingMachine, KindDryer,
	KindDishwasher, KindCoffeeMaker, KindWarmingDrawer, KindArchive,
	KindCollection,
}

var kindShapes = map[Kind]kindShape{
	KindLight:          {Status: LightStatus{}, Spec: LightSpec{}},
	KindSwitch:         {Status: SwitchStatus{}, Spec: SwitchSpec{}},
	KindCover:          {Status: CoverStatus{}, Spec: CoverSpec{}},
	KindThermostat:     {Status: ThermostatStatus{}, Spec: ThermostatSpec{}},
	KindWallThermostat: {Status: WallThermostatStatus{}, Spec: WallThermostatSpec{}},
	KindContact:        {Status: ContactStatus{}},
	KindButton:         {Status: ButtonStatus{}},
	KindBattery:        {Status: BatteryStatus{}, Spec: BatterySpec{}},
	KindSmartMeter:     {Status: SmartMeterStatus{}},
	KindSolar:          {Status: SolarStatus{}},
	KindMotionSensor:   {Status: MotionSensorStatus{}},
	KindCamera:         {Status: CameraStatus{}},
	KindPanel:          {Status: PanelStatus{}, Spec: PanelSpec{}},
	KindWaterHeater:    {Status: WaterHeaterStatus{}, Spec: WaterHeaterSpec{}},
	KindGasMeter:       {Status: GasMeterStatus{}},
	KindEvCharger:      {Status: EvChargerStatus{}, Spec: EvChargerSpec{}},
	KindSensor:         {Status: SensorStatus{}},
	KindWeather:        {Status: WeatherStatus{}},
	KindWashingMachine: {Status: ApplianceStatus{}, Spec: ApplianceSpec{}},
	KindDryer:          {Status: ApplianceStatus{}, Spec: ApplianceSpec{}},
	KindDishwasher:     {Status: ApplianceStatus{}, Spec: ApplianceSpec{}},
	KindCoffeeMaker:    {Status: ApplianceStatus{}, Spec: ApplianceSpec{}},
	KindWarmingDrawer:  {Status: ApplianceStatus{}, Spec: ApplianceSpec{}},
	KindArchive:        {Status: ArchiveStatus{}},
	KindCollection:     {Status: CollectionStatus{}},
}

// StatusFields maps each kind to its claim-data / XR-status field names in
// contract order. Derived from the <Kind>Status structs, so code and
// artifact cannot drift.
var StatusFields = buildFields(func(s kindShape) any { return s.Status })

// DesiredFields maps each settable kind to its XR-spec / MR-forProvider
// field names in contract order. Kinds absent here are observe-only.
var DesiredFields = buildFields(func(s kindShape) any { return s.Spec })

func buildFields(pick func(kindShape) any) map[Kind][]string {
	out := map[Kind][]string{}
	for k, shape := range kindShapes {
		v := pick(shape)
		if v == nil {
			continue
		}
		out[k] = jsonFieldNames(reflect.TypeOf(v))
	}
	return out
}

func jsonFieldNames(t reflect.Type) []string {
	names := make([]string, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		tag := t.Field(i).Tag.Get("json")
		name, _, _ := strings.Cut(tag, ",")
		if name == "" || name == "-" {
			continue
		}
		names = append(names, name)
	}
	return names
}
