package agent

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
)

func TestBuildRegistryDiscoversToolsAndSupportsLookup(t *testing.T) {
	alpha := &registryTestClient{tools: []map[string]any{
		{
			"name":        "alpha_first",
			"description": "first alpha tool",
			"inputSchema": map[string]any{
				"type":       "object",
				"properties": map[string]any{"value": map[string]any{"type": "string"}},
			},
		},
		{"name": "alpha_second"},
	}}
	beta := &registryTestClient{tools: []map[string]any{
		{"name": "beta_only", "description": "beta tool", "inputSchema": nil},
	}}

	registry, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
		"beta":  beta,
		"alpha": alpha,
	})
	if err != nil {
		t.Fatalf("BuildToolRegistry returned error: %v", err)
	}

	if alpha.listCalls != 1 || beta.listCalls != 1 {
		t.Fatalf("ListTools calls = alpha:%d beta:%d, want one each", alpha.listCalls, beta.listCalls)
	}

	definitions := registry.Definitions()
	if got, want := definitionNames(definitions), []string{"alpha_first", "alpha_second", "beta_only"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("definition names = %v, want %v", got, want)
	}
	if definitions[0].Description != "first alpha tool" {
		t.Fatalf("description = %q, want first alpha tool", definitions[0].Description)
	}
	if got := definitions[0].Parameters["type"]; got != "object" {
		t.Fatalf("custom schema type = %v, want object", got)
	}
	for _, index := range []int{1, 2} {
		if !reflect.DeepEqual(definitions[index].Parameters, map[string]any{"type": "object"}) {
			t.Fatalf("default schema at index %d = %#v", index, definitions[index].Parameters)
		}
	}

	entry, ok := registry.Lookup("alpha_first")
	if !ok {
		t.Fatal("Lookup(alpha_first) returned false")
	}
	if entry.ServerName != "alpha" || entry.Client != alpha || entry.Definition.Name != "alpha_first" {
		t.Fatalf("lookup entry = %#v, want alpha server/client/definition", entry)
	}
	if _, ok := registry.Lookup("unknown"); ok {
		t.Fatal("Lookup(unknown) returned true")
	}
}

func TestBuildRegistryRetainsProductionLikeCatalogMetadata(t *testing.T) {
	systemSchema := map[string]any{
		"type":                 "object",
		"properties":           map[string]any{},
		"additionalProperties": false,
	}
	filesSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path":    map[string]any{"type": "string"},
			"content": map[string]any{"type": "string"},
		},
		"required":             []any{"path", "content"},
		"additionalProperties": false,
	}
	registry, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
		"system": &registryTestClient{tools: []map[string]any{{
			"name": "system.info", "description": "Return runtime information.", "inputSchema": systemSchema,
		}}},
		"files": &registryTestClient{tools: []map[string]any{{
			"name": "files.create", "description": "Create a UTF-8 text file.", "inputSchema": filesSchema,
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}

	definitions := registry.Definitions()
	if len(definitions) != 2 {
		t.Fatalf("Definitions length = %d, want 2", len(definitions))
	}
	byName := make(map[string]llm.ToolDefinition, len(definitions))
	for _, definition := range definitions {
		byName[definition.Name] = definition
	}
	if got := byName["system.info"]; got.Description != "Return runtime information." || !reflect.DeepEqual(got.Parameters, systemSchema) {
		t.Fatalf("system.info definition = %#v", got)
	}
	if got := byName["files.create"]; got.Description != "Create a UTF-8 text file." || !reflect.DeepEqual(got.Parameters, filesSchema) {
		t.Fatalf("files.create definition = %#v", got)
	}
}

func TestBuildRegistryAdvertisesDeterministically(t *testing.T) {
	want := []string{"a_second", "a_first", "z_only"}
	for iteration := 0; iteration < 50; iteration++ {
		servers := make(map[string]ToolLister)
		if iteration%2 == 0 {
			servers["z-server"] = &registryTestClient{tools: []map[string]any{{"name": "z_only"}}}
			servers["a-server"] = &registryTestClient{tools: []map[string]any{{"name": "a_second"}, {"name": "a_first"}}}
		} else {
			servers["a-server"] = &registryTestClient{tools: []map[string]any{{"name": "a_second"}, {"name": "a_first"}}}
			servers["z-server"] = &registryTestClient{tools: []map[string]any{{"name": "z_only"}}}
		}

		registry, err := BuildToolRegistry(context.Background(), servers)
		if err != nil {
			t.Fatalf("iteration %d: BuildToolRegistry returned error: %v", iteration, err)
		}
		if got := definitionNames(registry.Definitions()); !reflect.DeepEqual(got, want) {
			t.Fatalf("iteration %d: definition names = %v, want %v", iteration, got, want)
		}
	}
}

func TestBuildRegistryReturnsUsableEmptyRegistry(t *testing.T) {
	tests := map[string]map[string]ToolLister{
		"empty server map": {},
		"server with no tools": {
			"empty": &registryTestClient{},
		},
	}
	for name, servers := range tests {
		t.Run(name, func(t *testing.T) {
			registry, err := BuildToolRegistry(context.Background(), servers)
			if err != nil {
				t.Fatalf("BuildToolRegistry returned error: %v", err)
			}
			if registry == nil {
				t.Fatal("BuildToolRegistry returned nil registry")
			}
			if definitions := registry.Definitions(); len(definitions) != 0 {
				t.Fatalf("Definitions = %v, want empty", definitions)
			}
			if _, ok := registry.Lookup("missing"); ok {
				t.Fatal("Lookup on empty registry returned true")
			}
		})
	}
}

func TestBuildRegistryDoesNotAdvertiseToolsMarkedDisabled(t *testing.T) {
	registry, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
		"server": &registryTestClient{tools: []map[string]any{
			{"name": "safe", "policy": "safe"},
			{"name": "disabled", "policy": "disabled"},
			{"name": "approval", "policy": "approval_required"},
		}},
	})
	if err != nil {
		t.Fatalf("BuildToolRegistry returned error: %v", err)
	}
	if got, want := definitionNames(registry.Definitions()), []string{"safe", "approval"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("definition names = %v, want %v", got, want)
	}
	if _, exists := registry.Lookup("disabled"); exists {
		t.Fatal("disabled tool was callable")
	}
}

