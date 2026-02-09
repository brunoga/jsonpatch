package jsonpatch

import (
	"encoding/json"
	"github.com/brunoga/jsonpatch/pointer"
	"reflect"
	"testing"
)

func TestApply_Comprehensive(t *testing.T) {
	tests := []struct {
		name     string
		doc      string
		patch    string
		expected string
		err      bool
	}{
		{
			name:     "Add object member",
			doc:      `{"foo": "bar"}`,
			patch:    `[{"op": "add", "path": "/baz", "value": "qux"}]`,
			expected: `{"foo": "bar", "baz": "qux"}`,
		},
		{
			name:     "Add array element",
			doc:      `{"foo": ["bar", "baz"]}`,
			patch:    `[{"op": "add", "path": "/foo/1", "value": "qux"}]`,
			expected: `{"foo": ["bar", "qux", "baz"]}`,
		},
		{
			name:     "Remove object member",
			doc:      `{"foo": "bar", "baz": "qux"}`,
			patch:    `[{"op": "remove", "path": "/baz"}]`,
			expected: `{"foo": "bar"}`,
		},
		{
			name:     "Remove from array",
			doc:      `[1, 2, 3]`,
			patch:    `[{"op": "remove", "path": "/1"}]`,
			expected: `[1, 3]`,
		},
		{
			name:     "Replace value",
			doc:      `{"foo": "bar"}`,
			patch:    `[{"op": "replace", "path": "/foo", "value": "baz"}]`,
			expected: `{"foo": "baz"}`,
		},
		{
			name:     "Replace array element",
			doc:      `[1, 2, 3]`,
			patch:    `[{"op": "replace", "path": "/1", "value": 4}]`,
			expected: `[1, 4, 3]`,
		},
		{
			name:     "Move value",
			doc:      `{"foo": {"bar": "baz", "waldo": "fred"}, "qux": {"corge": "grault"}}`,
			patch:    `[{"op": "move", "from": "/foo/waldo", "path": "/qux/thud"}]`,
			expected: `{"foo": {"bar": "baz"}, "qux": {"corge": "grault", "thud": "fred"}}`,
		},
		{
			name:     "Move into self - error",
			doc:      `{"a": {"b": 1}}`,
			patch:    `[{"op": "move", "from": "/a", "path": "/a/c"}]`,
			err:      true,
		},
		{
			name:     "Copy value",
			doc:      `{"foo": {"bar": "baz", "waldo": "fred"}, "qux": {"corge": "grault"}}`,
			patch:    `[{"op": "copy", "from": "/foo/waldo", "path": "/qux/thud"}]`,
			expected: `{"foo": {"bar": "baz", "waldo": "fred"}, "qux": {"corge": "grault", "thud": "fred"}}`,
		},
		{
			name:     "Test success",
			doc:      `{"baz": "qux", "foo": ["a", 2, "c"]}`,
			patch:    `[{"op": "test", "path": "/baz", "value": "qux"}, {"op": "test", "path": "/foo/1", "value": 2}]`,
			expected: `{"baz": "qux", "foo": ["a", 2, "c"]}`,
		},
		{
			name:      "Test failure",
			doc:       `{"baz": "qux"}`,
			patch:     `[{"op": "test", "path": "/baz", "value": "bar"}]`,
			err:       true,
		},
		{
			name:     "Conditional Add (If true)",
			doc:      `{"foo": "bar"}`,
			patch:    `[{"op": "add", "path": "/baz", "value": "qux", "if": {"op": "test", "path": "/foo", "value": "bar"}}]`,
			expected: `{"foo": "bar", "baz": "qux"}`,
		},
		{
			name:     "Conditional Add (If false)",
			doc:      `{"foo": "bar"}`,
			patch:    `[{"op": "add", "path": "/baz", "value": "qux", "if": {"op": "test", "path": "/foo", "value": "baz"}}]`,
			expected: `{"foo": "bar"}`,
		},
		{
			name:     "Conditional Add (Unless true)",
			doc:      `{"foo": "bar"}`,
			patch:    `[{"op": "add", "path": "/baz", "value": "qux", "unless": {"op": "test", "path": "/foo", "value": "bar"}}]`,
			expected: `{"foo": "bar"}`,
		},
		{
			name:     "Conditional Add (Unless false)",
			doc:      `{"foo": "bar"}`,
			patch:    `[{"op": "add", "path": "/baz", "value": "qux", "unless": {"op": "test", "path": "/foo", "value": "baz"}}]`,
			expected: `{"foo": "bar", "baz": "qux"}`,
		},
		{
			name:     "Predicate Contains",
			doc:      `{"foo": "hello world"}`,
			patch:    `[{"op": "replace", "path": "/foo", "value": "replaced", "if": {"op": "contains", "path": "/foo", "value": "world"}}]`,
			expected: `{"foo": "replaced"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			patch, _ := DecodePatch([]byte(tt.patch))
			res, err := Apply([]byte(tt.doc), patch)
			if tt.err {
				if err == nil {
					t.Errorf("Expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Apply failed: %v", err)
			}
			var r, e any
			json.Unmarshal(res, &r)
			json.Unmarshal([]byte(tt.expected), &e)
			if !reflect.DeepEqual(r, e) {
				t.Errorf("Expected %v, got %v", e, r)
			}
		})
	}
}

func TestRecursive_Errors(t *testing.T) {
	_, err := addRecursive(map[string]any{"a": 1}, pointer.JSONPointer{"a", "b"}, "val")
	if err == nil { t.Error("Expected error") }
	_, err = addRecursive([]any{1}, pointer.JSONPointer{"0", "b"}, "val")
	if err == nil { t.Error("Expected error") }
	_, err = addRecursive(1, pointer.JSONPointer{"a"}, "val")
	if err == nil { t.Error("Expected error") }
	
	docMap := map[string]any{"a": map[string]any{"b": 1}}
	_, err = removeRecursive(docMap, pointer.JSONPointer{"a", "c"})
	if err == nil { t.Error("Expected error remove map") }
	_, err = removeRecursive(map[string]any{"a": []any{1}}, pointer.JSONPointer{"a", "5"})
	if err == nil { t.Error("Expected error remove slice") }
	_, err = removeRecursive(1, pointer.JSONPointer{"a"})
	if err == nil { t.Error("Expected error remove non-container") }
	_, err = removeRecursive(map[string]any{"a": 1}, pointer.JSONPointer{"a", "b"})
	if err == nil { t.Error("Expected error remove deep non-container") }
	_, err = removeRecursive([]any{1}, pointer.JSONPointer{"0", "b"})
	if err == nil { t.Error("Expected error remove deep non-container slice") }

	_, err = replaceRecursive(docMap, pointer.JSONPointer{"a", "c"}, 2)
	if err == nil { t.Error("Expected error replace map") }
	_, err = replaceRecursive(map[string]any{"a": []any{1}}, pointer.JSONPointer{"a", "5"}, 2)
	if err == nil { t.Error("Expected error replace slice") }
	_, err = replaceRecursive(1, pointer.JSONPointer{"a"}, 2)
	if err == nil { t.Error("Expected error replace non-container") }
	_, err = replaceRecursive(map[string]any{"a": 1}, pointer.JSONPointer{"a", "b"}, 2)
	if err == nil { t.Error("Expected error replace deep non-container") }
	_, err = replaceRecursive([]any{1}, pointer.JSONPointer{"0", "b"}, 2)
	if err == nil { t.Error("Expected error replace deep non-container slice") }
}

func TestApplyOperation_Errors(t *testing.T) {
	_, err := applyOperation(map[string]any{}, Operation{Op: "move", From: "/foo", Path: "/bar"})
	if err == nil { t.Error("Expected error") }
	_, err = applyOperation(map[string]any{}, Operation{Op: "copy", From: "/foo", Path: "/bar"})
	if err == nil { t.Error("Expected error") }
	_, err = applyOperation(map[string]any{}, Operation{Op: "test", Path: "/foo", Value: json.RawMessage(`1`)})
	if err == nil { t.Error("Expected error") }
	_, err = applyOperation(map[string]any{}, Operation{Op: "unknown", Path: "/"})
	if err == nil { t.Error("Expected error") }
}