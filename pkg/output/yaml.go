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

package output

import (
	"io"

	"go.yaml.in/yaml/v4"
)

type YamlOpt[T any] func(any)

func YamlOptIndentation[T any](ind int) YamlOpt[T] {
	return func(x any) {
		if y, ok := x.(*yamlOutput[T]); ok {
			y.indent = ind
		}
	}
}

func NewYaml[T any](sink io.Writer, opts ...any) Interface[T] {
	o := &yamlOutput[T]{
		enc: yaml.NewEncoder(sink),
	}

	for _, opt := range append([]any{
		YamlOptIndentation[T](2),
	}, opts...) {
		if x, ok := opt.(YamlOpt[T]); ok {
			x(o)
		}
	}
	return o
}

type yamlOutput[T any] struct {
	enc    *yaml.Encoder
	indent int
	items  []*T
}

func (y *yamlOutput[T]) Close() error {
	return y.enc.Close()
}

func (y *yamlOutput[T]) Render() error {
	y.enc.SetIndent(y.indent)
	return y.enc.Encode(y.items)
}

func (y *yamlOutput[T]) Append(items []*T) error {
	y.items = append(y.items, items...)
	return nil
}
