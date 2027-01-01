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

// Per-kind payload shapes. The <Kind>Status structs are the kind's claim
// data / XR status fields; the <Kind>Spec structs are the settable
// (desired) fields copied from the XR spec into the provider MR. Field
// order here IS the contract order published to kinds.json, so fn.py's
// STATUS_FIELDS/DESIRED_FIELDS stay stable. Every field is optional:
// pointers (or empty strings/slices) with omitempty, because a provider
// reports the subset its device has. reachable/lowBattery are claim
// conditions, not data fields, so they appear in no struct.

// RGB is a color in 0-255 channels.
type RGB struct {
	R int `json:"r"`
	G int `json:"g"`
	B int `json:"b"`
}

// LightStatus is the light kind's status payload.
type LightStatus struct {
	Power            *bool `json:"power,omitempty"`
	Brightness       *int  `json:"brightness,omitempty"`
	Color            *RGB  `json:"color,omitempty"`
	ColorTemperature *int  `json:"colorTemperature,omitempty"`
}

// LightSpec is the light kind's desired payload.
type LightSpec struct {
	Power            *bool `json:"power,omitempty"`
	Brightness       *int  `json:"brightness,omitempty"`
	Color            *RGB  `json:"color,omitempty"`
	ColorTemperature *int  `json:"colorTemperature,omitempty"`
}

// SwitchStatus is the switch kind's status payload.
type SwitchStatus struct {
	Power *bool `json:"power,omitempty"`
}

// SwitchSpec is the switch kind's desired payload.
type SwitchSpec struct {
	Power *bool `json:"power,omitempty"`
	// TimerSeconds arms a revert-to-off timer on each power-on write
	// (stairwell-light semantics). Absent or 0 turns on without a timer —
	// and cancels a running one, upgrading a timed on to a permanent on.
	TimerSeconds *int `json:"timerSeconds,omitempty"`
}

// CoverStatus is the cover kind's status payload.
type CoverStatus struct {
	Position *int   `json:"position,omitempty"`
	State    string `json:"state,omitempty"` // opening/closing/open/closed/stopped
}

// CoverSpec is the cover kind's desired payload.
type CoverSpec struct {
	Position *int `json:"position,omitempty"`
}

// ThermostatStatus is the thermostat (radiator/TRV) kind's status payload.
type ThermostatStatus struct {
	CurrentTemperature *float64 `json:"currentTemperature,omitempty"`
	Setpoint           *float64 `json:"setpoint,omitempty"`
	Mode               string   `json:"mode,omitempty"` // Auto/Manual/Boost
	ValveLevel         *int     `json:"valveLevel,omitempty"`
	WindowOpen         *bool    `json:"windowOpen,omitempty"`
}

// ThermostatSpec is the thermostat kind's desired payload.
type ThermostatSpec struct {
	Setpoint *float64 `json:"setpoint,omitempty"`
	Mode     string   `json:"mode,omitempty"`
}

// WallThermostatStatus is the wall-thermostat kind's status payload. It has
// no valveLevel: the wall unit is the room's controller, not a valve.
type WallThermostatStatus struct {
	CurrentTemperature *float64 `json:"currentTemperature,omitempty"`
	Setpoint           *float64 `json:"setpoint,omitempty"`
	Mode               string   `json:"mode,omitempty"`
}

// WallThermostatSpec is the wall-thermostat kind's desired payload.
type WallThermostatSpec struct {
	Setpoint *float64 `json:"setpoint,omitempty"`
	Mode     string   `json:"mode,omitempty"`
}

// ContactStatus is the contact (door/window) kind's status payload.
type ContactStatus struct {
	Open *bool `json:"open,omitempty"`
}

// ButtonStatus is the button kind's status payload. One DRA device per
// physical button device; the pressed key is lastEventChannel (1-based).
// lastEventSeq is monotonic across restarts and the rule idempotency key.
type ButtonStatus struct {
	LastEventChannel *int     `json:"lastEventChannel,omitempty"`
	LastEventType    string   `json:"lastEventType,omitempty"` // short/long/double/triple
	LastEventSeq     *int64   `json:"lastEventSeq,omitempty"`
	LastEventAt      string   `json:"lastEventAt,omitempty"` // RFC3339
	SupportedEvents  []string `json:"supportedEvents,omitempty"`
}

// BatteryStatus is the battery (home storage) kind's status payload.
// batteryPower > 0 charging; gridPower > 0 import.
type BatteryStatus struct {
	Mode           string   `json:"mode,omitempty"` // Auto/AI/Manual/Passive
	Soc            *int     `json:"soc,omitempty"`
	State          string   `json:"state,omitempty"` // charging/discharging/idle
	BatteryPower   *float64 `json:"batteryPower,omitempty"`
	GridPower      *float64 `json:"gridPower,omitempty"`
	SolarPower     *float64 `json:"solarPower,omitempty"`
	Capacity       *float64 `json:"capacity,omitempty"`
	RatedCapacity  *float64 `json:"ratedCapacity,omitempty"`
	Temperature    *float64 `json:"temperature,omitempty"`
	EnergyImported *float64 `json:"energyImported,omitempty"`
	EnergyExported *float64 `json:"energyExported,omitempty"`
}

