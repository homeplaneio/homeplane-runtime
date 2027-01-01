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

import "time"

// AdvanceMotion writes the motionsensor event fields into d. A
// false->true transition against the previously published data is one
// motion event: lastMotionSeq increments by one and lastMotionAt is
// stamped. The claim itself is the persistence, so the seq is monotonic
// across provider restarts.
func AdvanceMotion(d, prev Data, active bool, now time.Time) {
	d["motion"] = active
	d.Carry(prev, "lastMotionSeq", "lastMotionAt")
	if active && !prev.Bool("motion") {
		seq, _ := prev.Int64("lastMotionSeq")
		d["lastMotionSeq"] = seq + 1
		d["lastMotionAt"] = now.UTC().Format(time.RFC3339)
	}
}

// AdvanceEvent writes the button event fields into d: the event type, the
// 1-based channel of the pressed key, the monotonic seq (the rule
// idempotency key), and the RFC3339 timestamp.
func AdvanceEvent(d Data, seq int64, eventType string, channel int, at time.Time) {
	d["lastEventType"] = eventType
	d["lastEventSeq"] = seq
	d["lastEventAt"] = at.UTC().Format(time.RFC3339)
	d["lastEventChannel"] = channel
}
