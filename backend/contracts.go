package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v5"
)

//go:embed contracts/*.schema.json
var contractSchemas embed.FS

var (
	contractSchemaMu    sync.Mutex
	contractSchemaCache = map[string]*jsonschema.Schema{}
)

func compileContractSchema(name string) (*jsonschema.Schema, error) {
	contractSchemaMu.Lock()
	defer contractSchemaMu.Unlock()
	if schema := contractSchemaCache[name]; schema != nil {
		return schema, nil
	}
	data, err := contractSchemas.ReadFile("contracts/" + name)
	if err != nil {
		return nil, err
	}
	data, err = goRegexpCompatibleSchema(data)
	if err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource(name, bytes.NewReader(data)); err != nil {
		return nil, err
	}
	schema, err := c.Compile(name)
	if err != nil {
		return nil, err
	}
	contractSchemaCache[name] = schema
	return schema, nil
}

// JSON Schema patterns use ECMAScript regex, but this Go validator uses RE2.
// Path checks are enforced in validateEntryMedia after this compile-time substitution.
func goRegexpCompatibleSchema(data []byte) ([]byte, error) {
	var schema any
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, err
	}
	var replace func(any)
	replace = func(value any) {
		switch current := value.(type) {
		case map[string]any:
			for key, child := range current {
				if key == "path" {
					if path, ok := child.(map[string]any); ok {
						if pattern, ok := path["pattern"].(string); ok && strings.Contains(pattern, "(?") {
							path["pattern"] = "^.+$"
						}
					}
				}
				replace(child)
			}
		case []any:
			for _, child := range current {
				replace(child)
			}
		}
	}
	replace(schema)
	data, err := json.Marshal(schema)
	if err != nil {
		return nil, fmt.Errorf("prepare contract schema: %w", err)
	}
	return data, nil
}