// BatterySpec is the battery kind's desired payload.
type BatterySpec struct {
	Mode string `json:"mode,omitempty"`
}

// SmartMeterStatus is the smartmeter kind's status payload. power here is
// watts (observe-only kind), signed, + import.
type SmartMeterStatus struct {
	Power  *float64 `json:"power,omitempty"`
	PowerA *float64 `json:"powerA,omitempty"`
	PowerB *float64 `json:"powerB,omitempty"`
	PowerC *float64 `json:"powerC,omitempty"`
}

// SolarStatus is the solar (PV inverter/DTU) kind's status payload.
type SolarStatus struct {
	Power         *float64 `json:"power,omitempty"`
	EnergyDaily   *float64 `json:"energyDaily,omitempty"`
	EnergyTotal   *float64 `json:"energyTotal,omitempty"`
	Temperature   *float64 `json:"temperature,omitempty"`
	GridVoltage   *float64 `json:"gridVoltage,omitempty"`
	GridFrequency *float64 `json:"gridFrequency,omitempty"`
	Producing     *bool    `json:"producing,omitempty"`
}

// MotionSensorStatus is the motionsensor kind's status payload.
// lastMotionSeq is unique per event, increasing, and the rule idempotency
// key; motion is true while the vendor reports the alert live.
type MotionSensorStatus struct {
	Motion        *bool  `json:"motion,omitempty"`
	LastMotionSeq *int64 `json:"lastMotionSeq,omitempty"`
	LastMotionAt  string `json:"lastMotionAt,omitempty"`
	Battery       *int   `json:"battery,omitempty"`
}

// CameraStatus is the camera (video + doorbell) kind's status payload.
// streamSource is "<vendor>/<id>", the provider-media address.
type CameraStatus struct {
	Pressed      *bool  `json:"pressed,omitempty"`
	LastPressSeq *int64 `json:"lastPressSeq,omitempty"`
	LastPressAt  string `json:"lastPressAt,omitempty"`
	StreamSource string `json:"streamSource,omitempty"`
	Battery      *int   `json:"battery,omitempty"`
}

// Notification is the panel's one-shot desired notification. Rules set it
// with seq = the triggering event's id; the provider delivers exactly once
// per seq.
type Notification struct {
	Seq            string `json:"seq"`
	Title          string `json:"title"`
	Message        string `json:"message,omitempty"`
	Image          string `json:"image,omitempty"`
	Priority       string `json:"priority,omitempty"`
	Sound          string `json:"sound,omitempty"`
	URL            string `json:"url,omitempty"`
	TimeoutSeconds *int   `json:"timeoutSeconds,omitempty"`
	Tag            string `json:"tag,omitempty"`
}

// PanelStatus is the panel (wall display) kind's status payload.
type PanelStatus struct {
	Name            string `json:"name,omitempty"`
	LastNotifiedSeq string `json:"lastNotifiedSeq,omitempty"`
	LastButton      string `json:"lastButton,omitempty"`
	LastButtonTag   string `json:"lastButtonTag,omitempty"`
	LastButtonSeq   *int64 `json:"lastButtonSeq,omitempty"`
	LastButtonAt    string `json:"lastButtonAt,omitempty"`
}

// PanelSpec is the panel kind's desired payload.
type PanelSpec struct {
	Notification *Notification `json:"notification,omitempty"`
}

// WaterHeaterStatus is the waterheater (DHW) kind's status payload.
type WaterHeaterStatus struct {
	CurrentTemperature *float64 `json:"currentTemperature,omitempty"`
	Setpoint           *float64 `json:"setpoint,omitempty"`
	SetpointHigh       *float64 `json:"setpointHigh,omitempty"`
	SetpointLow        *float64 `json:"setpointLow,omitempty"`
	Mode               string   `json:"mode,omitempty"` // Off/Low/High/Program/OwnProgram
	Charging           *bool    `json:"charging,omitempty"`
}

// WaterHeaterSpec is the waterheater kind's desired payload.
type WaterHeaterSpec struct {
	Mode         string   `json:"mode,omitempty"`
	SetpointHigh *float64 `json:"setpointHigh,omitempty"`
	SetpointLow  *float64 `json:"setpointLow,omitempty"`
	Charge       *bool    `json:"charge,omitempty"`
}

