package pointer

import (
	"fmt"
	"strconv"
	"strings"
)

// JSONPointer handles parsing and traversal of JSON Pointers (RFC 6901).
type JSONPointer []string

func Parse(path string) (JSONPointer, error) {
	if path == "" {
		return JSONPointer{}, nil
	}
	if !strings.HasPrefix(path, "/") {
		return nil, fmt.Errorf("invalid path: must start with '/'")
	}
	parts := strings.Split(path, "/")
	tokens := parts[1:]
	decoded := make(JSONPointer, len(tokens))
	for i, token := range tokens {
		decoded[i] = DecodeToken(token)
	}
	return decoded, nil
}

func DecodeToken(token string) string {
	token = strings.ReplaceAll(token, "~1", "/")
	token = strings.ReplaceAll(token, "~0", "~")
	return token
}

func EncodeToken(token string) string {
	token = strings.ReplaceAll(token, "~", "~0")
	token = strings.ReplaceAll(token, "/", "~1")
	return token
}

func (p JSONPointer) TraverseToParent(doc any) (any, string, error) {
	if len(p) == 0 {
		return nil, "", fmt.Errorf("path is empty, cannot find parent")
	}

	current := doc
	for i := 0; i < len(p)-1; i++ {
		token := p[i]
		switch node := current.(type) {
		case map[string]any:
			val, ok := node[token]
			if !ok {
				return nil, "", fmt.Errorf("path not found: key '%s' missing", token)
			}
			current = val
		case []any:
			idx, err := strconv.Atoi(token)
			if err != nil || idx < 0 || idx >= len(node) {
				return nil, "", fmt.Errorf("path not found: index '%s' out of bounds or invalid", token)
			}
			current = node[idx]
		default:
			return nil, "", fmt.Errorf("path not found: unresolvable element at '%s'", token)
		}
	}
	return current, p[len(p)-1], nil
}

func (p JSONPointer) Resolve(doc any) (any, error) {
	if len(p) == 0 {
		return doc, nil
	}
	parent, key, err := p.TraverseToParent(doc)
	if err != nil {
		return nil, err
	}

	switch node := parent.(type) {
	case map[string]any:
		val, ok := node[key]
		if !ok {
			return nil, fmt.Errorf("path not found: key '%s' missing", key)
		}
		return val, nil
	case []any:
		idx, err := strconv.Atoi(key)
		if err != nil || idx < 0 || idx >= len(node) {
			return nil, fmt.Errorf("path not found: index '%s' out of bounds or invalid", key)
		}
		return node[idx], nil
	default:
		return nil, fmt.Errorf("path not found: parent is not a container")
	}
}
