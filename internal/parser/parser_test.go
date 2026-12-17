package parser_test

import (
	"testing"

	"github.com/whiteye8780/specgate/internal/parser"
)

func TestParseMarkdown(t *testing.T) {
	src := `---
id: test-doc
status: draft
profile: standard
---

# Title

## Non-Goals
- Item one

| ColA | ColB |
| :--- | :--- |
| val1 | val2 |
`
	doc := parser.ParseMarkdown("test.md", []byte(src))
	if !doc.Frontmatter.Present || doc.Frontmatter.Values["id"] != "test-doc" {
		t.Fatalf("frontmatter parse failed: %+v", doc.Frontmatter)
	}
	if len(doc.Sections) < 2 || len(doc.Tables) != 1 {
		t.Fatalf("unexpected sections=%d tables=%d", len(doc.Sections), len(doc.Tables))
	}
}

func TestParseMarkdownWithBOMAndCROnly(t *testing.T) {
	src := "\uFEFF---\rid: cr-doc\rstatus: draft\rprofile: lite\r---\r\r## Non-Goals\r- Item\r"
	doc := parser.ParseMarkdown("cr.md", []byte(src))
	if !doc.Frontmatter.Present || doc.Frontmatter.Values["id"] != "cr-doc" {
		t.Fatalf("frontmatter parse failed with BOM+CR: %+v", doc.Frontmatter)
	}
	if len(doc.Sections) != 1 || doc.Sections[0].Heading.Line != 7 {
		t.Fatalf("expected Non-Goals heading at line 7, got sections=%+v", doc.Sections)
	}
}

func TestParseGherkin(t *testing.T) {
	src := `Feature: Demo
  Scenario: Happy path
    Given user is logged in
    Then dashboard is shown

  @error
  Scenario: Invalid input
    Given invalid email
    Then 400 error is returned
`
	scenarios := parser.ParseGherkin(src, 10)
	if len(scenarios) != 2 {
		t.Fatalf("expected 2 scenarios, got %d", len(scenarios))
	}
	if scenarios[0].IsErrorScenario() {
		t.Errorf("scenario 0 should not be error scenario")
	}
	if !scenarios[1].IsErrorScenario() {
		t.Errorf("scenario 1 should be error scenario")
	}
}

func TestParseSchemaOpenAPIAndJSONSchema(t *testing.T) {
	openapi := `
openapi: 3.1.0
components:
  schemas:
    User:
      type: object
      properties:
        profile:
          $ref: "#/components/schemas/Profile"
    Profile:
      type: object
      properties:
        name:
          type: string
`
	doc, err := parser.ParseSchema("schema.yaml", []byte(openapi))
	if err != nil {
		t.Fatalf("ParseSchema OpenAPI failed: %v", err)
	}
	if !doc.HasDataRef("User.profile.name") {
		t.Errorf("expected User.profile.name to resolve across $ref")
	}
	if doc.HasDataRef("User.missing") {
		t.Errorf("expected User.missing to be false")
	}

	jsonSchema := `
$schema: https://json-schema.org/draft/2020-12/schema
title: Order
type: object
properties:
  id:
    type: string
`
	jdoc, err := parser.ParseSchema("json.yaml", []byte(jsonSchema))
	if err != nil {
		t.Fatalf("ParseSchema JSON Schema failed: %v", err)
	}
	if !jdoc.HasDataRef("Order.id") {
		t.Errorf("expected Order.id to resolve")
	}
}
