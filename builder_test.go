package jsonpatch

import (
	"github.com/brunoga/jsonpatch/predicate"
	"testing"
)

func TestPatchBuilder_Freeform(t *testing.T) {
	pb, _ := NewPatchBuilder(nil)
	pb.Add("/a", 1)
	pb.Remove("/b")
	pb.Replace("/c", "foo", WithIf(predicate.Test("/c", "bar")))
	patch := pb.Build()
	if len(patch) != 3 { t.Errorf("Expected 3, got %d", len(patch)) }
}

func TestPatchBuilder_Validation(t *testing.T) {
	doc := []byte(`{"a": 1}`)
	pb, _ := NewPatchBuilder(doc)
	if err := pb.Remove("/a"); err != nil { t.Errorf("Failed valid remove: %v", err) }
	if err := pb.Remove("/b"); err == nil { t.Error("Expected error for invalid remove") }
}

func TestPatchBuilder_Complex(t *testing.T) {
	pb, _ := NewPatchBuilder(nil)
	pb.Move("/a", "/b")
	pb.Copy("/c", "/d")
	pb.Test("/e", 1)
	pb.Remove("/f", WithUnless(predicate.Undefined("/g")))
	if len(pb.Build()) != 4 { t.Error("Expected 4 ops") }
}

func TestPatchBuilder_PredicateHelpers(t *testing.T) {
	p := predicate.And(
		predicate.Test("/a", 1),
		predicate.Or(
			predicate.Contains("/b", "foo", true),
			predicate.Type("/c", "string"),
		),
		predicate.Not(predicate.Defined("/d")),
	)
	if p.Op != "and" || len(p.Apply) != 3 { t.Error("Malformed complex predicate") }
}