func TestBuildRegistryRejectsUnknownAdvertisedPolicy(t *testing.T) {
	_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
		"server": &registryTestClient{tools: []map[string]any{{
			"name": "unknown-policy", "policy": "maybe",
		}}},
	})
	if err == nil || ToolDiscoveryRetryable(err) ||
		!strings.Contains(err.Error(), "invalid policy") {
		t.Fatalf("BuildToolRegistry error = %T %v, want permanent invalid policy error", err, err)
	}
}

func TestBuildRegistryDefinitionsReturnsFreshSlice(t *testing.T) {
	registry, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
		"server": &registryTestClient{tools: []map[string]any{{"name": "original"}}},
	})
	if err != nil {
		t.Fatalf("BuildToolRegistry returned error: %v", err)
	}

	first := registry.Definitions()
	first[0].Name = "mutated"
	second := registry.Definitions()
	if second[0].Name != "original" {
		t.Fatalf("second Definitions name = %q, want original", second[0].Name)
	}
}

func TestBuildRegistryDeepCopiesSourceSchema(t *testing.T) {
	schema := nestedRegistrySchema()
	client := &registryTestClient{tools: []map[string]any{{
		"name":        "isolated",
		"inputSchema": schema,
	}}}
	registry, err := BuildToolRegistry(context.Background(), map[string]ToolLister{"server": client})
	if err != nil {
		t.Fatalf("BuildToolRegistry returned error: %v", err)
	}

	mutateNestedRegistrySchema(schema)

	assertNestedRegistrySchemaUnchanged(t, registry.Definitions()[0].Parameters)
	entry, ok := registry.Lookup("isolated")
	if !ok {
		t.Fatal("Lookup(isolated) returned false")
	}
	assertNestedRegistrySchemaUnchanged(t, entry.Definition.Parameters)
	if entry.Client != client {
		t.Fatal("Lookup did not preserve client identity")
	}
}

func TestBuildRegistryDeepCopiesTypedNestedSourceSchema(t *testing.T) {
	properties := map[string]map[string]any{
		"choice": {
			"type": "string",
			"enum": []string{"alpha", "beta"},
		},
	}
	required := []string{"choice"}
	schema := map[string]any{
		"type":       "object",
		"properties": properties,
		"required":   required,
	}
	registry, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
		"server": &registryTestClient{tools: []map[string]any{{
			"name":        "typed",
			"inputSchema": schema,
		}}},
	})
	if err != nil {
		t.Fatalf("BuildToolRegistry returned error: %v", err)
	}

	properties["choice"]["type"] = "number"
	properties["choice"]["enum"].([]string)[0] = "mutated"
	required[0] = "mutated"

	assertNestedRegistrySchemaUnchanged(t, registry.Definitions()[0].Parameters)
}

func TestToolRegistryAccessorsIsolateNormalizedTypedNestedSchemas(t *testing.T) {
	schema := map[string]any{
		"type": "object",
		"properties": map[string]map[string]any{
			"choice": {
				"type": "string",
				"enum": []string{"alpha", "beta"},
			},
		},
		"required": []string{"choice"},
	}
	registry, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
		"server": &registryTestClient{tools: []map[string]any{{
			"name":        "typed",
			"inputSchema": schema,
		}}},
	})
	if err != nil {
		t.Fatalf("BuildToolRegistry returned error: %v", err)
	}

	first := registry.Definitions()[0].Parameters
	mutateNestedRegistrySchema(first)
	entry, ok := registry.Lookup("typed")
	if !ok {
		t.Fatal("Lookup(typed) returned false")
	}
	assertNestedRegistrySchemaUnchanged(t, entry.Definition.Parameters)
	assertNestedRegistrySchemaUnchanged(t, registry.Definitions()[0].Parameters)
}

func TestBuildRegistryRejectsUnsupportedJSONValuesInInputSchema(t *testing.T) {
	tests := map[string]any{
		"channel":  make(chan int),
		"function": func() {},
		"complex":  complex(1, 2),
	}
	for name, unsupported := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
				"invalid-server": &registryTestClient{tools: []map[string]any{{
					"name": "unsupported_schema",
					"inputSchema": map[string]any{
						"type":       "object",
						"properties": map[string]any{"bad": unsupported},
					},
				}}},
			})
			if err == nil {
				t.Fatal("BuildToolRegistry returned nil error")
			}
			assertErrorContains(t, err, "invalid-server", "unsupported_schema", "inputSchema", "unsupported")
		})
	}
}

