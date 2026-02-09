package predicate

import (
	"encoding/json"
	"fmt"
	"github.com/brunoga/jsonpatch/pointer"
	"reflect"
	"regexp"
	"strings"
)

// Predicate represents a JSON Predicate object.
type Predicate struct {
	Op         string      `json:"op"`
	Path       string      `json:"path,omitempty"`
	Value      json.RawMessage `json:"value,omitempty"`
	Apply      []Predicate `json:"apply,omitempty"`
	IgnoreCase bool        `json:"ignoreCase,omitempty"`
}

// Evaluate evaluates the predicate against the provided JSON document.
func Evaluate(doc any, p Predicate) (bool, error) {
	var context any = doc

	if p.Path != "" {
		ptr, err := pointer.Parse(p.Path)
		if err != nil {
			return false, nil
		}
		context, err = ptr.Resolve(doc)
		if err != nil {
			if p.Op == "defined" { return false, nil }
			if p.Op == "undefined" { return true, nil }
			return false, nil
		}
	}

	op := p.Op
	ignoreCase := p.IgnoreCase
	if strings.HasSuffix(op, "-") {
		ignoreCase = true
		op = strings.TrimSuffix(op, "-")
	}

	switch op {
	case "and":
		for _, sub := range p.Apply {
			match, err := Evaluate(context, sub)
			if err != nil { return false, err }
			if !match { return false, nil }
		}
		return true, nil
	case "or":
		if len(p.Apply) == 0 { return false, nil }
		for _, sub := range p.Apply {
			match, err := Evaluate(context, sub)
			if err != nil { return false, err }
			if match { return true, nil }
		}
		return false, nil
	case "not":
		for _, sub := range p.Apply {
			match, err := Evaluate(context, sub)
			if err != nil { return false, err }
			if match { return false, nil }
		}
		return true, nil
	case "defined":
		return true, nil
	case "undefined":
		return false, nil
	case "type":
		var typeName string
		if err := json.Unmarshal(p.Value, &typeName); err != nil {
			return false, fmt.Errorf("invalid type value: %w", err)
		}
		return checkType(context, typeName), nil
	case "test":
		var val any
		if err := json.Unmarshal(p.Value, &val); err != nil {
			return false, fmt.Errorf("invalid test value: %w", err)
		}
		return compareValues(context, val, ignoreCase), nil
	case "contains":
		var val string
		if err := json.Unmarshal(p.Value, &val); err != nil {
			return false, fmt.Errorf("invalid contains value: %w", err)
		}
		str, ok := context.(string)
		if !ok { return false, nil }
		if ignoreCase {
			return strings.Contains(strings.ToLower(str), strings.ToLower(val)), nil
		}
		return strings.Contains(str, val), nil
	case "starts":
		var val string
		if err := json.Unmarshal(p.Value, &val); err != nil {
			return false, fmt.Errorf("invalid starts value: %w", err)
		}
		str, ok := context.(string)
		if !ok { return false, nil }
		if ignoreCase {
			return strings.HasPrefix(strings.ToLower(str), strings.ToLower(val)), nil
		}
		return strings.HasPrefix(str, val), nil
	case "ends":
		var val string
		if err := json.Unmarshal(p.Value, &val); err != nil {
			return false, fmt.Errorf("invalid ends value: %w", err)
		}
		str, ok := context.(string)
		if !ok { return false, nil }
		if ignoreCase {
			return strings.HasSuffix(strings.ToLower(str), strings.ToLower(val)), nil
		}
		return strings.HasSuffix(str, val), nil
	case "matches":
		var pattern string
		if err := json.Unmarshal(p.Value, &pattern); err != nil {
			return false, fmt.Errorf("invalid matches value: %w", err)
		}
		str, ok := context.(string)
		if !ok { return false, nil }
		if ignoreCase { pattern = "(?i)" + pattern }
		return regexp.MatchString(pattern, str)
	case "less":
		var val float64
		if err := json.Unmarshal(p.Value, &val); err != nil {
			return false, fmt.Errorf("invalid less value: %w", err)
		}
		num, ok := toFloat64(context)
		return ok && num < val, nil
	case "more":
		var val float64
		if err := json.Unmarshal(p.Value, &val); err != nil {
			return false, fmt.Errorf("invalid more value: %w", err)
		}
		num, ok := toFloat64(context)
		return ok && num > val, nil
	case "in":
		var vals []any
		if err := json.Unmarshal(p.Value, &vals); err != nil {
			return false, fmt.Errorf("invalid in value: %w", err)
		}
		for _, v := range vals {
			if compareValues(context, v, ignoreCase) { return true, nil }
		}
		return false, nil
	case "log":
		var msg string
		if err := json.Unmarshal(p.Value, &msg); err != nil { msg = string(p.Value) }
		fmt.Printf("JSONPATCH LOG: %s (path: %q, value: %v)\n", msg, p.Path, context)
		return true, nil
	default:
		return false, fmt.Errorf("unknown predicate operation: %s", op)
	}
}

// --- Builder Helpers ---

func Test(path string, value any) Predicate { return newPred("test", path, value) }
func Contains(path string, value string, ignoreCase bool) Predicate {
	op := "contains"
	if ignoreCase { op = "contains-" }
	return newPred(op, path, value)
}
func Type(path string, typeName string) Predicate { return newPred("type", path, typeName) }
func Defined(path string) Predicate { return Predicate{Op: "defined", Path: path} }
func Undefined(path string) Predicate { return Predicate{Op: "undefined", Path: path} }
func And(preds ...Predicate) Predicate { return Predicate{Op: "and", Apply: preds} }
func Or(preds ...Predicate) Predicate { return Predicate{Op: "or", Apply: preds} }
func Not(pred Predicate) Predicate { return Predicate{Op: "not", Apply: []Predicate{pred}} }
func Log(msg string) Predicate { return newPred("log", "", msg) }

func newPred(op, path string, value any) Predicate {
	raw, _ := json.Marshal(value)
	return Predicate{Op: op, Path: path, Value: raw}
}

// --- Internal Helpers ---

func checkType(val any, expected string) bool {
	switch expected {
	case "string": _, ok := val.(string); return ok
	case "number": _, ok := toFloat64(val); return ok
	case "boolean": _, ok := val.(bool); return ok
	case "object": _, ok := val.(map[string]any); return ok
	case "array": _, ok := val.([]any); return ok
	case "null": return val == nil
	default: return false
	}
}

func toFloat64(val any) (float64, bool) {
	switch v := val.(type) {
	case float64: return v, true
	case int: return float64(v), true
	case int64: return float64(v), true
	case json.Number:
		f, err := v.Float64()
		return f, err == nil
	}
	return 0, false
}

func compareValues(a, b any, ignoreCase bool) bool {
	if ignoreCase {
		sA, okA := a.(string); sB, okB := b.(string)
		if okA && okB { return strings.EqualFold(sA, sB) }
	}
	return reflect.DeepEqual(a, b)
}
