package jsonpatch

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestCreatePatch(t *testing.T) {
	tests := []struct {
		name   string
		source string
		target string
	}{
		{
			name:   "Add and Remove",
			source: `{"foo": "bar", "a": 1}`,
			target: `{"baz": "qux", "a": 1}`,
		},
		{
			name:   "Nested change",
			source: `{"a": {"b": 1}}`,
			target: `{"a": {"b": 2}}`,
		},
		{
			name:   "Array change",
			source: `{"a": [1, 2, 3]}`,
			target: `{"a": [1, 4, 3, 5]}`,
		},
		{
			name:   "Type change",
			source: `{"a": 1}`,
			target: `{"a": "one"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var src, tgt interface{}
			json.Unmarshal([]byte(tt.source), &src)
			json.Unmarshal([]byte(tt.target), &tgt)

			patch, err := CreatePatch(src, tgt)
			if err != nil {
				t.Fatalf("CreatePatch failed: %v", err)
			}

			// Apply the generated patch back to source
			resBytes, err := Apply([]byte(tt.source), patch)
			if err != nil {
				t.Fatalf("Applying generated patch failed: %v", err)
			}

			var res interface{}
			json.Unmarshal(resBytes, &res)

			if !reflect.DeepEqual(tgt, res) {
				t.Errorf(`Patch application did not result in target.
Target: %v
Result: %v
Patch: %+v`, tgt, res, patch)
			}
		})
	}
}
