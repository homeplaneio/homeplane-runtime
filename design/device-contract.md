# The Homeplane Device Contract

Status: accepted · 2027-01-01 · Christopher Haar

This is the normative contract every homeplane provider and the Home API
conform to: one set of flat, vendor-neutral field names that a device value
keeps across every layer it travels through.

## Background

A single value — a light's on/off, a thermostat's setpoint — appears in three
places. The provider writes it into the claim payload
(`ResourceClaim.status.devices[].data`), function-home-compose copies it into
the Home-API XR `status`, and on the way down the same name appears in the
provider MR's `spec.forProvider` / `status.atProvider`. With a dozen providers
and two dozen device kinds, letting each layer or vendor pick its own names
turns the compose function into a per-vendor translation table and makes every
new provider a naming negotiation. The contract removes that degree of freedom:
a field has exactly one name, and all three layers use it.

The contract is enforced in code, not by review. The
[`contract`](../contract/) package in this repo defines one Go struct per kind
and side (`LightStatus`, `ThermostatSpec`, …); field names derive from their
JSON tags, and [`kinds.json`](../kinds.json) is generated from those structs
(CI fails when they drift). Providers, the allocator and function-home-compose
consume these definitions instead of their own string literals. This document
is the human-readable face of the same contract: the rationale, the units, and
the per-kind tables.

## Goals

- One canonical name per field, across the claim payload, the XR status and
  the provider MR — for every kind and every vendor.
- Fixed units and ranges, so rules and metrics never convert.
- A conformance checklist a new provider can follow mechanically.
- It is not a goal to model every vendor feature: anything the neutral kinds
  cannot express stays in vendor-specific MRs.

## Core rules

1. **Flat, not nested.** The claim payload, the XR `status`, and the provider
   MR `spec.forProvider` / `status.atProvider` all use the **same flat field
   names**. There are no `thermostat.*` / `light.*` section wrappers (see
   Alternatives).

2. **One name per concept, everywhere.** A field has one canonical name across
   all three layers and all providers.

3. **`power` is the on/off boolean** on kinds with a settable on/off. Not `on`
   (an unquoted `on:` is a YAML 1.1 boolean and kubectl mangles the key), not
   `output`, not a string enum. On observe-only meter kinds (Sensor,
   SmartMeter, Solar, GasMeter) `power` means watts — those kinds never have an
   on/off spec, so the two meanings cannot collide. Kinds that have both a
   settable spec and power telemetry use prefixed names (`batteryPower`,
   `chargePower`) to keep `power` free.
   One deliberate exception: the BSH appliance kinds' *status* `power` is the
   observed Home Connect state **string** (`On` / `Standby` / `Off`) while
   their *spec* `power` stays a boolean (true = On) — the appliance reports
   three states but only accepts two.

4. **Common status fields.** Every kind's `status` carries `reachable` (bool)
   and, for battery devices, `lowBattery` (bool). These come from the claim
   `Reachable` / `LowBattery` conditions, not from `data`.

5. **Units are fixed:** temperature °C, brightness and position and valveLevel
   are percent `0–100` (integers), color channels `0–255`, color temperature
   in Kelvin, power W, energy Wh (kWh only where the vendor is kWh-native and
   the field name says so), pressure hPa, wind km/h, bearings degrees.

6. **Last writer wins.** Actuator MRs apply `spec` only when
   `metadata.generation` changes (tracked by
   `status.atProvider.appliedGeneration`); physical/app/schedule changes are
   observed into status and never reverted. `appliedGeneration` is an
   MR-internal field and is **not** part of the XR status or claim data.

7. **Vendor is derived, not declared.** The composite's backing vendor comes
   from the allocated claim's `devices[].driver`. No manifest names a brand.

8. **Sequences survive restarts.** Event fields (`lastEventSeq`,
   `lastMotionSeq`, `lastPressSeq`, `lastButtonSeq`) change exactly once per
   event, derive from a vendor event id where one exists, and are never
   replayed from vendor history after a provider restart — they are the rule
   idempotency keys.

## DRA attributes and claim payload keys

