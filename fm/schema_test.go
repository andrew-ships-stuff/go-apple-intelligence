package fm

import (
	"encoding/json"
	"testing"
)

// schemaDoc mirrors the JSON-Schema-shaped document produced by
// FMGenerationSchemaGetJSONString (observed format: title/properties/
// required, with nested schemas collected under $defs).
type schemaDoc struct {
	Title      string `json:"title"`
	Type       string `json:"type"`
	Properties map[string]struct {
		Description string `json:"description"`
		Type        string `json:"type"`
	} `json:"properties"`
	Required []string                   `json:"required"`
	Defs     map[string]json.RawMessage `json:"$defs"`
}

func parseSchemaDoc(t *testing.T, raw string) schemaDoc {
	t.Helper()
	if !json.Valid([]byte(raw)) {
		t.Fatalf("schema output is not valid JSON: %s", raw)
	}
	var doc schemaDoc
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		t.Fatalf("unmarshalling schema JSON: %v\nraw: %s", err, raw)
	}
	return doc
}

func has(haystack []string, needle string) bool {
	for _, h := range haystack {
		if h == needle {
			return true
		}
	}
	return false
}

func TestSchemaJSONRoundTrip(t *testing.T) {
	s := NewSchema("Person", "A fictional person").
		AddField("name", "full name", "string", false).
		AddField("nickname", "preferred name", "string", true).
		AddField("age", "age in years", "integer", false)
	if s.ref == nil {
		t.Fatal("NewSchema returned a nil ref")
	}

	raw, err := s.JSON()
	if err != nil {
		t.Fatalf("Schema.JSON: %v", err)
	}
	doc := parseSchemaDoc(t, raw)

	if doc.Title != "Person" {
		t.Errorf("title = %q, want %q", doc.Title, "Person")
	}
	if doc.Type != "object" {
		t.Errorf("type = %q, want %q", doc.Type, "object")
	}
	if len(doc.Properties) != 3 {
		t.Errorf("got %d properties, want 3: %s", len(doc.Properties), raw)
	}
	if p, ok := doc.Properties["name"]; !ok || p.Type != "string" || p.Description != "full name" {
		t.Errorf(`property "name" = %+v`, p)
	}
	if p, ok := doc.Properties["age"]; !ok || p.Type != "integer" {
		t.Errorf(`property "age" = %+v`, p)
	}
	// Required fields must be listed; the optional one must not.
	if !has(doc.Required, "name") || !has(doc.Required, "age") {
		t.Errorf("required = %v, want it to contain name and age", doc.Required)
	}
	if has(doc.Required, "nickname") {
		t.Errorf("required = %v, must not contain the optional field nickname", doc.Required)
	}
}

func TestSchemaAddReference(t *testing.T) {
	inner := NewSchema("Address", "A postal address").
		AddField("city", "city name", "string", false)
	outer := NewSchema("Person", "").
		AddField("name", "full name", "string", false).
		AddReference(inner)

	raw, err := outer.JSON()
	if err != nil {
		t.Fatalf("Schema.JSON with reference: %v", err)
	}
	doc := parseSchemaDoc(t, raw)

	def, ok := doc.Defs["Address"]
	if !ok {
		t.Fatalf("referenced schema missing from $defs: %s", raw)
	}
	var innerDoc schemaDoc
	if err := json.Unmarshal(def, &innerDoc); err != nil {
		t.Fatalf("unmarshalling $defs.Address: %v", err)
	}
	if innerDoc.Title != "Address" {
		t.Errorf("$defs.Address title = %q, want %q", innerDoc.Title, "Address")
	}
	if p, ok := innerDoc.Properties["city"]; !ok || p.Type != "string" {
		t.Errorf(`$defs.Address property "city" = %+v`, p)
	}
	if _, ok := doc.Properties["name"]; !ok {
		t.Errorf(`outer property "name" missing: %s`, raw)
	}
}

func TestSchemaInvalidTypeName(t *testing.T) {
	s := NewSchema("Bad", "").AddField("x", "x", "bogus_type", false)
	_, err := s.JSON()
	if err == nil {
		t.Fatal("JSON() succeeded with an invalid field type, want an error")
	}
	t.Logf("invalid type error (expected): %v", err)
}
