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
	"testing"
)

// The golden lists mirror function-home-compose's STATUS_FIELDS and
// DESIRED_FIELDS at extraction time. If a struct change breaks one of
// these, fn.py's vendored kinds.json must move in the same release.
func TestStatusFieldsGolden(t *testing.T) {
	golden := map[Kind][]string{
		KindLight:          {"power", "brightness", "color", "colorTemperature"},
		KindSwitch:         {"power"},
		KindCover:          {"position", "state"},
		KindThermostat:     {"currentTemperature", "setpoint", "mode", "valveLevel", "windowOpen"},
		KindWallThermostat: {"currentTemperature", "setpoint", "mode"},
		KindContact:        {"open"},
		KindButton:         {"lastEventChannel", "lastEventType", "lastEventSeq", "lastEventAt", "supportedEvents"},
		KindBattery:        {"mode", "soc", "state", "batteryPower", "gridPower", "solarPower", "capacity", "ratedCapacity", "temperature", "energyImported", "energyExported"},
		KindSmartMeter:     {"power", "powerA", "powerB", "powerC"},
		KindSolar:          {"power", "energyDaily", "energyTotal", "temperature", "gridVoltage", "gridFrequency", "producing"},
		KindMotionSensor:   {"motion", "lastMotionSeq", "lastMotionAt", "battery"},
		KindCamera:         {"pressed", "lastPressSeq", "lastPressAt", "streamSource", "battery"},
		KindPanel:          {"name", "lastNotifiedSeq", "lastButton", "lastButtonTag", "lastButtonSeq", "lastButtonAt"},
		KindWaterHeater:    {"currentTemperature", "setpoint", "setpointHigh", "setpointLow", "mode", "charging"},
		KindGasMeter:       {"power", "energyTodayKWh", "energyHeatingTodayKWh", "energyHotWaterTodayKWh", "flameOn", "burnerRuntimeMinutes"},
		KindEvCharger:      {"state", "vehicleConnected", "chargePower", "sessionEnergy", "energyTotal", "maxCurrentA"},
		KindSensor:         {"temperature", "humidity", "power", "energy"},
		KindWeather:        {"condition", "temperature", "humidity", "pressure", "windSpeed", "windBearing", "forecastDaily"},
		KindWashingMachine: {"connected", "operationState", "doorState", "power", "remainingSeconds", "programProgress", "activeProgram"},
		KindDryer:          {"connected", "operationState", "doorState", "power", "remainingSeconds", "programProgress", "activeProgram"},
		KindDishwasher:     {"connected", "operationState", "doorState", "power", "remainingSeconds", "programProgress", "activeProgram"},
		KindCoffeeMaker:    {"connected", "operationState", "doorState", "power", "remainingSeconds", "programProgress", "activeProgram"},
		KindWarmingDrawer:  {"connected", "operationState", "doorState", "power", "remainingSeconds", "programProgress", "activeProgram"},
		KindArchive:        {"healthy", "documentsCount", "documentsSizeMB", "trashDocumentsCount", "trashSizeMB", "lastDocumentAt", "lastDocumentAgeHours", "organizationName"},
		KindCollection:     {"tagName", "tagColor", "documentsCount", "backlog"},
	}
	if !reflect.DeepEqual(StatusFields, golden) {
		for k, want := range golden {
			if got := StatusFields[k]; !reflect.DeepEqual(got, want) {
				t.Errorf("StatusFields[%s] = %v, want %v", k, got, want)
			}
		}
		for k := range StatusFields {
			if _, ok := golden[k]; !ok {
				t.Errorf("unexpected kind %s in StatusFields", k)
			}
		}
	}
}

func TestDesiredFieldsGolden(t *testing.T) {
	golden := map[Kind][]string{
		KindLight:          {"power", "brightness", "color", "colorTemperature"},
		KindSwitch:         {"power", "timerSeconds"},
		KindCover:          {"position"},
		KindThermostat:     {"setpoint", "mode"},
		KindWallThermostat: {"setpoint", "mode"},
		KindBattery:        {"mode"},
		KindWaterHeater:    {"mode", "setpointHigh", "setpointLow", "charge"},
		KindEvCharger:      {"maxCurrentA"},
		KindPanel:          {"notification"},
		KindWashingMachine: {"power"},
		KindDryer:          {"power"},
		KindDishwasher:     {"power"},
		KindCoffeeMaker:    {"power"},
		KindWarmingDrawer:  {"power"},
	}
	if !reflect.DeepEqual(DesiredFields, golden) {
		for k, want := range golden {
			if got := DesiredFields[k]; !reflect.DeepEqual(got, want) {
				t.Errorf("DesiredFields[%s] = %v, want %v", k, got, want)
			}
		}
		for k := range DesiredFields {
			if _, ok := golden[k]; !ok {
				t.Errorf("unexpected settable kind %s in DesiredFields", k)
			}
		}
	}
}

func TestKindsCoverEveryShape(t *testing.T) {
	if len(Kinds()) != len(kindShapes) {
		t.Fatalf("kindOrder has %d kinds, kindShapes %d", len(Kinds()), len(kindShapes))
	}
	for _, k := range Kinds() {
		if !Known(k) {
			t.Errorf("kind %s in order but not in shapes", k)
		}
	}
}
