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
	"fmt"
	"os"
	"path/filepath"

	"github.com/adrg/xdg"
	"github.com/kaptinlin/jsonschema"
	"github.com/rkosegi/yaml-toolkit/fluent"
)

var (
	jsCompiler = jsonschema.NewCompiler()
)

type loader[T any] struct {
	sv bool
	ss SchemaSource
}

type LoadOpt[T any] func(*loader[T])

func LoadFromFile[T any](filename string, opts ...LoadOpt[T]) (*T, error) {
	l := &loader[T]{}

	for _, opt := range opts {
		opt(l)
	}

	if l.sv {
		s, err := l.ss.Get()
		if err != nil {
			return nil, err
		}
		res, err := ValidateFileAgainstSchema(s, filename)
		if err != nil {
			return nil, err
		}
		if !res.Valid {
			return nil, fmt.Errorf("schema is invalid: %v", res.Errors)
		}
	}
	fdp := fluent.DefaultFileDecoderProvider(filename)
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = f.Close()
	}()
	var cfg T
	err = fdp(f, &cfg)
	return &cfg, err
}

func ValidateAgainstSchemaOpt[T any](source SchemaSource) LoadOpt[T] {
	return func(l *loader[T]) {
		l.sv = true
		l.ss = source
	}
}

func GetRuntimeFilePath(appName, filename string) (string, error) {
	return xdg.RuntimeFile(filepath.Join(appName, filename))
}

func GetConfigFilePath(appName, filename string) (string, error) {
	return xdg.ConfigFile(filepath.Join(appName, filename))
}
