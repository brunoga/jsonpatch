package jsonpatch

import (
	"encoding/json"
	"fmt"
	"github.com/brunoga/jsonpatch/predicate"
)

type PatchBuilder struct {
	patch       Patch
	doc         any
	validate    bool
}

func NewPatchBuilder(template []byte) (*PatchBuilder, error) {
	pb := &PatchBuilder{patch: Patch{}}
	if len(template) > 0 {
		if err := json.Unmarshal(template, &pb.doc); err != nil {
			return nil, fmt.Errorf("invalid template JSON: %w", err)
		}
		pb.validate = true
	}
	return pb, nil
}

type OpOption func(*Operation)

func WithIf(p predicate.Predicate) OpOption {
	return func(op *Operation) { op.If = &p }
}

func WithUnless(p predicate.Predicate) OpOption {
	return func(op *Operation) { op.Unless = &p }
}

func (pb *PatchBuilder) Add(path string, value any, opts ...OpOption) error {
	raw, _ := json.Marshal(value)
	return pb.appendOp(Operation{Op: "add", Path: path, Value: raw}, opts...)
}

func (pb *PatchBuilder) Remove(path string, opts ...OpOption) error {
	return pb.appendOp(Operation{Op: "remove", Path: path}, opts...)
}

func (pb *PatchBuilder) Replace(path string, value any, opts ...OpOption) error {
	raw, _ := json.Marshal(value)
	return pb.appendOp(Operation{Op: "replace", Path: path, Value: raw}, opts...)
}

func (pb *PatchBuilder) Move(from, path string, opts ...OpOption) error {
	return pb.appendOp(Operation{Op: "move", From: from, Path: path}, opts...)
}

func (pb *PatchBuilder) Copy(from, path string, opts ...OpOption) error {
	return pb.appendOp(Operation{Op: "copy", From: from, Path: path}, opts...)
}

func (pb *PatchBuilder) Test(path string, value any, opts ...OpOption) error {
	raw, _ := json.Marshal(value)
	return pb.appendOp(Operation{Op: "test", Path: path, Value: raw}, opts...)
}

func (pb *PatchBuilder) appendOp(op Operation, opts ...OpOption) error {
	for _, opt := range opts { opt(&op) }
	if pb.validate {
		shouldRun := true
		if op.If != nil {
			match, err := predicate.Evaluate(pb.doc, *op.If)
			if err != nil { return err }
			if !match { shouldRun = false }
		}
		if shouldRun && op.Unless != nil {
			match, err := predicate.Evaluate(pb.doc, *op.Unless)
			if err != nil { return err }
			if match { shouldRun = false }
		}
		if shouldRun {
			newDoc, err := applyOperation(pb.doc, op)
			if err != nil { return err }
			pb.doc = newDoc
		}
	}
	pb.patch = append(pb.patch, op)
	return nil
}

func (pb *PatchBuilder) Build() Patch { return pb.patch }