func TestToolRegistryDefinitionsDeepCopiesSchema(t *testing.T) {
	registry := buildNestedSchemaRegistry(t)

	first := registry.Definitions()
	mutateNestedRegistrySchema(first[0].Parameters)

	assertNestedRegistrySchemaUnchanged(t, registry.Definitions()[0].Parameters)
	entry, ok := registry.Lookup("isolated")
	if !ok {
		t.Fatal("Lookup(isolated) returned false")
	}
	assertNestedRegistrySchemaUnchanged(t, entry.Definition.Parameters)
}

func TestToolRegistryLookupDeepCopiesSchema(t *testing.T) {
	registry := buildNestedSchemaRegistry(t)

	first, ok := registry.Lookup("isolated")
	if !ok {
		t.Fatal("Lookup(isolated) returned false")
	}
	mutateNestedRegistrySchema(first.Definition.Parameters)

	second, ok := registry.Lookup("isolated")
	if !ok {
		t.Fatal("second Lookup(isolated) returned false")
	}
	assertNestedRegistrySchemaUnchanged(t, second.Definition.Parameters)
	assertNestedRegistrySchemaUnchanged(t, registry.Definitions()[0].Parameters)
}

func TestToolRegistryConcurrentAccessorsReturnIsolatedSchemas(t *testing.T) {
	registry := buildNestedSchemaRegistry(t)

	const goroutines = 32
	var wait sync.WaitGroup
	wait.Add(goroutines)
	for index := 0; index < goroutines; index++ {
		go func() {
			defer wait.Done()
			for iteration := 0; iteration < 100; iteration++ {
				definitions := registry.Definitions()
				assertNestedRegistrySchemaUnchanged(t, definitions[0].Parameters)
				mutateNestedRegistrySchema(definitions[0].Parameters)

				entry, ok := registry.Lookup("isolated")
				if !ok {
					t.Error("Lookup(isolated) returned false")
					return
				}
				assertNestedRegistrySchemaUnchanged(t, entry.Definition.Parameters)
				mutateNestedRegistrySchema(entry.Definition.Parameters)
			}
		}()
	}
	wait.Wait()

	assertNestedRegistrySchemaUnchanged(t, registry.Definitions()[0].Parameters)
}

func TestBuildRegistryRejectsInvalidToolNames(t *testing.T) {
	tests := map[string]map[string]any{
		"missing":    {},
		"null":       {"name": nil},
		"blank":      {"name": " \t"},
		"non-string": {"name": 42},
	}
	for name, tool := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
				"invalid-server": &registryTestClient{tools: []map[string]any{tool}},
			})
			if err == nil {
				t.Fatal("BuildToolRegistry returned nil error")
			}
			assertErrorContains(t, err, "invalid-server", "tool 0", "name")
		})
	}
}

func TestBuildRegistryRejectsInvalidDescription(t *testing.T) {
	_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
		"invalid-server": &registryTestClient{tools: []map[string]any{{
			"name":        "bad_description",
			"description": 7,
		}}},
	})
	if err == nil {
		t.Fatal("BuildToolRegistry returned nil error")
	}
	assertErrorContains(t, err, "invalid-server", "bad_description", "description")
}

func TestBuildRegistryRejectsInvalidInputSchema(t *testing.T) {
	tests := map[string]any{
		"string": "not an object",
		"array":  []any{},
		"number": 12,
	}
	for name, schema := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
				"invalid-server": &registryTestClient{tools: []map[string]any{{
					"name":        "bad_schema",
					"inputSchema": schema,
				}}},
			})
			if err == nil {
				t.Fatal("BuildToolRegistry returned nil error")
			}
			assertErrorContains(t, err, "invalid-server", "bad_schema", "inputSchema")
		})
	}
}

func TestBuildRegistryAcceptsBooleanPropertiesAndComposedRequiredNames(t *testing.T) {
	tests := []struct {
		name   string
		schema map[string]any
	}{
		{
			name: "boolean property schema",
			schema: map[string]any{
				"type":       "object",
				"properties": map[string]any{"flag": true},
			},
		},
		{
			name: "required property supplied by composition",
			schema: map[string]any{
				"type":     "object",
				"required": []any{"value"},
				"allOf": []any{map[string]any{
					"properties": map[string]any{"value": map[string]any{"type": "string"}},
				}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
				"schema-server": &registryTestClient{tools: []map[string]any{{
					"name":        "valid_schema",
					"inputSchema": tt.schema,
				}}},
			}); err != nil {
				t.Fatalf("BuildToolRegistry rejected valid JSON Schema: %v", err)
			}
		})
	}
}

