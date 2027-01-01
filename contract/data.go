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

import "encoding/json"

// Data is one device's flat claim payload
// (ResourceClaim.status.devices[].data). It marshals exactly like the
// map[string]any payloads the providers always published, so adopting it
// changes no bytes on the wire.
type Data map[string]any

// Carry copies the named keys from prev into d when present, so a
// transient unreachable keeps the last known state.
func (d Data) Carry(prev Data, keys ...string) {
	for _, k := range keys {
		if v, ok := prev[k]; ok {
			d[k] = v
		}
	}
}

// CarryAll copies every prev key d does not already have.
func (d Data) CarryAll(prev Data) {
	for k, v := range prev {
		if _, ok := d[k]; !ok {
			d[k] = v
		}
	}
}

// Int64 reads an integer field. JSON numbers unmarshal as float64, so a
// previously published seq comes back through the float64 dance.
func (d Data) Int64(key string) (int64, bool) {
	switch v := d[key].(type) {
	case float64:
		return int64(v), true
	case int64:
		return v, true
	case int:
		return int64(v), true
	default:
		return 0, false
	}
}

// Bool reads a boolean field; a missing or non-bool value is false.
func (d Data) Bool(key string) bool {
	b, _ := d[key].(bool)
	return b
}

// String reads a string field; a missing or non-string value is "".
func (d Data) String(key string) string {
	s, _ := d[key].(string)
	return s
}

// SetStatus merges a typed per-kind payload struct (e.g. LightStatus)
// into d via its JSON representation: set fields land under their
// contract names, omitempty fields stay absent.
func (d Data) SetStatus(s any) error {
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	fields := map[string]any{}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	for k, v := range fields {
		d[k] = v
	}
	return nil
}
