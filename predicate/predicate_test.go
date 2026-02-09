package predicate

import (
	"encoding/json"
	"testing"
)

func TestEvaluate_Comprehensive(t *testing.T) {
	tests := []struct {
		name      string
		doc       string
		predicate Predicate
		expected  bool
	}{
		{"And true", `{"a": 1, "b": 2}`, And(Test("/a", 1), Test("/b", 2)), true},
		{"And false", `{"a": 1, "b": 2}`, And(Test("/a", 1), Test("/b", 3)), false},
		{"Or true", `{"a": 1, "b": 2}`, Or(Test("/a", 1), Test("/b", 3)), true},
		{"Or false", `{"a": 1, "b": 2}`, Or(Test("/a", 2), Test("/b", 3)), false},
		{"Not true", `{"a": 1}`, Not(Test("/a", 2)), true},
		{"Not false", `{"a": 1}`, Not(Test("/a", 1)), false},
		{"Starts true", `{"a": "hello world"}`, Starts("/a", "hello", false), true},
		{"Ends true", `{"a": "hello world"}`, Ends("/a", "world", false), true},
		{"Matches true", `{"a": "hello 123"}`, Matches("/a", "hello [0-9]+", false), true},
		{"Contains true", `{"a": "hello world"}`, Contains("/a", "world", false), true},
		{"Contains- insensitive", `{"a": "Hello World"}`, Contains("/a", "world", true), true},
		{"Less true", `{"a": 5}`, Less("/a", 10), true},
		{"More true", `{"a": 15}`, More("/a", 10), true},
		{"In true", `{"a": "foo"}`, In("/a", []any{"foo", "bar"}), true},
		{"In false", `{"a": "qux"}`, In("/a", []any{"foo", "bar"}), false},
		{"Defined true", `{"a": 1}`, Defined("/a"), true},
		{"Defined false", `{"a": 1}`, Defined("/b"), false},
		{"Undefined true", `{"a": 1}`, Undefined("/b"), true},
		{"Undefined false", `{"a": 1}`, Undefined("/a"), false},
		{"Type string", `{"a": "foo"}`, Type("/a", "string"), true},
		{"Type number", `{"a": 1}`, Type("/a", "number"), true},
		{"Type boolean", `{"a": true}`, Type("/a", "boolean"), true},
		{"Type object", `{"a": {}}`, Type("/a", "object"), true},
		{"Type array", `{"a": []}`, Type("/a", "array"), true},
		{"Type null", `{"a": null}`, Type("/a", "null"), true},
		{"Path Empty", `{"a": 1}`, Predicate{Op: "test", Path: "", Value: json.RawMessage(`{"a":1}`)}, true},
		{"Path Invalid", `{"a": 1}`, Predicate{Op: "test", Path: "invalid", Value: json.RawMessage(`1`)}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var doc any
			json.Unmarshal([]byte(tt.doc), &doc)
			result, _ := Evaluate(doc, tt.predicate)
			if result != tt.expected {
				t.Errorf("%s: Expected %v, got %v", tt.name, tt.expected, result)
			}
		})
	}
}

func TestPredicate_Errors(t *testing.T) {
	doc := map[string]any{"a": 1}
	_, err := Evaluate(nil, Predicate{Op: "unknown"})
	if err == nil { t.Error("Expected error unknown op") }

	badSub := Predicate{Op: "type", Value: json.RawMessage(`invalid`)}
	for _, op := range []string{"and", "or", "not"} {
		_, err := Evaluate(doc, Predicate{Op: op, Apply: []Predicate{badSub}})
		if err == nil { t.Errorf("Expected error in %s", op) }
	}
	
	// Test unmarshal errors
	badVal := json.RawMessage(`invalid`)
	if _, err := Evaluate(doc, Predicate{Op: "type", Value: badVal}); err == nil { t.Error("type") }
	if _, err := Evaluate(doc, Predicate{Op: "test", Value: badVal}); err == nil { t.Error("test") }
	if _, err := Evaluate(doc, Predicate{Op: "contains", Value: badVal}); err == nil { t.Error("contains") }
	if _, err := Evaluate(doc, Predicate{Op: "starts", Value: badVal}); err == nil { t.Error("starts") }
	if _, err := Evaluate(doc, Predicate{Op: "ends", Value: badVal}); err == nil { t.Error("ends") }
	if _, err := Evaluate(doc, Predicate{Op: "matches", Value: badVal}); err == nil { t.Error("matches") }
	if _, err := Evaluate(doc, Predicate{Op: "less", Value: badVal}); err == nil { t.Error("less") }
	if _, err := Evaluate(doc, Predicate{Op: "more", Value: badVal}); err == nil { t.Error("more") }
	if _, err := Evaluate(doc, Predicate{Op: "in", Value: badVal}); err == nil { t.Error("in") }
}

func TestHelpers(t *testing.T) {
	if !compareValues("foo", "FOO", true) { t.Error("compare") }
	if got, ok := toFloat64(int(10)); !ok || got != 10.0 { t.Error("float") }
	if got, ok := toFloat64(json.Number("10.5")); !ok || got != 10.5 { t.Error("json.Number") }
	if _, ok := toFloat64("not a number"); ok { t.Error("not a number") }
}

func TestPredLog(t *testing.T) {
	p := Log("debug message")
	match, err := Evaluate(nil, p)
	if !match || err != nil { t.Error("Log") }
}

func Starts(path string, value string, ignoreCase bool) Predicate {
	return newPred("starts", path, value)
}
func Ends(path string, value string, ignoreCase bool) Predicate {
	return newPred("ends", path, value)
}
func Matches(path string, value string, ignoreCase bool) Predicate {
	return newPred("matches", path, value)
}
func In(path string, value []any) Predicate {
	return newPred("in", path, value)
}
func Less(path string, value float64) Predicate {
	return newPred("less", path, value)
}
func More(path string, value float64) Predicate {
	return newPred("more", path, value)
}