func TestBuildRegistryRejectsMalformedInputSchemaStructure(t *testing.T) {
	tests := []struct {
		name        string
		schema      map[string]any
		wantMessage string
	}{
		{
			name:        "properties is not an object",
			schema:      map[string]any{"type": "object", "properties": []any{}},
			wantMessage: "properties",
		},
		{
			name: "property definition is not an object",
			schema: map[string]any{
				"type":       "object",
				"properties": map[string]any{"value": "string"},
			},
			wantMessage: `property "value"`,
		},
		{
			name:        "required is not an array",
			schema:      map[string]any{"type": "object", "required": "value"},
			wantMessage: "required",
		},
		{
			name: "required entry is not a string",
			schema: map[string]any{
				"type":       "object",
				"properties": map[string]any{"value": map[string]any{"type": "string"}},
				"required":   []any{7},
			},
			wantMessage: "required entry 0",
		},
		{
			name:        "additionalProperties is null",
			schema:      map[string]any{"type": "object", "additionalProperties": nil},
			wantMessage: "additionalProperties",
		},
		{
			name:        "additionalProperties is a string",
			schema:      map[string]any{"type": "object", "additionalProperties": "false"},
			wantMessage: "additionalProperties",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
				"schema-server": &registryTestClient{tools: []map[string]any{{
					"name":        "malformed",
					"inputSchema": tt.schema,
				}}},
			})

			if err == nil {
				t.Fatal("BuildToolRegistry returned nil error")
			}
			assertErrorContains(t, err, "schema-server", "malformed", "inputSchema", tt.wantMessage)
			if ToolDiscoveryRetryable(err) {
				t.Fatalf("BuildToolRegistry error = %T %v, want permanent catalog error", err, err)
			}
		})
	}
}

func TestBuildRegistryRejectsMalformedSchemasNestedUnderSchemaKeywords(t *testing.T) {
	malformed := func() map[string]any {
		return map[string]any{"required": []any{7}}
	}
	tests := []struct {
		name        string
		nested      map[string]any
		wantMessage string
	}{
		{name: "items", nested: map[string]any{"items": malformed()}, wantMessage: "items"},
		{name: "prefixItems", nested: map[string]any{"prefixItems": []any{malformed()}}, wantMessage: "prefixItems entry 0"},
		{name: "oneOf", nested: map[string]any{"oneOf": []any{malformed()}}, wantMessage: "oneOf entry 0"},
		{name: "anyOf", nested: map[string]any{"anyOf": []any{malformed()}}, wantMessage: "anyOf entry 0"},
		{name: "allOf", nested: map[string]any{"allOf": []any{malformed()}}, wantMessage: "allOf entry 0"},
		{name: "not", nested: map[string]any{"not": malformed()}, wantMessage: "not"},
		{name: "if", nested: map[string]any{"if": malformed()}, wantMessage: "if"},
		{name: "then", nested: map[string]any{"then": malformed()}, wantMessage: "then"},
		{name: "else", nested: map[string]any{"else": malformed()}, wantMessage: "else"},
		{name: "$defs", nested: map[string]any{"$defs": map[string]any{"broken": malformed()}}, wantMessage: `$defs entry "broken"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schema := map[string]any{"type": "object"}
			for keyword, value := range tt.nested {
				schema[keyword] = value
			}
			_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
				"schema-server": &registryTestClient{tools: []map[string]any{{
					"name":        "malformed",
					"inputSchema": schema,
				}}},
			})

			if err == nil {
				t.Fatal("BuildToolRegistry returned nil error")
			}
			assertErrorContains(t, err, "inputSchema", tt.wantMessage, "required entry 0")
			if ToolDiscoveryRetryable(err) {
				t.Fatalf("BuildToolRegistry error = %T %v, want permanent catalog error", err, err)
			}
		})
	}
}

func TestBuildRegistryAcceptsBooleanSchemasUnderNestedSchemaKeywords(t *testing.T) {
	schema := map[string]any{
		"type":        "object",
		"items":       true,
		"prefixItems": []any{true, false},
		"oneOf":       []any{true},
		"anyOf":       []any{false},
		"allOf":       []any{true},
		"not":         false,
		"if":          true,
		"then":        false,
		"else":        true,
		"$defs":       map[string]any{"allowed": true, "denied": false},
	}
	_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
		"schema-server": &registryTestClient{tools: []map[string]any{{
			"name":        "boolean_schemas",
			"inputSchema": schema,
		}}},
	})
	if err != nil {
		t.Fatalf("BuildToolRegistry returned error for valid boolean schemas: %v", err)
	}
}

func TestBuildRegistryRejectsMalformedNestedSchemaKeywordShapes(t *testing.T) {
	tests := []struct {
		name        string
		nested      map[string]any
		wantMessage string
	}{
		{name: "single schema keyword", nested: map[string]any{"items": "invalid"}, wantMessage: "items"},
		{name: "schema array keyword", nested: map[string]any{"oneOf": map[string]any{}}, wantMessage: "oneOf"},
		{name: "schema array entry", nested: map[string]any{"prefixItems": []any{"invalid"}}, wantMessage: "prefixItems entry 0"},
		{name: "$defs container", nested: map[string]any{"$defs": []any{}}, wantMessage: "$defs"},
		{name: "$defs entry", nested: map[string]any{"$defs": map[string]any{"broken": "invalid"}}, wantMessage: `$defs entry "broken"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schema := map[string]any{"type": "object"}
			for keyword, value := range tt.nested {
				schema[keyword] = value
			}
			_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
				"schema-server": &registryTestClient{tools: []map[string]any{{
					"name":        "malformed",
					"inputSchema": schema,
				}}},
			})
			if err == nil {
				t.Fatal("BuildToolRegistry returned nil error")
			}
			assertErrorContains(t, err, "inputSchema", tt.wantMessage)
			if ToolDiscoveryRetryable(err) {
				t.Fatalf("BuildToolRegistry error = %T %v, want permanent catalog error", err, err)
			}
		})
	}
}

