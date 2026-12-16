package parser

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// SchemaKind identifies the detected schema format.
type SchemaKind string

const (
	SchemaKindUnknown    SchemaKind = "unknown"
	SchemaKindOpenAPI3   SchemaKind = "openapi3"
	SchemaKindJSONSchema SchemaKind = "jsonschema"
)

// SchemaDoc represents a parsed OpenAPI 3.x fragment or JSON Schema file.
type SchemaDoc struct {
	Path    string
	Kind    SchemaKind
	Models  map[string]*yaml.Node // Model name -> schema mapping node
	Root    *yaml.Node
}

// ParseSchemaFile reads and parses schema.yaml.
func ParseSchemaFile(path string) (*SchemaDoc, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseSchema(path, data)
}

// ParseSchema parses YAML bytes as OpenAPI 3.x or JSON Schema.
func ParseSchema(path string, data []byte) (*SchemaDoc, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("invalid YAML: %w", err)
	}
	if root.Kind == 0 || len(root.Content) == 0 {
		return nil, fmt.Errorf("empty schema document")
	}
	top := root.Content[0]
	if top.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("schema root must be a YAML mapping")
	}

	doc := &SchemaDoc{
		Path:   path,
		Kind:   SchemaKindUnknown,
		Models: map[string]*yaml.Node{},
		Root:   top,
	}

	// Check OpenAPI 3.x: either `openapi: 3.x` or `components.schemas`.
	openapiVal := mappingScalar(top, "openapi")
	components := mappingGet(top, "components")
	var compSchemas *yaml.Node
	if components != nil && components.Kind == yaml.MappingNode {
		compSchemas = mappingGet(components, "schemas")
	}

	if strings.HasPrefix(openapiVal, "3.") || (compSchemas != nil && compSchemas.Kind == yaml.MappingNode) {
		if openapiVal != "" && !strings.HasPrefix(openapiVal, "3.") {
			return nil, fmt.Errorf("unsupported openapi version %q (expected 3.x)", openapiVal)
		}
		if compSchemas == nil || compSchemas.Kind != yaml.MappingNode || len(compSchemas.Content) == 0 {
			return nil, fmt.Errorf("OpenAPI schema must define components.schemas")
		}
		doc.Kind = SchemaKindOpenAPI3
		for i := 0; i+1 < len(compSchemas.Content); i += 2 {
			name := compSchemas.Content[i].Value
			schemaNode := compSchemas.Content[i+1]
			if schemaNode.Kind == yaml.MappingNode {
				doc.Models[name] = schemaNode
			}
		}
		return doc, nil
	}

	// Check JSON Schema: `properties`, `$defs`, or `definitions`.
	rootProps := mappingGet(top, "properties")
	defs := mappingGet(top, "$defs")
	if defs == nil {
		defs = mappingGet(top, "definitions")
	}
	if (rootProps != nil && rootProps.Kind == yaml.MappingNode) || (defs != nil && defs.Kind == yaml.MappingNode) {
		doc.Kind = SchemaKindJSONSchema
		if defs != nil && defs.Kind == yaml.MappingNode {
			for i := 0; i+1 < len(defs.Content); i += 2 {
				name := defs.Content[i].Value
				schemaNode := defs.Content[i+1]
				if schemaNode.Kind == yaml.MappingNode {
					doc.Models[name] = schemaNode
				}
			}
		}
		if rootProps != nil && rootProps.Kind == yaml.MappingNode {
			title := mappingScalar(top, "title")
			if title != "" {
				doc.Models[title] = top
			}
		}
		return doc, nil
	}

	return nil, fmt.Errorf("document is neither OpenAPI 3.x (components.schemas) nor JSON Schema (properties/$defs)")
}

// HasDataRef checks whether a DataRef like "Task.title" or "Task.assignee.name" exists in the schema.
func (d *SchemaDoc) HasDataRef(ref string) bool {
	if d == nil {
		return false
	}
	parts := strings.Split(strings.TrimSpace(ref), ".")
	if len(parts) < 2 {
		return false
	}
	modelName := strings.TrimSuffix(parts[0], "[]")
	modelNode, ok := d.Models[modelName]
	if !ok {
		return false
	}
	return d.hasPropertyPath(modelNode, parts[1:], 0)
}

func (d *SchemaDoc) hasPropertyPath(node *yaml.Node, path []string, depth int) bool {
	if node == nil || depth > 16 || len(path) == 0 {
		return false
	}
	if node.Kind != yaml.MappingNode {
		return false
	}

	// Follow $ref if present.
	if refStr := mappingScalar(node, "$ref"); refStr != "" {
		if target := d.resolveLocalRef(refStr); target != nil {
			if d.hasPropertyPath(target, path, depth+1) {
				return true
			}
		}
	}

	// Check allOf / oneOf / anyOf branches.
	for _, comb := range []string{"allOf", "oneOf", "anyOf"} {
		if seq := mappingGet(node, comb); seq != nil && seq.Kind == yaml.SequenceNode {
			for _, item := range seq.Content {
				if d.hasPropertyPath(item, path, depth+1) {
					return true
				}
			}
		}
	}

	// If current node is an array, unwrap items.
	if mappingScalar(node, "type") == "array" {
		if items := mappingGet(node, "items"); items != nil {
			if d.hasPropertyPath(items, path, depth+1) {
				return true
			}
		}
	}

	seg := strings.TrimSuffix(path[0], "[]")
	props := mappingGet(node, "properties")
	if props == nil || props.Kind != yaml.MappingNode {
		return false
	}
	propNode := mappingGet(props, seg)
	if propNode == nil {
		return false
	}
	if len(path) == 1 {
		return true
	}
	return d.hasPropertyPath(propNode, path[1:], depth+1)
}

func (d *SchemaDoc) resolveLocalRef(ref string) *yaml.Node {
	for _, prefix := range []string{"#/components/schemas/", "#/$defs/", "#/definitions/"} {
		if strings.HasPrefix(ref, prefix) {
			name := strings.TrimPrefix(ref, prefix)
			if m, ok := d.Models[name]; ok {
				return m
			}
		}
	}
	return nil
}

func mappingGet(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func mappingScalar(m *yaml.Node, key string) string {
	n := mappingGet(m, key)
	if n == nil || n.Kind != yaml.ScalarNode {
		return ""
	}
	return strings.TrimSpace(n.Value)
}