// GasMeterStatus is the gasmeter kind's status payload. The today-counters
// are kWh-native and reset daily.
type GasMeterStatus struct {
	Power                  *float64 `json:"power,omitempty"`
	EnergyTodayKWh         *float64 `json:"energyTodayKWh,omitempty"`
	EnergyHeatingTodayKWh  *float64 `json:"energyHeatingTodayKWh,omitempty"`
	EnergyHotWaterTodayKWh *float64 `json:"energyHotWaterTodayKWh,omitempty"`
	FlameOn                *bool    `json:"flameOn,omitempty"`
	BurnerRuntimeMinutes   *int     `json:"burnerRuntimeMinutes,omitempty"`
}

// EvChargerStatus is the evcharger kind's status payload.
type EvChargerStatus struct {
	State            string   `json:"state,omitempty"` // OCPP ChargePointStatus, lower-camel
	VehicleConnected *bool    `json:"vehicleConnected,omitempty"`
	ChargePower      *float64 `json:"chargePower,omitempty"`
	SessionEnergy    *float64 `json:"sessionEnergy,omitempty"`
	EnergyTotal      *float64 `json:"energyTotal,omitempty"`
	MaxCurrentA      *int     `json:"maxCurrentA,omitempty"`
}

// EvChargerSpec is the evcharger kind's desired payload. maxCurrentA 0
// pauses charging.
type EvChargerSpec struct {
	MaxCurrentA *int `json:"maxCurrentA,omitempty"`
}

// SensorStatus is the sensor kind's status payload: observe-only numeric
// measurements, every field optional.
type SensorStatus struct {
	Temperature *float64 `json:"temperature,omitempty"`
	Humidity    *float64 `json:"humidity,omitempty"`
	Power       *float64 `json:"power,omitempty"`
	Energy      *float64 `json:"energy,omitempty"`
}

// ForecastDay is one entry of the weather kind's daily forecast.
type ForecastDay struct {
	Time                     string   `json:"time"`
	Condition                string   `json:"condition,omitempty"`
	Temperature              *float64 `json:"temperature,omitempty"`
	Templow                  *float64 `json:"templow,omitempty"`
	Precipitation            *float64 `json:"precipitation,omitempty"`
	PrecipitationProbability *float64 `json:"precipitationProbability,omitempty"`
	WindSpeed                *float64 `json:"windSpeed,omitempty"`
}

// WeatherStatus is the weather kind's status payload.
type WeatherStatus struct {
	Condition     string        `json:"condition,omitempty"`
	Temperature   *float64      `json:"temperature,omitempty"`
	Humidity      *float64      `json:"humidity,omitempty"`
	Pressure      *float64      `json:"pressure,omitempty"`
	WindSpeed     *float64      `json:"windSpeed,omitempty"`
	WindBearing   *float64      `json:"windBearing,omitempty"`
	ForecastDaily []ForecastDay `json:"forecastDaily,omitempty"`
}

// ApplianceStatus is the shared status payload of the Home Connect
// appliance kinds (washingmachine, dryer, dishwasher, coffeemaker,
// warmingdrawer).
// connected is claim DATA (the appliance's Home Connect link), not a
// condition; power is the observed BSH state STRING, distinct from the
// spec's boolean.
type ApplianceStatus struct {
	Connected        *bool  `json:"connected,omitempty"`
	OperationState   string `json:"operationState,omitempty"`
	DoorState        string `json:"doorState,omitempty"`
	Power            string `json:"power,omitempty"`
	RemainingSeconds *int   `json:"remainingSeconds,omitempty"`
	ProgramProgress  *int   `json:"programProgress,omitempty"`
	ActiveProgram    string `json:"activeProgram,omitempty"`
}

// ApplianceSpec is the appliance kinds' desired payload: power true=On,
// false=Standby/Off.
type ApplianceSpec struct {
	Power *bool `json:"power,omitempty"`
}

// ArchiveStatus is the archive (document archive, e.g. Papra) kind's
// status payload. Observe-only.
type ArchiveStatus struct {
	Healthy              *bool    `json:"healthy,omitempty"`
	DocumentsCount       *int     `json:"documentsCount,omitempty"`
	DocumentsSizeMB      *float64 `json:"documentsSizeMB,omitempty"`
	TrashDocumentsCount  *int     `json:"trashDocumentsCount,omitempty"`
	TrashSizeMB          *float64 `json:"trashSizeMB,omitempty"`
	LastDocumentAt       string   `json:"lastDocumentAt,omitempty"`
	LastDocumentAgeHours *float64 `json:"lastDocumentAgeHours,omitempty"`
	OrganizationName     string   `json:"organizationName,omitempty"`
}

// CollectionStatus is the collection (document tag/collection) kind's
// status payload. Observe-only.
type CollectionStatus struct {
	TagName        string `json:"tagName,omitempty"`
	TagColor       string `json:"tagColor,omitempty"`
	DocumentsCount *int   `json:"documentsCount,omitempty"`
	Backlog        *int   `json:"backlog,omitempty"`
}
