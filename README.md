# JSON Patch & Predicate for Go

A complete, idiomatic Go implementation of [RFC 6902 (JSON Patch)](https://datatracker.ietf.org/doc/html/rfc6902) including the [JSON Predicate extension](https://datatracker.ietf.org/doc/html/draft-snell-json-test-07).

## Features

- **Full RFC 6902 Support**: `add`, `remove`, `replace`, `move`, `copy`, and `test` operations.
- **JSON Predicate Support**: Conditional patching using `if` and `unless` with various operators (`contains`, `defined`, `matches`, `type`, `less`, `more`, `and`, `or`, `not`, `log`, etc.).
- **Patch Generation (Diff)**: Create a JSON Patch by comparing two JSON documents.
- **Atomic Application**: Ensures the document remains unchanged if any operation in the patch fails.
- **Modern Go**: Utilizes `any` (Go 1.18+) and provides a clean, recursive implementation.

## Installation

```bash
go get jsonpatch
```

## Usage

### Applying a Patch

```go
package main

import (
    "fmt"
    "jsonpatch"
)

func main() {
    doc := []byte(`{"name": "John", "age": 30}`)
    patchJSON := []byte(`[
        {"op": "replace", "path": "/name", "value": "Jane"},
        {"op": "add", "path": "/city", "value": "New York"}
    ]`)

    patch, err := jsonpatch.DecodePatch(patchJSON)
    if err != nil {
        panic(err)
    }

    modified, err := jsonpatch.Apply(doc, patch)
    if err != nil {
        panic(err)
    }

    fmt.Println(string(modified))
    // Output: {"name":"Jane","age":30,"city":"New York"}
}
```

### Using JSON Predicates (Conditional Patching)

Predicates allow you to apply operations only if certain conditions are met. This implementation supports `if` and `unless` fields on any operation.

```go
import "github.com/brunoga/jsonpatch/predicate"

// ...
patchJSON := []byte(`[
    {
        "op": "replace", 
        "path": "/status", 
        "value": "active",
        "if": {
            "op": "and",
            "apply": [
                {"op": "test", "path": "/status", "value": "inactive"},
                {"op": "type", "path": "/id", "value": "number"}
            ]
        }
    }
]`)
```

### Generating a Patch (Diff)

Generate a patch that transforms one document into another.

```go
source := map[string]any{"a": 1, "b": 2}
target := map[string]any{"b": 3, "c": 4}

patch, err := jsonpatch.CreatePatch(source, target)
if err != nil {
    panic(err)
}
// Results in a patch with remove /a, replace /b, and add /c
```

### Programmatic Patch Construction (Builder)

You can build patches programmatically, optionally validating them against a template document.

```go
import "github.com/brunoga/jsonpatch/predicate"

// Create a builder. Pass a template JSON to validate operations against it.
// Pass nil to create a freeform patch without validation.
template := []byte(`{"foo": "bar"}`)
builder, err := jsonpatch.NewPatchBuilder(template)
if err != nil {
    panic(err)
}

// Add operations using the fluent predicate package
builder.Replace("/foo", "baz", jsonpatch.WithIf(predicate.Test("/foo", "bar")))
builder.Add("/new", 123)

// This would fail validation because "/invalid" doesn't exist in the template
// err = builder.Remove("/invalid") 

patch := builder.Build()
```

### Working with JSON Pointers

The library exports `pointer` package for manual traversal or validation.

```go
import "github.com/brunoga/jsonpatch/pointer"

ptr, err := pointer.Parse("/foo/bar/0")
value, err := ptr.Resolve(document)
```

## Running Tests

The project maintains high test coverage (>80% for all functions).

```bash
go test -v ./...
go test -cover ./...
```

## License

Apache-2.0
