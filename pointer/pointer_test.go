package pointer

import (
	"reflect"
	"strings"
	"testing"
)

func TestPointer_EdgeCases(t *testing.T) {
	doc := map[string]any{
		"a": []any{1.0, 2.0, 3.0},
		"b": map[string]any{"c": 4.0},
		"e~f": 5.0,
		"g/h": 6.0,
	}

	tests := []struct {
		path     string
		expected any
		err      bool
	}{
		{"", doc, false},
		{"/a/1", 2.0, false},
		{"/b/c", 4.0, false},
		{"/e~0f", 5.0, false},
		{"/g~1h", 6.0, false},
		{"/a/5", nil, true},
		{"/a/foo", nil, true},
		{"invalid", nil, true},
	}

	for _, tt := range tests {
		ptr, err := Parse(tt.path)
		if tt.err {
			if err != nil { continue }
			_, err = ptr.Resolve(doc)
			if err == nil { t.Errorf("Expected error for %s", tt.path) }
			continue
		}
		res, _ := ptr.Resolve(doc)
		if !reflect.DeepEqual(res, tt.expected) {
			t.Errorf("For %s: expected %v, got %v", tt.path, tt.expected, res)
		}
	}
}

func TestPointer_Traverse_Errors(t *testing.T) {
	doc := map[string]any{"a": 1}
	ptr := JSONPointer{"a", "b", "c"}
	_, _, err := ptr.TraverseToParent(doc)
	if err == nil || !strings.Contains(err.Error(), "unresolvable element") {
		t.Errorf("Expected error, got %v", err)
	}

	ptr2 := JSONPointer{"a", "b"}
	_, err = ptr2.Resolve(doc)
	if err == nil || !strings.Contains(err.Error(), "parent is not a container") {
		t.Errorf("Expected error parent not container, got %v", err)
	}

	doc3 := []any{1}
	ptr3 := JSONPointer{"0", "b", "c"}
	_, _, err = ptr3.TraverseToParent(doc3)
	if err == nil || !strings.Contains(err.Error(), "unresolvable element") {
		t.Errorf("Expected error unresolvable element slice, got %v", err)
	}
}
