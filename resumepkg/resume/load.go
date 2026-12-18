package resume

import (
	"bytes"
	_ "embed"
	"encoding/json"

	"github.com/mikeschinkel/go-dt"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// SchemaVersion is the @jsonresume/schema release embedded for validation. To
// move to a newer one, add its schema.json under schema/ and change both lines.
const SchemaVersion = "1.11.0"

//go:embed schema/resume-1.11.0.json
var schemaJSON []byte

// Load reads a resume file, validates it, and returns it with its raw bytes.
func Load(fp dt.Filepath) (r *Resume, raw []byte, err error) {
	raw, err = fp.ReadFile()
	if err != nil {
		err = NewErr(ErrReadingResume, "file", fp, err)
		goto end
	}
	r, err = Parse(raw)
	if err != nil {
		err = WithErr(err, "file", fp)
	}
end:
	return r, raw, err
}

// Parse validates resume JSON against the embedded schema and decodes it.
func Parse(raw []byte) (r *Resume, err error) {
	var schema *jsonschema.Schema
	var doc any

	schema, err = compileSchema()
	if err != nil {
		goto end
	}
	doc, err = jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		err = NewErr(ErrInvalidJSON, err)
		goto end
	}
	err = schema.Validate(doc)
	if err != nil {
		err = NewErr(ErrInvalidResume, "schema_version", SchemaVersion, err)
		goto end
	}
	r = &Resume{}
	err = json.Unmarshal(raw, r)
	if err != nil {
		r = nil
		err = NewErr(ErrInvalidJSON, err)
	}
end:
	return r, err
}

func compileSchema() (schema *jsonschema.Schema, err error) {
	var doc any
	var c *jsonschema.Compiler

	doc, err = jsonschema.UnmarshalJSON(bytes.NewReader(schemaJSON))
	if err != nil {
		goto end
	}
	c = jsonschema.NewCompiler()
	c.AssertFormat()
	err = c.AddResource("resume.json", doc)
	if err != nil {
		goto end
	}
	schema, err = c.Compile("resume.json")
end:
	if err != nil {
		err = NewErr(ErrInvalidSchema, "schema_version", SchemaVersion, err)
	}
	return schema, err
}