Slices carry **static facts only**, never live values, under shared attribute
names (`contract/attributes.go`): `homeplane.io/kind`, `homeplane.io/id`,
`homeplane.io/address`, `homeplane.io/model`, `homeplane.io/firmware`,
`homeplane.io/room`, `homeplane.io/name`, `homeplane.io/interface`.
Vendor-specific extras (shelly's `component`, `gen`, …) stay under the
provider's own qualified names.

Every claim payload carries `kind` (the lowercase kind name) and `address`
(matching the MR external-name) alongside the kind's fields below.

## Kinds

`homeplane.io/kind` (on the DRA device) and the claim `data.kind` use the
lowercase kind name. The Home API XR kind is the capitalized form.

### Light (`light`)
| field | type / range | spec | status | notes |
|---|---|---|---|---|
| power | bool | ✓ | ✓ | on/off |
| brightness | int 1–100 (%) | ✓ | ✓ | |
| color | {r,g,b} int 0–255 | ✓ | ✓ | mutually exclusive with colorTemperature |
| colorTemperature | int 2000–9000 (K) | ✓ | ✓ | |
| reachable / lowBattery | bool | | ✓ | |

### Switch (`switch`)
| field | type | spec | status | notes |
|---|---|---|---|---|
| power | bool | ✓ | ✓ | relay on/off |
| timerSeconds | int 0–86400 | ✓ | | revert-to-off timer armed on each power-on write (stairwell-light semantics; executed by the device, e.g. Shelly `toggle_after`). Omitted: the relay stays on, and the write cancels a running device timer — a timed on can be upgraded to a permanent on |
| reachable | bool | | ✓ | |

### Cover (`cover`)
| field | type / range | spec | status | notes |
|---|---|---|---|---|
| position | int 0–100 | ✓ | ✓ | 0 = closed, 100 = open |
| state | enum opening/closing/open/closed/stopped | | ✓ | |
| reachable | bool | | ✓ | |

### Thermostat (`thermostat`) — radiator / TRV valve
| field | type / range | spec | status | notes |
|---|---|---|---|---|
| setpoint | number (°C) | ✓ | ✓ | |
| mode | enum Auto/Manual/Boost/Off | ✓ | ✓ | vendors expose the subset they support |
| currentTemperature | number (°C) | | ✓ | |
| valveLevel | int 0–100 (%) | | ✓ | valve opening — TRV only |
| windowOpen | bool | | ✓ | |
| reachable / lowBattery | bool | | ✓ | |

### WallThermostat (`wallthermostat`) — wall unit
Same capabilities as Thermostat including Boost (boost is a mode, not a valve
feature), with two deliberate differences: it has **no `valveLevel`** (it
drives no valve), and its `currentTemperature` is the authoritative room
temperature / control point. Modeled as a distinct kind because its *meaning*
differs: it is the room's controller, not an actuator on a radiator.

| field | type / range | spec | status |
|---|---|---|---|
| setpoint | number (°C) | ✓ | ✓ |
| mode | enum Auto/Manual/Boost | ✓ | ✓ |
| currentTemperature | number (°C) | | ✓ |
| reachable / lowBattery | bool | | ✓ |

### Contact (`contact`) — door/window
| field | type | status |
|---|---|---|
| open | bool | ✓ |
| reachable / lowBattery | bool | ✓ |

### Button (`button`)
**One DRA device per physical button device, not per key.** A six-gang
Lichtschalter is one Button, and the pressed key is reported in
`lastEventChannel`. The DRA device's external id is the device address with no
channel suffix.

| field | type | status | notes |
|---|---|---|---|
| lastEventChannel | int | ✓ | which key fired (1-based) |
| lastEventType | enum short/long/… | ✓ | |
| lastEventSeq | int | ✓ | monotonic across restarts; rule idempotency key |
| lastEventAt | string (RFC3339) | ✓ | |
| supportedEvents | []string | ✓ | e.g. ["short","long"] |
| reachable / lowBattery | bool | ✓ | |

### MotionSensor (`motionsensor`) — camera / PIR motion
Observe-only, Button-style event semantics: `lastMotionSeq` identifies the
most recent motion event (core rule 8). Events that happen while the provider
is down are deliberately not replayed from vendor history (no stale rule
firing on restart). `motion` is the state view: true while the vendor still
reports the alert live (Ring: ~180 s after detection).

| field | type | status | notes |
|---|---|---|---|
| motion | bool | ✓ | true while a motion alert is live |
| lastMotionSeq | int | ✓ | unique per event, increasing; rule idempotency key |
| lastMotionAt | string (RFC3339) | ✓ | |
| battery | int 0–100 (%) | ✓ | battery cameras only |
| reachable / lowBattery | bool | ✓ | reachable = the cloud/vendor currently lists the device |

### Camera (`camera`) — video + doorbell
Observe-only: one camera/doorbell's video surface. A camera-shaped device
exposes two kinds — its motion detection is a separate MotionSensor (one
physical Ring doorbell = one MotionSensor XR + one Camera XR), mirroring the
Thermostat/WallThermostat split. Doorbell presses use the same event
semantics: `lastPressSeq` is the rule idempotency key (`doorbellPressed`
event); `pressed` is the state view (Ring holds it ~180 s).

Media is not in the contract data: `streamSource` (`<vendor>/<id>`) names
where **provider-media** serves this camera, and the UI gateway proxies
`GET /v1/cameras/<streamSource>/snapshot` (JPEG still) and
`/v1/cameras/<streamSource>/webrtc` (live-view signaling websocket). Live
video flows viewer ↔ vendor cloud directly over WebRTC — the cluster only
relays SDP/ICE text.

| field | type | status | notes |
|---|---|---|---|
| pressed | bool | ✓ | true while a doorbell press alert is live; always false without a button |
| lastPressSeq | int | ✓ | unique per press, increasing; rule idempotency key |
| lastPressAt | string (RFC3339) | ✓ | |
| streamSource | string | ✓ | `<vendor>/<id>`, the provider-media address of this camera |
| battery | int 0–100 (%) | ✓ | battery cameras only |
| reachable / lowBattery | bool | ✓ | |

### Panel (`panel`) — wall display, notify-only
A Glassworks wall display (e.g. Shelly Wall Display XL) reachable over the
ESPHome native API. The only desired state is the one-shot `notification`:
rules (the `notify` action) set it with `seq` = the triggering event's id, and
the provider delivers exactly once per seq — provider restarts and reconcile
replays never re-ring the panel. `high`/`critical` priority wakes the screen;
`image` takes a gateway snapshot path the panel fetches through its own
session; `url` opens a dashboard view (the live camera). A notification may
carry up to three `buttons`; a tap is observed as the `lastButton*` fields and
fires the `panelButtonPressed` rule event.

| field | type | spec | status | notes |
|---|---|---|---|---|
| notification | object {seq, title, message?, image?, priority?, sound?, url?, timeoutSeconds?, tag?, buttons?} | ✓ | | set by rules, not authored; buttons: up to 3 × {id, title} |
| name | string | | ✓ | panel node name from device info |
| lastNotifiedSeq | string | | ✓ | seq of the last delivered notification |
| lastButton | string | | ✓ | id of the last pressed notification button |
| lastButtonTag | string | | ✓ | notification tag the press belonged to |
| lastButtonSeq | int | | ✓ | changes once per press; rule idempotency key |
| lastButtonAt | string (RFC3339) | | ✓ | |
| reachable | bool | | ✓ | ESPHome session up |

### Battery (`battery`) — home battery / energy storage
A battery storage system (e.g. Marstek Venus). The operating `mode` is the
only settable field; everything else is telemetry. Sign conventions:
`batteryPower` > 0 charging, < 0 discharging; `gridPower` > 0 import from
grid, < 0 export.

| field | type / range | spec | status | notes |
|---|---|---|---|---|
| mode | enum Auto/AI/Manual/Passive | ✓ | ✓ | the Marstek ES mode vocabulary; other vendors map onto it |
| soc | int 0–100 (%) | | ✓ | state of charge |
| state | enum charging/discharging/idle | | ✓ | derived from batteryPower |
| batteryPower | number (W) | | ✓ | signed, + charging |
| gridPower | number (W) | | ✓ | signed, + import |
| solarPower | number (W) | | ✓ | PV-capable models only |
| capacity | number (Wh) | | ✓ | remaining capacity |
| ratedCapacity | number (Wh) | | ✓ | |
| temperature | number (°C) | | ✓ | battery temperature |
| energyImported | number (Wh) | | ✓ | lifetime grid input total |
| energyExported | number (Wh) | | ✓ | lifetime grid output total |
| reachable | bool | | ✓ | |

Named fields (`batteryPower`, not `power`) because Battery has a settable
spec; rule 3 keeps `power` free to ever mean on/off there.

### SmartMeter (`smartmeter`) — grid electricity meter / CT clamp
Observe-only, like Contact. `power` here is watts (rule 3's meter-kind
reading). Per-phase fields are published as available (single-phase CTs only
set `power`).

| field | type / range | status | notes |
|---|---|---|---|
| power | number (W) | ✓ | total, signed, + import |
| powerA / powerB / powerC | number (W) | ✓ | per phase |
| reachable | bool | ✓ | also false while the CT is not paired |

### Solar (`solar`) — PV inverter / DTU
Observe-only, like SmartMeter. **One device per DTU** (e.g. Hoymiles
S-Miles), aggregated over its inverters/PV ports.

**Night behavior:** DTUs are PV-DC-powered and unreachable at night, so
`Reachable=False` (and `reachable: false`) then is **expected**, not a fault.
The provider reports `power: 0` / `producing: false`, and the energy totals
retain their last-known values.

| field | type / range | status | notes |
|---|---|---|---|
| power | number (W) | ✓ | AC output, gauge; 0 at night |
| energyDaily | number (Wh) | ✓ | gauge — resets daily at the DTU |
| energyTotal | number (Wh) | ✓ | monotonic lifetime counter |
| temperature | number (°C) | ✓ | inverter temperature |
| gridVoltage | number (V) | ✓ | |
| gridFrequency | number (Hz) | ✓ | |
| producing | bool | ✓ | |
| reachable | bool | ✓ | false at night is expected (see above) |

### WaterHeater (`waterheater`) — domestic hot water
A hot-water (DHW) circuit, e.g. a Buderus DHW circuit behind a KM200 gateway.
Settable `mode` and high/low temperature levels, plus a one-shot `charge`
("thermal boost"). `setpoint` is the effective target the circuit is
currently holding (observed); `setpointHigh`/`setpointLow` are the configured
levels (settable and observed). `charging` is the live boost state; `charge`
is the desired command.

| field | type / range | spec | status | notes |
|---|---|---|---|---|
| mode | enum Off/Low/High/Program/OwnProgram | ✓ | ✓ | |
| setpointHigh | number (°C) | ✓ | ✓ | high-level target |
| setpointLow | number (°C) | ✓ | ✓ | low-level target |
| charge | bool | ✓ | | start/stop a one-shot charge |
| currentTemperature | number (°C) | | ✓ | measured water temperature |
| setpoint | number (°C) | | ✓ | effective target being held |
| charging | bool | | ✓ | one-shot charge in progress |
| reachable | bool | | ✓ | |

### GasMeter (`gasmeter`) — gas boiler energy
Observe-only, like SmartMeter/Solar. Gas energy for a boiler (e.g. a Buderus
gas boiler behind a KM200 gateway), derived from the gateway's hourly power
recordings (thermal output). The today-counters are kWh-native at the gateway
and reset daily — the field names say so (rule 5).

| field | type / range | status | notes |
|---|---|---|---|
| power | number (W) | ✓ | instantaneous burner output, gauge |
| energyTodayKWh | number (kWh) | ✓ | total gas energy today, resets daily |
| energyHeatingTodayKWh | number (kWh) | ✓ | heating share today |
| energyHotWaterTodayKWh | number (kWh) | ✓ | hot-water share today |
| flameOn | bool | ✓ | burner firing |
| burnerRuntimeMinutes | int | ✓ | lifetime burner runtime |
| reachable | bool | ✓ | |

### EvCharger (`evcharger`) — EV wallbox
An EV charger (e.g. an Easee wallbox via provider-easee's local OCPP 1.6J
server). `maxCurrentA` is the only settable field: the dynamic charging
current limit — `0` pauses charging, raising it resumes (the PV-surplus
pattern). Named energy/power fields (`chargePower`, not `power`) per rule 3.
`energyTotal` is the charger's monotonic lifetime counter (OCPP
Energy.Active.Import.Register). Limits changed in the vendor app/cloud are
observed, never reverted.