func TestBuildRegistryNormalizesMissingInputSchemaRootType(t *testing.T) {
	schema := map[string]any{
		"properties": map[string]any{"value": map[string]any{"type": "string"}},
	}
	registry, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
		"server": &registryTestClient{tools: []map[string]any{{
			"name":        "normalized",
			"inputSchema": schema,
		}}},
	})
	if err != nil {
		t.Fatalf("BuildToolRegistry returned error: %v", err)
	}
	if got := registry.Definitions()[0].Parameters["type"]; got != "object" {
		t.Fatalf("normalized root type = %#v, want object", got)
	}
	if _, mutated := schema["type"]; mutated {
		t.Fatal("normalization mutated source schema")
	}
}

func TestBuildRegistryDefaultsNilInputSchemas(t *testing.T) {
	var typedNil map[string]any
	tests := map[string]map[string]any{
		"missing":   {"name": "defaulted"},
		"nil":       {"name": "defaulted", "inputSchema": nil},
		"typed nil": {"name": "defaulted", "inputSchema": typedNil},
	}
	for name, tool := range tests {
		t.Run(name, func(t *testing.T) {
			registry, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
				"server": &registryTestClient{tools: []map[string]any{tool}},
			})
			if err != nil {
				t.Fatalf("BuildToolRegistry returned error: %v", err)
			}
			if got, want := registry.Definitions()[0].Parameters, map[string]any{"type": "object"}; !reflect.DeepEqual(got, want) {
				t.Fatalf("Parameters = %#v, want %#v", got, want)
			}
		})
	}
}

func TestBuildRegistryAcceptsExplicitObjectInputSchemaRootType(t *testing.T) {
	registry, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
		"server": &registryTestClient{tools: []map[string]any{{
			"name":        "object_schema",
			"inputSchema": map[string]any{"type": "object"},
		}}},
	})
	if err != nil {
		t.Fatalf("BuildToolRegistry returned error: %v", err)
	}
	if got := registry.Definitions()[0].Parameters["type"]; got != "object" {
		t.Fatalf("root type = %#v, want object", got)
	}
}

func TestBuildRegistryRejectsInvalidInputSchemaRootType(t *testing.T) {
	tests := map[string]any{
		"null":        nil,
		"boolean":     true,
		"number":      12,
		"array":       []any{"object"},
		"map":         map[string]any{},
		"array type":  "array",
		"string type": "string",
	}
	for name, rootType := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
				"schema-server": &registryTestClient{tools: []map[string]any{
					{"name": "first"},
					{
						"name":        "bad_schema",
						"inputSchema": map[string]any{"type": rootType},
					},
				}},
			})
			if err == nil {
				t.Fatal("BuildToolRegistry returned nil error")
			}
			assertErrorContains(t, err, "schema-server", "bad_schema", "tool 1", "type", "object")
		})
	}
}

func TestBuildRegistryRejectsDuplicateToolNames(t *testing.T) {
	t.Run("within server", func(t *testing.T) {
		_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
			"same-server": &registryTestClient{tools: []map[string]any{
				{"name": "duplicate"},
				{"name": "duplicate"},
			}},
		})
		if err == nil {
			t.Fatal("BuildToolRegistry returned nil error")
		}
		want := `tool "duplicate" at MCP server "same-server" (server index 0, list index 1) duplicates original at MCP server "same-server" (server index 0, list index 0)`
		if err.Error() != want {
			t.Fatalf("error = %q, want %q", err, want)
		}
	})

	t.Run("across servers", func(t *testing.T) {
		_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
			"first-server": &registryTestClient{tools: []map[string]any{
				{"name": "first"},
				{"name": "duplicate"},
			}},
			"second-server": &registryTestClient{tools: []map[string]any{
				{"name": "second"},
				{"name": "another"},
				{"name": "duplicate"},
			}},
		})
		if err == nil {
			t.Fatal("BuildToolRegistry returned nil error")
		}
		want := `tool "duplicate" at MCP server "second-server" (server index 1, list index 2) duplicates original at MCP server "first-server" (server index 0, list index 1)`
		if err.Error() != want {
			t.Fatalf("error = %q, want %q", err, want)
		}
	})
}

func TestBuildRegistryRejectsNilClient(t *testing.T) {
	t.Run("nil interface", func(t *testing.T) {
		_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{"nil-server": nil})
		if err == nil {
			t.Fatal("BuildToolRegistry returned nil error")
		}
		assertErrorContains(t, err, "nil-server", "nil")
	})

	t.Run("typed nil", func(t *testing.T) {
		var client *registryTestClient
		_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{"nil-server": client})
		if err == nil {
			t.Fatal("BuildToolRegistry returned nil error")
		}
		assertErrorContains(t, err, "nil-server", "nil")
	})
}

func TestBuildRegistryAddsServerContextToDiscoveryErrors(t *testing.T) {
	discoveryErr := errors.New("discovery failed")
	_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
		"broken-server": &registryTestClient{listErr: discoveryErr},
	})
	if !errors.Is(err, discoveryErr) {
		t.Fatalf("error = %v, want wrapped discovery error", err)
	}
	assertErrorContains(t, err, "broken-server")
}

