package jsonpatch

import (
	"encoding/json"
	"fmt"
	"github.com/brunoga/jsonpatch/pointer"
	"github.com/brunoga/jsonpatch/predicate"
	"reflect"
	"strconv"
)

func Apply(doc []byte, patch Patch) ([]byte, error) {
	var container any
	if err := json.Unmarshal(doc, &container); err != nil {
		return nil, fmt.Errorf("failed to unmarshal document: %w", err)
	}
	updated, err := ApplyToStructure(container, patch)
	if err != nil {
		return nil, err
	}
	return json.Marshal(updated)
}

func ApplyToStructure(doc any, patch Patch) (any, error) {
	currentDoc := deepCopy(doc)
	for i, op := range patch {
		if op.If != nil {
			match, err := predicate.Evaluate(currentDoc, *op.If)
			if err != nil || !match {
				if err != nil { return nil, fmt.Errorf("op %d if: %w", i, err) }
				continue
			}
		}
		if op.Unless != nil {
			match, err := predicate.Evaluate(currentDoc, *op.Unless)
			if err != nil || match {
				if err != nil { return nil, fmt.Errorf("op %d unless: %w", i, err) }
				continue
			}
		}
		var err error
		currentDoc, err = applyOperation(currentDoc, op)
		if err != nil {
			return nil, fmt.Errorf("operation %d (%s): %w", i, op.Op, err)
		}
	}
	return currentDoc, nil
}

func applyOperation(doc any, op Operation) (any, error) {
	ptr, err := pointer.Parse(op.Path)
	if err != nil { return nil, err }

	switch op.Op {
	case "add":
		var val any
		if len(op.Value) > 0 { json.Unmarshal(op.Value, &val) }
		return addRecursive(doc, ptr, val)
	case "remove":
		return removeRecursive(doc, ptr)
	case "replace":
		var val any
		if len(op.Value) > 0 { json.Unmarshal(op.Value, &val) }
		return replaceRecursive(doc, ptr, val)
	case "move":
		fromPtr, err := pointer.Parse(op.From)
		if err != nil { return nil, err }
		val, err := fromPtr.Resolve(doc)
		if err != nil { return nil, err }
		if isProperPrefix(fromPtr, ptr) { return nil, fmt.Errorf("cannot move into child") }
		doc, _ = removeRecursive(doc, fromPtr)
		return addRecursive(doc, ptr, val)
	case "copy":
		fromPtr, err := pointer.Parse(op.From)
		if err != nil { return nil, err }
		val, err := fromPtr.Resolve(doc)
		if err != nil { return nil, err }
		return addRecursive(doc, ptr, deepCopy(val))
	case "test":
		var val any
		if len(op.Value) > 0 { json.Unmarshal(op.Value, &val) }
		targetVal, err := ptr.Resolve(doc)
		if err != nil { return nil, err }
		if !reflect.DeepEqual(targetVal, val) { return nil, fmt.Errorf("test failed") }
		return doc, nil
	default:
		return nil, fmt.Errorf("unknown op: %s", op.Op)
	}
}

func addRecursive(node any, path pointer.JSONPointer, value any) (any, error) {
	if len(path) == 0 { return value, nil }
	token := path[0]
	if len(path) == 1 {
		switch container := node.(type) {
		case map[string]any:
			container[token] = value
			return container, nil
		case []any:
			if token == "-" { return append(container, value), nil }
			idx, err := strconv.Atoi(token)
			if err != nil || idx < 0 || idx > len(container) { return nil, fmt.Errorf("oob") }
			newSlice := make([]any, 0, len(container)+1)
			newSlice = append(newSlice, container[:idx]...)
			newSlice = append(newSlice, value)
			return append(newSlice, container[idx:]...), nil
		default: return nil, fmt.Errorf("not container")
		}
	}
	switch container := node.(type) {
	case map[string]any:
		child, ok := container[token]
		if !ok { return nil, fmt.Errorf("not found") }
		newChild, err := addRecursive(child, path[1:], value)
		if err != nil { return nil, err }
		container[token] = newChild
		return container, nil
	case []any:
		idx, err := strconv.Atoi(token)
		if err != nil || idx < 0 || idx >= len(container) { return nil, fmt.Errorf("oob") }
		newChild, err := addRecursive(container[idx], path[1:], value)
		if err != nil { return nil, err }
		container[idx] = newChild
		return container, nil
	default: return nil, fmt.Errorf("not found")
	}
}

func removeRecursive(node any, path pointer.JSONPointer) (any, error) {
	if len(path) == 0 { return nil, nil }
	token := path[0]
	if len(path) == 1 {
		switch container := node.(type) {
		case map[string]any:
			if _, ok := container[token]; !ok { return nil, fmt.Errorf("not found") }
			delete(container, token)
			return container, nil
		case []any:
			idx, err := strconv.Atoi(token)
			if err != nil || idx < 0 || idx >= len(container) { return nil, fmt.Errorf("oob") }
			return append(container[:idx], container[idx+1:]...), nil
		default: return nil, fmt.Errorf("not container")
		}
	}
	switch container := node.(type) {
	case map[string]any:
		child, ok := container[token]
		if !ok { return nil, fmt.Errorf("not found") }
		newChild, err := removeRecursive(child, path[1:])
		if err != nil { return nil, err }
		container[token] = newChild
		return container, nil
	case []any:
		idx, err := strconv.Atoi(token)
		if err != nil || idx < 0 || idx >= len(container) { return nil, fmt.Errorf("oob") }
		newChild, err := removeRecursive(container[idx], path[1:])
		if err != nil { return nil, err }
		container[idx] = newChild
		return container, nil
	default: return nil, fmt.Errorf("not container")
	}
}

func replaceRecursive(node any, path pointer.JSONPointer, value any) (any, error) {
	if len(path) == 0 { return value, nil }
	token := path[0]
	if len(path) == 1 {
		switch container := node.(type) {
		case map[string]any:
			if _, ok := container[token]; !ok { return nil, fmt.Errorf("not found") }
			container[token] = value
			return container, nil
		case []any:
			idx, err := strconv.Atoi(token)
			if err != nil || idx < 0 || idx >= len(container) { return nil, fmt.Errorf("oob") }
			container[idx] = value
			return container, nil
		default: return nil, fmt.Errorf("not container")
		}
	}
	switch container := node.(type) {
	case map[string]any:
		child, ok := container[token]
		if !ok { return nil, fmt.Errorf("not found") }
		newChild, err := replaceRecursive(child, path[1:], value)
		if err != nil { return nil, err }
		container[token] = newChild
		return container, nil
	case []any:
		idx, err := strconv.Atoi(token)
		if err != nil || idx < 0 || idx >= len(container) { return nil, fmt.Errorf("oob") }
		newChild, err := replaceRecursive(container[idx], path[1:], value)
		if err != nil { return nil, err }
		container[idx] = newChild
		return container, nil
	default: return nil, fmt.Errorf("not container")
	}
}

func isProperPrefix(prefix, path pointer.JSONPointer) bool {
	if len(prefix) >= len(path) { return false }
	for i := range prefix {
		if prefix[i] != path[i] { return false }
	}
	return true
}

func deepCopy(src any) any {
	if src == nil { return nil }
	switch v := src.(type) {
	case map[string]any:
		dst := make(map[string]any, len(v))
		for k, val := range v { dst[k] = deepCopy(val) }
		return dst
	case []any:
		dst := make([]any, len(v))
		for i, val := range v { dst[i] = deepCopy(val) }
		return dst
	default: return v
	}
}