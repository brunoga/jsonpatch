package jsonpatch

import (
	"encoding/json"
	"fmt"
	"github.com/brunoga/jsonpatch/predicate"
)

// Operation represents a single JSON Patch operation.
type Operation struct {
	Op    string          `json:"op"`
	Path  string          `json:"path"`
	Value json.RawMessage `json:"value,omitempty"`
	From  string          `json:"from,omitempty"`

	// JSON Predicate extension
	If     *predicate.Predicate `json:"if,omitempty"`
	Unless *predicate.Predicate `json:"unless,omitempty"`
}

type Patch []Operation

func DecodePatch(data []byte) (Patch, error) {
	var p Patch
	err := json.Unmarshal(data, &p)
	if err != nil {
		return nil, fmt.Errorf("failed to decode patch: %w", err)
	}
	return p, nil
}