package manifest

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

type compiledSchemas map[string]*jsonschema.Schema

type localSchemaLoader struct{}

func (localSchemaLoader) Load(string) (any, error) {
	return nil, errors.New("schema references must stay within the collection schema")
}

// CompileSchemas validates the manifest schemas at import and store open time.
func (m *Manifest) CompileSchemas() error {
	var schemas compiledSchemas
	for name, policy := range m.Collections {
		if len(policy.Schema) == 0 {
			continue
		}
		if len(policy.Schema) > 64<<10 {
			return fmt.Errorf("collection %q schema exceeds 64 KiB", name)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(policy.Schema))
		if err != nil {
			return fmt.Errorf("collection %q schema: %w", name, err)
		}
		compiler := jsonschema.NewCompiler()
		if policy.Scope == ScopeSubmission {
			// Match browser controls even when submissions come from the SDK.
			compiler.AssertFormat()
		}
		compiler.UseLoader(localSchemaLoader{})
		location := "https://hostnow.invalid/schema/" + url.PathEscape(name)
		if err := compiler.AddResource(location, doc); err != nil {
			return fmt.Errorf("collection %q schema: %w", name, err)
		}
		check, err := compiler.Compile(location)
		if err != nil {
			return fmt.Errorf("collection %q schema: %w", name, err)
		}
		if schemas == nil {
			schemas = make(compiledSchemas)
		}
		schemas[name] = check
	}
	for name, policy := range m.Collections {
		if len(policy.Initial) == 0 || schemas[name] == nil {
			continue
		}
		value, err := jsonschema.UnmarshalJSON(bytes.NewReader(policy.Initial))
		if err != nil {
			return fmt.Errorf("collection %q initial record: %w", name, err)
		}
		if err = schemas[name].Validate(value); err != nil {
			return fmt.Errorf("collection %q initial record: %w", name, err)
		}
	}
	m.schemas = schemas
	return nil
}

// ValidateRecord applies the optional policy schema to a decoded JSON object.
func (m *Manifest) ValidateRecord(collection string, payload map[string]any) error {
	if check := m.schemas[collection]; check != nil {
		return check.Validate(payload)
	}
	return nil
}