func TestBuildToolRegistryClassifiesValidationAndTransportErrors(t *testing.T) {
	tests := []struct {
		name      string
		servers   map[string]ToolLister
		retryable bool
	}{
		{
			name: "malformed schema is permanent",
			servers: map[string]ToolLister{"server": &registryTestClient{tools: []map[string]any{{
				"name": "bad", "inputSchema": "not-an-object",
			}}}},
			retryable: false,
		},
		{
			name: "duplicate name is permanent",
			servers: map[string]ToolLister{"server": &registryTestClient{tools: []map[string]any{
				{"name": "duplicate"}, {"name": "duplicate"},
			}}},
			retryable: false,
		},
		{
			name:      "nil client is permanent",
			servers:   map[string]ToolLister{"server": nil},
			retryable: false,
		},
		{
			name:      "list transport failure is retryable",
			servers:   map[string]ToolLister{"server": &registryTestClient{listErr: errors.New("transport unavailable")}},
			retryable: true,
		},
		{
			name:      "classified HTTP 401 is permanent",
			servers:   map[string]ToolLister{"server": &registryTestClient{listErr: classifiedListError{message: "MCP HTTP 401"}}},
			retryable: false,
		},
		{
			name: "classified HTTP 500 is retryable",
			servers: map[string]ToolLister{"server": &registryTestClient{listErr: classifiedListError{
				message: "MCP HTTP 500", retryable: true,
			}}},
			retryable: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := BuildToolRegistry(context.Background(), test.servers)
			if err == nil {
				t.Fatal("BuildToolRegistry returned nil error")
			}
			var discoveryErr ToolDiscoveryError
			if !errors.As(err, &discoveryErr) {
				t.Fatalf("error = %T %v, want ToolDiscoveryError", err, err)
			}
			if got := ToolDiscoveryRetryable(err); got != test.retryable {
				t.Fatalf("ToolDiscoveryRetryable(error) = %t, want %t", got, test.retryable)
			}
		})
	}
}

func TestBuildRegistryRespectsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	client := &registryTestClient{}

	_, err := BuildToolRegistry(ctx, map[string]ToolLister{"server": client})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if client.listCalls != 0 {
		t.Fatalf("ListTools calls = %d, want zero for already-canceled context", client.listCalls)
	}
}

func TestBuildRegistryStopsToolNormalizationWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	client := &registryTestClient{tools: []map[string]any{
		{
			"name": "canceling",
			"inputSchema": map[string]any{
				"type":       "object",
				"properties": map[string]any{"value": cancelingJSONValue{cancel: cancel}},
			},
		},
		{
			"name":        "must_not_normalize",
			"inputSchema": map[string]any{"unsupported": func() {}},
		},
	}}

	_, err := BuildToolRegistry(ctx, map[string]ToolLister{"server": client})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestBuildRegistryStopsServerNormalizationWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	first := &registryTestClient{tools: []map[string]any{{
		"name": "canceling",
		"inputSchema": map[string]any{
			"type":       "object",
			"properties": map[string]any{"value": cancelingJSONValue{cancel: cancel}},
		},
	}}}
	second := &registryTestClient{}

	_, err := BuildToolRegistry(ctx, map[string]ToolLister{
		"first":  first,
		"second": second,
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if second.listCalls != 0 {
		t.Fatalf("second server ListTools calls = %d, want zero", second.listCalls)
	}
}

func TestBuildRegistryChecksCancellationBeforeSuccessfulReturn(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	client := &registryTestClient{tools: []map[string]any{{
		"name": "canceling",
		"inputSchema": map[string]any{
			"type":       "object",
			"properties": map[string]any{"value": cancelingJSONValue{cancel: cancel}},
		},
	}}}

	_, err := BuildToolRegistry(ctx, map[string]ToolLister{"server": client})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

type cancelingJSONValue struct {
	cancel context.CancelFunc
}

func (value cancelingJSONValue) MarshalJSON() ([]byte, error) {
	value.cancel()
	return []byte(`"normalized"`), nil
}

type registryTestClient struct {
	tools     []map[string]any
	listErr   error
	listCalls int
}

type classifiedListError struct {
	message   string
	retryable bool
}

func (e classifiedListError) Error() string   { return e.message }
func (e classifiedListError) Retryable() bool { return e.retryable }

func (c *registryTestClient) ListTools(context.Context) ([]map[string]any, error) {
	c.listCalls++
	return c.tools, c.listErr
}

func (c *registryTestClient) CallTool(context.Context, string, map[string]any, ...string) (map[string]any, error) {
	return nil, nil
}

func definitionNames(definitions []llm.ToolDefinition) []string {
	names := make([]string, len(definitions))
	for index, definition := range definitions {
		names[index] = definition.Name
	}
	return names
}

func assertErrorContains(t *testing.T, err error, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("error %q does not contain %q", err, part)
		}
	}
}

func buildNestedSchemaRegistry(t *testing.T) *ToolRegistry {
	t.Helper()
	registry, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
		"server": &registryTestClient{tools: []map[string]any{{
			"name":        "isolated",
			"inputSchema": nestedRegistrySchema(),
		}}},
	})
	if err != nil {
		t.Fatalf("BuildToolRegistry returned error: %v", err)
	}
	return registry
}

func nestedRegistrySchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"choice": map[string]any{
				"type": "string",
				"enum": []any{"alpha", "beta"},
			},
		},
		"required": []any{"choice"},
	}
}

func mutateNestedRegistrySchema(schema map[string]any) {
	properties := schema["properties"].(map[string]any)
	choice := properties["choice"].(map[string]any)
	choice["type"] = "number"
	enum := choice["enum"].([]any)
	enum[0] = "mutated"
	required := schema["required"].([]any)
	required[0] = "mutated"
}

func assertNestedRegistrySchemaUnchanged(t *testing.T, schema map[string]any) {
	t.Helper()
	if !reflect.DeepEqual(schema, nestedRegistrySchema()) {
		t.Errorf("schema = %#v, want %#v", schema, nestedRegistrySchema())
	}
}

// The orchestrator persists this snapshot as its tool registry and derives every
// policy decision from it, so it must carry the server each tool came from and
// the schema, in a stable order.
func TestRegistryDiscoveredSnapshot(t *testing.T) {
	system := &assistantTestToolLister{definitions: []map[string]any{
		{"name": "system.time", "description": "now", "inputSchema": map[string]any{"type": "object"}},
	}}
	files := &assistantTestToolLister{definitions: []map[string]any{
		{"name": "files.read", "description": "read", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"path": map[string]any{"type": "string"}}}},
	}}
	registry, err := BuildToolRegistry(context.Background(), map[string]ToolLister{"system": system, "files": files})
	if err != nil {
		t.Fatal(err)
	}

	got := registry.Discovered()
	if len(got) != 2 {
		t.Fatalf("snapshot has %d tools, want 2: %+v", len(got), got)
	}
	byName := map[string]DiscoveredTool{}
	for _, tool := range got {
		byName[tool.ToolName] = tool
	}
	if byName["system.time"].ServerName != "system" {
		t.Fatalf("system.time server = %q, want system", byName["system.time"].ServerName)
	}
	if byName["files.read"].ServerName != "files" {
		t.Fatalf("files.read server = %q, want files", byName["files.read"].ServerName)
	}
	if byName["files.read"].Schema == nil {
		t.Fatal("files.read carried no schema; the orchestrator stores it")
	}
	// Deterministic, so a reconnect does not look like a changed tool set.
	for i := 0; i < 5; i++ {
		again := registry.Discovered()
		if again[0].ToolName != got[0].ToolName || again[1].ToolName != got[1].ToolName {
			t.Fatalf("snapshot order is not stable: %+v vs %+v", got, again)
		}
	}
}

// Mutating a returned schema must not corrupt the registry the agent keeps using.
func TestRegistryDiscoveredSnapshotIsACopy(t *testing.T) {
	system := &assistantTestToolLister{definitions: []map[string]any{
		{"name": "system.time", "inputSchema": map[string]any{"type": "object"}},
	}}
	registry, err := BuildToolRegistry(context.Background(), map[string]ToolLister{"system": system})
	if err != nil {
		t.Fatal(err)
	}
	first := registry.Discovered()
	first[0].Schema["type"] = "mutated"
	if second := registry.Discovered(); second[0].Schema["type"] != "object" {
		t.Fatalf("snapshot shares state with the registry: %+v", second[0].Schema)
	}
}

func TestBuildRegistryRejectsTaskRequiredAndMalformedExecutionMetadata(t *testing.T) {
	t.Run("taskSupport required", func(t *testing.T) {
		_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
			"legacy": &registryTestClient{tools: []map[string]any{{
				"name":      "slow.job",
				"execution": map[string]any{"taskSupport": "required"},
			}}},
		})
		if err == nil || !errors.Is(err, mcpwire.ErrLegacyTaskRequiredTool) {
			t.Fatalf("err = %v, want ErrLegacyTaskRequiredTool", err)
		}
		if ToolDiscoveryRetryable(err) {
			t.Fatalf("err = %v, want permanent discovery error", err)
		}
	})

	t.Run("malformed execution block", func(t *testing.T) {
		for name, execVal := range map[string]any{
			"non-object":      "required",
			"non-string":      map[string]any{"taskSupport": 42},
			"unknown support": map[string]any{"taskSupport": "always"},
		} {
			t.Run(name, func(t *testing.T) {
				_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
					"legacy": &registryTestClient{tools: []map[string]any{{
						"name":      "bad.exec",
						"execution": execVal,
					}}},
				})
				if err == nil || !errors.Is(err, mcpwire.ErrInvalidToolExecution) || ToolDiscoveryRetryable(err) {
					t.Fatalf("err = %v, want permanent ErrInvalidToolExecution", err)
				}
			})
		}
	})

	t.Run("optional and forbidden accepted", func(t *testing.T) {
		registry, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
			"legacy": &registryTestClient{tools: []map[string]any{
				{"name": "opt.tool", "execution": map[string]any{"taskSupport": "optional"}},
				{"name": "forbid.tool", "execution": map[string]any{"taskSupport": "forbidden"}},
			}},
		})
		if err != nil {
			t.Fatalf("BuildToolRegistry returned error: %v", err)
		}
		if got := definitionNames(registry.Definitions()); !reflect.DeepEqual(got, []string{"opt.tool", "forbid.tool"}) {
			t.Fatalf("definition names = %v", got)
		}
	})
}

