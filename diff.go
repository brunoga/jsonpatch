package jsonpatch

import (
	"encoding/json"
	"fmt"
	"github.com/brunoga/jsonpatch/pointer"
	"reflect"
	"sort"
)

func CreatePatch(source, target any) (Patch, error) {
	return diff("", source, target), nil
}

func diff(path string, source, target any) Patch {
	var patch Patch
	if reflect.TypeOf(source) != reflect.TypeOf(target) {
		p := path; if p == "" { p = "/" }
		return Patch{{Op: "replace", Path: p, Value: mustMarshal(target)}}
	}
	switch s := source.(type) {
	case map[string]any:
		t := target.(map[string]any)
		allKeys := make(map[string]struct{})
		for k := range s { allKeys[k] = struct{}{} }
		for k := range t { allKeys[k] = struct{}{} }
		keys := make([]string, 0, len(allKeys))
		for k := range allKeys { keys = append(keys, k) }
		sort.Strings(keys)
		for _, k := range keys {
			p := path + "/" + pointer.EncodeToken(k)
			sVal, sOk := s[k]; tVal, tOk := t[k]
			if sOk && !tOk {
				patch = append(patch, Operation{Op: "remove", Path: p})
			} else if !sOk && tOk {
				patch = append(patch, Operation{Op: "add", Path: p, Value: mustMarshal(tVal)})
			} else if !reflect.DeepEqual(sVal, tVal) {
				patch = append(patch, diff(p, sVal, tVal)...)
			}
		}
	case []any:
		t := target.([]any)
		commonLen := len(s); if len(t) < commonLen { commonLen = len(t) }
		for i := 0; i < commonLen; i++ {
			p := path + "/" + fmt.Sprintf("%d", i)
			if !reflect.DeepEqual(s[i], t[i]) {
				patch = append(patch, diff(p, s[i], t[i])...)
			}
		}
		if len(s) < len(t) {
			for i := len(s); i < len(t); i++ {
				patch = append(patch, Operation{Op: "add", Path: path + "/-", Value: mustMarshal(t[i])})
			}
		} else if len(s) > len(t) {
			for i := len(s) - 1; i >= len(t); i-- {
				patch = append(patch, Operation{Op: "remove", Path: path + "/" + fmt.Sprintf("%d", i)})
			}
		}
	default:
		if !reflect.DeepEqual(source, target) {
			p := path; if p == "" { p = "/" }
			patch = append(patch, Operation{Op: "replace", Path: p, Value: mustMarshal(target)})
		}
	}
	return patch
}

func mustMarshal(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}