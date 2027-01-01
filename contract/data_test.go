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
	"encoding/json"
	"testing"
	"time"
)

func TestDataCarry(t *testing.T) {
	prev := Data{"power": true, "brightness": 40.0, "noise": "x"}
	d := Data{"kind": "light"}
	d.Carry(prev, "power", "brightness", "missing")
	if d["power"] != true || d["brightness"] != 40.0 {
		t.Errorf("carry lost fields: %v", d)
	}
	if _, ok := d["noise"]; ok {
		t.Error("carry copied an unrequested key")
	}
}

func TestDataCarryAllKeepsExisting(t *testing.T) {
	prev := Data{"kind": "weather", "temperature": 11.4}
	d := Data{"kind": "weather", "temperature": 12.0}
	d.CarryAll(prev)
	if d["temperature"] != 12.0 {
		t.Errorf("CarryAll overwrote a set field: %v", d["temperature"])
	}
}

func TestDataInt64Float64Dance(t *testing.T) {
	// JSON numbers unmarshal as float64; a round-tripped seq must read back.
	raw, _ := json.Marshal(map[string]any{"lastEventSeq": int64(41)})
	d := Data{}
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	if got, ok := d.Int64("lastEventSeq"); !ok || got != 41 {
		t.Errorf("Int64 = %d (%v), want 41", got, ok)
	}
	if _, ok := d.Int64("missing"); ok {
		t.Error("Int64 found a missing key")
	}
}

func TestSetStatusMarshalsTypedPayload(t *testing.T) {
	on := true
	bri := 40
	d := Data{"kind": "light", "address": "10.0.0.1"}
	if err := d.SetStatus(LightStatus{Power: &on, Brightness: &bri}); err != nil {
		t.Fatal(err)
	}
	if d["power"] != true {
		t.Errorf("power = %v", d["power"])
	}
	if d["brightness"] != 40.0 { // via JSON: numbers land as float64
		t.Errorf("brightness = %v", d["brightness"])
	}
	if _, ok := d["color"]; ok {
		t.Error("omitempty field leaked into payload")
	}
}

// AdvanceMotion mirrors shelly's motionPayload: one seq increment per
// false->true edge, timestamps in RFC3339 UTC, carry across quiet polls.
func TestAdvanceMotion(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)

	d := Data{}
	AdvanceMotion(d, Data{}, true, now)
	if seq, _ := d.Int64("lastMotionSeq"); seq != 1 {
		t.Fatalf("first edge seq = %d, want 1", seq)
	}
	if d["lastMotionAt"] != "2026-12-23T10:00:00Z" {
		t.Fatalf("lastMotionAt = %v", d["lastMotionAt"])
	}

	// Still active: no new event.
	prev := d
	d = Data{}
	AdvanceMotion(d, prev, true, now.Add(time.Second))
	if seq, _ := d.Int64("lastMotionSeq"); seq != 1 {
		t.Fatalf("held motion bumped seq to %d", seq)
	}

	// Cleared, then a new edge: seq 2.
	prev = d
	d = Data{}
	AdvanceMotion(d, prev, false, now.Add(2*time.Second))
	if d.Bool("motion") {
		t.Fatal("motion not cleared")
	}
	prev = d
	d = Data{}
	AdvanceMotion(d, prev, true, now.Add(3*time.Second))
	if seq, _ := d.Int64("lastMotionSeq"); seq != 2 {
		t.Fatalf("second edge seq = %d, want 2", seq)
	}
}

func TestAdvanceEvent(t *testing.T) {
	d := Data{}
	at := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	AdvanceEvent(d, 5, "short", 2, at)
	if d["lastEventType"] != "short" || d["lastEventChannel"] != 2 {
		t.Errorf("event fields = %v", d)
	}
	if seq, _ := d.Int64("lastEventSeq"); seq != 5 {
		t.Errorf("seq = %d", seq)
	}
	if d["lastEventAt"] != "2026-12-23T10:00:00Z" {
		t.Errorf("at = %v", d["lastEventAt"])
	}
}