| field | type / range | spec | status | notes |
|---|---|---|---|---|
| maxCurrentA | int 0–32 (A) | ✓ | ✓ | dynamic charging limit; 0 pauses |
| state | enum available/preparing/charging/suspendedEV/suspendedEVSE/finishing/reserved/unavailable/faulted | | ✓ | OCPP ChargePointStatus, lower-camel |
| vehicleConnected | bool | | ✓ | car on the cable |
| chargePower | number (W) | | ✓ | active charging power |
| sessionEnergy | number (Wh) | | ✓ | current/last session |
| energyTotal | number (Wh) | | ✓ | monotonic lifetime counter |
| reachable | bool | | ✓ | OCPP websocket connected |

### Sensor (`sensor`) — numeric measurement
Observe-only numeric measurements, as available from the backing device —
e.g. the Buderus boiler's outdoor temperature sensor. Every field is
optional; a device reports the subset it has. This is where plain metering
lives (rule 3's meter-kind reading of `power`), so it never collides with the
`power` boolean on actuators.

| field | type / range | status | notes |
|---|---|---|---|
| temperature | number (°C) | ✓ | measured temperature |
| humidity | number (%) | ✓ | relative humidity |
| power | number (W) | ✓ | measured power, gauge |
| energy | number (Wh) | ✓ | cumulative energy counter |
| reachable | bool | ✓ | |

### Weather (`weather`)
Observe-only current conditions plus a daily forecast for one location,
published as a DRA device by a weather provider (e.g. provider-openmeteo —
one device per configured location). Observe-only not because it is a
non-hardware source, but because it has no actuator: it binds, flows and
selects exactly like any other kind.

| field | type / range | status | notes |
|---|---|---|---|
| condition | string | ✓ | HA-vocabulary condition (sunny, cloudy, rainy, …) |
| temperature | number (°C) | ✓ | current air temperature |
| humidity | int (%) | ✓ | relative humidity |
| pressure | number (hPa) | ✓ | surface pressure |
| windSpeed | number (km/h) | ✓ | |
| windBearing | int (°) | ✓ | wind direction |
| forecastDaily | []object | ✓ | per day: time, condition, temperature, templow, precipitation, precipitationProbability, windSpeed |
| reachable | bool | ✓ | upstream API reachable |

### Appliances: WashingMachine, Dryer, Dishwasher, CoffeeMaker, WarmingDrawer
Five kinds (`washingmachine`, `dryer`, `dishwasher`, `coffeemaker`,
`warmingdrawer`), one shared shape: a BSH Home Connect appliance, one DRA
device per appliance (the address is the haId). `power` is the one settable
field (true = On, false = Standby/Off — all the appliance exposes remotely);
program state is observe-only because programs are started on the appliance.
They are distinct kinds rather than one `Appliance` so rules and selectors can
say what they mean (`stateEntered` on the washing machine, not on "some
appliance"). `connected` is the appliance's own Home Connect link — BSH
appliances sleep off-network, so a false `connected` is routine, while
`reachable` (the claim condition) reports the provider's cloud session.

| field | type | spec | status | notes |
|---|---|---|---|---|
| power | bool / string | ✓ | ✓ | spec: bool (true=On); status: observed state string On/Standby/Off (core rule 3's exception) |
| connected | bool | | ✓ | appliance linked to Home Connect |
| operationState | string | | ✓ | e.g. Run, Finished, Ready |
| doorState | string | | ✓ | models that report it |
| remainingSeconds | int | | ✓ | program time remaining |
| programProgress | int (%) | | ✓ | |
| activeProgram | string | | ✓ | |
| reachable | bool | | ✓ | |

### Archive (`archive`) — document archive health
Observe-only: one Papra organization's archive, monitored like any other
device. Freshness (`lastDocumentAgeHours`) is the alerting signal for a
stalled scan-to-archive pipeline.

| field | type | status | notes |
|---|---|---|---|
| healthy | bool | ✓ | Papra's own health check |
| documentsCount | int | ✓ | trash excluded |
| documentsSizeMB | number | ✓ | |
| trashDocumentsCount | int | ✓ | |
| trashSizeMB | number | ✓ | |
| lastDocumentAt | string (RFC3339) | ✓ | |
| lastDocumentAgeHours | int | ✓ | freshness signal |
| organizationName | string | ✓ | |
| reachable | bool | ✓ | Papra API reachable |

### Collection (`collection`) — tagged document set
Observe-only: one Papra tag as a collection. `backlog` counts documents not
yet carrying the tag — the progress gauge of a tagging pipeline.

| field | type | status | notes |
|---|---|---|---|
| tagName | string | ✓ | |
| tagColor | string | ✓ | |
| documentsCount | int | ✓ | documents with the tag |
| backlog | int | ✓ | documents without it |
| reachable | bool | ✓ | |

## Vendor resolution (for function-home-compose)

A composite does not name its vendor. function-home-install derives a
`ProviderRegistry` from the installed Integrations (each provider's served
kinds come from its MRDs, not from hand-maintained tables), and
function-home-compose resolves through it:

1. Round 1 — desires only the `ResourceClaim` from the XR's vendor-neutral
   `deviceSelector`.
2. Once the allocator binds it, reads `claim.status.devices[0].driver` and
   `.data.kind`, and looks up the backing provider in the registry.
3. Builds the provider MR from that row, copying the kind's desired fields
   from the XR `spec` straight through (same names — rule 2).

A registry entry (one per installed Integration):

```yaml
apiVersion: install.homeplane.io/v1alpha1
kind: ProviderRegistry
metadata:
  name: homeplane
spec:
  providers:
    - driver: homematic.homeplane.io
      apiVersion: homematic.homeplane.io/v1alpha1
      providerConfig: ccu3
      kinds:
        thermostat: Thermostat
        wallthermostat: WallThermostat
        button: Button
        contact: Contact
    - driver: bsh.homeplane.io
      apiVersion: bsh.homeplane.io/v1alpha1
      providerConfig: homeconnect
      kinds:
        washingmachine: WashingMachine
        dryer: Dryer
        dishwasher: Dishwasher
        coffeemaker: CoffeeMaker
    # … one entry per installed Integration
```

## Rule targeting (typed event/do)

A rule event and each action reference their target by `ref` (one named
object) or `selector` (matching objects). The **target kind lives inside the
`ref`/`selector`**, because it identifies which kind of object is referenced:

```yaml
event:
  setpointChanged:
    ref: { kind: WallThermostat, name: wand }   # kind optional, defaults per event
actions:
  - turnOn:
      selector: { kind: Switch, matchLabels: { room: kitchen } }
```

`kind` is optional and defaults to the event's/verb's primary kind. Events and
verbs that span kinds: `setpointChanged` / `setSetpoint` → Thermostat |
WallThermostat | Group; `setMode` → Thermostat | WallThermostat | Battery |
Group; `turnOn` / `turnOff` → Light | Switch | Group | the appliance kinds;
`toggle` → Light | Switch | Group. Targeting a `Group` addresses its
`spec.template.*` (the Group fans the value to every member — one writer per
field: automation → Group → members). Group members also carry the
`homeplane.io/group: <group-name>` label for selection and display.

## Conformance checklist for a new provider

- Publish one DRA device per controllable component, `homeplane.io/kind` set
  to a kind above (one per *physical device* for `button`). When the vendor
  knows the device's room (e.g. the Tradfri gateway's groups), publish it as
  the optional `homeplane.io/room` attribute so selectors can match by room.
- Write `ResourceClaim.status.devices[].data` as flat fields from the kind's
  table, plus `kind` and `address`; set `Reachable` / `LowBattery` conditions.
- Managed-resource `spec.forProvider` / `status.atProvider` use the canonical
  field names; actuators honor last-writer-wins via `appliedGeneration`.
- Build on this repo's packages (`contract`, `dra`, `providerconfig`,
  `bootstrap`, `rbac`) rather than re-implementing the driver plumbing.
- Install the provider as an Integration; its registry entry is derived from
  its MRDs — there is no table to edit.
- No vendor label anywhere; the device carries the driver.

## Alternatives considered

**Nested, Matter-style cluster keys** (`onOff.on`,
`windowCovering.position`, `thermostat.setpoint`). Matter's cluster model is
the obvious prior art, and grouping related fields under a section key reads
well when one endpoint carries many clusters. But each homeplane kind maps to
exactly one DRA device, so the section key bought nothing except three ways to
spell the same field and longer paths in every CEL expression and kubectl
query. Flat names with the kind providing the context won.

**`on` as the on/off field name.** The natural word, and what the Home API
used first. An unquoted `on:` key is a YAML 1.1 boolean — kubectl and many
YAML tools mangle it — and quoting a core field name in every manifest is a
trap for every future author. `power` costs one metaphor (power-the-switch vs
power-in-watts, resolved by rule 3) and removes the footgun.

**Declaring the vendor on the XR** (a label or composition selector). Explicit
and easy to implement, but it puts a brand into every manifest, breaks
silently when a device is replaced with another vendor's, and duplicates a
fact the allocated claim already carries in `devices[].driver`. Deriving the
vendor keeps manifests portable and device replacement a selector change at
most.