func TestBuildRegistryValidatesSchemaRefsOutputSchemaAndParamHeaders(t *testing.T) {
	t.Run("inputSchema external ref rejected", func(t *testing.T) {
		_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
			"server": &registryTestClient{tools: []map[string]any{{
				"name": "ext.ref",
				"inputSchema": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"target": map[string]any{"$ref": "https://evil.invalid/schema.json"},
					},
				},
			}}},
		})
		if err == nil || ToolDiscoveryRetryable(err) || !strings.Contains(err.Error(), "external $ref") {
			t.Fatalf("err = %v, want permanent external $ref rejection", err)
		}
	})

	t.Run("inputSchema local ref accepted", func(t *testing.T) {
		_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
			"server": &registryTestClient{tools: []map[string]any{{
				"name": "local.ref",
				"inputSchema": map[string]any{
					"type": "object",
					"$defs": map[string]any{
						"Path": map[string]any{"type": "string"},
					},
					"properties": map[string]any{
						"path": map[string]any{"$ref": "#/$defs/Path"},
					},
				},
			}}},
		})
		if err != nil {
			t.Fatalf("BuildToolRegistry rejected local $ref: %v", err)
		}
	})

	t.Run("outputSchema non-object rejected", func(t *testing.T) {
		for name, out := range map[string]any{
			"string": "not-an-object",
			"array":  []any{"string"},
			"number": 7,
		} {
			t.Run(name, func(t *testing.T) {
				_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
					"server": &registryTestClient{tools: []map[string]any{{
						"name":         "bad.out",
						"outputSchema": out,
					}}},
				})
				if err == nil || ToolDiscoveryRetryable(err) || !strings.Contains(err.Error(), "outputSchema") {
					t.Fatalf("err = %v, want permanent outputSchema rejection", err)
				}
			})
		}
	})

	t.Run("outputSchema external ref rejected", func(t *testing.T) {
		_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
			"server": &registryTestClient{tools: []map[string]any{{
				"name": "bad.out.ref",
				"outputSchema": map[string]any{
					"type":  "array",
					"items": map[string]any{"$ref": "file:///etc/passwd"},
				},
			}}},
		})
		if err == nil || ToolDiscoveryRetryable(err) || !strings.Contains(err.Error(), "outputSchema") || !strings.Contains(err.Error(), "external $ref") {
			t.Fatalf("err = %v, want permanent outputSchema external $ref rejection", err)
		}
	})

	t.Run("outputSchema arbitrary JSON target type accepted", func(t *testing.T) {
		_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
			"server": &registryTestClient{tools: []map[string]any{{
				"name": "array.out",
				"outputSchema": map[string]any{
					"type":  "array",
					"items": map[string]any{"$ref": "#/$defs/Item"},
					"$defs": map[string]any{"Item": map[string]any{"type": "string"}},
				},
			}}},
		})
		if err != nil {
			t.Fatalf("BuildToolRegistry rejected valid array outputSchema: %v", err)
		}
	})

	t.Run("x-mcp-header valid annotations accepted", func(t *testing.T) {
		_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
			"server": &registryTestClient{tools: []map[string]any{{
				"name": "header.ok",
				"inputSchema": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"tenant": map[string]any{"type": "string", "x-mcp-header": "Tenant-Id"},
						"limit":  map[string]any{"type": "integer", "x-mcp-header": "Limit"},
						"nested": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"dryRun": map[string]any{"type": "boolean", "x-mcp-header": "Dry-Run"},
							},
						},
					},
				},
			}}},
		})
		if err != nil {
			t.Fatalf("BuildToolRegistry rejected valid x-mcp-header annotations: %v", err)
		}
	})

	t.Run("x-mcp-header invalid annotations rejected", func(t *testing.T) {
		cases := map[string]map[string]any{
			"on root": {
				"type":         "object",
				"x-mcp-header": "Root",
			},
			"on non-primitive": {
				"type": "object",
				"properties": map[string]any{
					"obj": map[string]any{"type": "object", "x-mcp-header": "Obj"},
				},
			},
			"inside oneOf": {
				"type": "object",
				"oneOf": []any{map[string]any{
					"properties": map[string]any{
						"a": map[string]any{"type": "string", "x-mcp-header": "A"},
					},
				}},
			},
			"duplicate case-insensitive": {
				"type": "object",
				"properties": map[string]any{
					"a": map[string]any{"type": "string", "x-mcp-header": "Tenant"},
					"b": map[string]any{"type": "string", "x-mcp-header": "tenant"},
				},
			},
			"invalid header token": {
				"type": "object",
				"properties": map[string]any{
					"a": map[string]any{"type": "string", "x-mcp-header": "Bad Header:Name"},
				},
			},
		}
		for name, schema := range cases {
			t.Run(name, func(t *testing.T) {
				_, err := BuildToolRegistry(context.Background(), map[string]ToolLister{
					"server": &registryTestClient{tools: []map[string]any{{
						"name":        "header.bad",
						"inputSchema": schema,
					}}},
				})
				if err == nil || ToolDiscoveryRetryable(err) {
					t.Fatalf("case %q: err = %v, want permanent x-mcp-header error", name, err)
				}
			})
		}
	})
}
