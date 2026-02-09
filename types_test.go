package jsonpatch

import (
	"testing"
)

func TestDecodePatch_Error(t *testing.T) {
	_, err := DecodePatch([]byte(`invalid`))
	if err == nil {
		t.Error("Expected error for invalid patch JSON")
	}
}
