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

// Command gen emits kinds.json, the language-neutral device-contract
// artifact consumed by function-home-compose (fn.py reads it instead of
// hand-maintained STATUS_FIELDS/DESIRED_FIELDS literals).
//
//	go run ./contract/gen > kinds.json
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/homeplaneio/homeplane-runtime/contract"
)

type kindEntry struct {
	Status  []string `json:"status"`
	Desired []string `json:"desired,omitempty"`
}

func main() {
	kinds := map[string]kindEntry{}
	for _, k := range contract.Kinds() {
		kinds[string(k)] = kindEntry{
			Status:  contract.StatusFields[k],
			Desired: contract.DesiredFields[k],
		}
	}
	out, err := json.MarshalIndent(map[string]any{"kinds": kinds}, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}
