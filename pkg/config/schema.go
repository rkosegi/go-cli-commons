/*
Copyright 2026 Richard Kosegi

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package config

import (
	"os"

	"github.com/kaptinlin/jsonschema"
	"github.com/rkosegi/yaml-toolkit/fluent"
)

type SchemaSource interface {
	Get() (*jsonschema.Schema, error)
}

type schemaSourceCompiled struct {
	cs *jsonschema.Schema
}

func (s *schemaSourceCompiled) Get() (*jsonschema.Schema, error) { return s.cs, nil }

type schemaSourceBytes struct {
	sb []byte
}

func (s *schemaSourceBytes) Get() (*jsonschema.Schema, error) {
	return jsCompiler.Compile(s.sb)
}

func SchemaSourceCompiled(schema *jsonschema.Schema) SchemaSource {
	return &schemaSourceCompiled{cs: schema}
}

func MustSchemaSourceFromBytes(schemaBytes []byte) SchemaSource {
	ss, err := SchemaSourceFromBytes(schemaBytes)
	if err != nil {
		panic(err)
	}
	return ss
}

func SchemaSourceFromBytes(schemaBytes []byte) (SchemaSource, error) {
	return &schemaSourceBytes{sb: schemaBytes}, nil
}

func MustSchemaSourceFromFile(filePath string) SchemaSource {
	ss, err := SchemaSourceFromFile(filePath)
	if err != nil {
		panic(err)
	}
	return ss
}

func SchemaSourceFromFile(path string) (SchemaSource, error) {
	sb, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return SchemaSourceFromBytes(sb)
}

// ValidateFileAgainstSchema takes JSON schema and validates provided file against it.
func ValidateFileAgainstSchema(schema *jsonschema.Schema, filename string) (*jsonschema.EvaluationResult, error) {
	df, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer func(df *os.File) {
		_ = df.Close()
	}(df)
	doc := make(map[string]any)
	if err = fluent.DefaultFileDecoderProvider(filename)(df, &doc); err != nil {
		return nil, err
	}
	return schema.Validate(doc), nil
}

// ValidateFileAgainstSchemaBytes takes JSON schema in form of byte slice, compiles it and then
// validates provided file against it.
func ValidateFileAgainstSchemaBytes(schemaBytes []byte, filename string) (*jsonschema.EvaluationResult, error) {
	schema, err := jsCompiler.Compile(schemaBytes)
	if err != nil {
		return nil, err
	}
	return ValidateFileAgainstSchema(schema, filename)
}
