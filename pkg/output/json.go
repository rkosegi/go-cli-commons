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
	"encoding/json"
	"io"
)

type JsonOpt[T any] func(any)

func JsonOptIndentation[T any](ind string) JsonOpt[T] {
	return func(x any) {
		if y, ok := x.(*jsonOutput[T]); ok {
			y.indent = ind
		}
	}
}

func NewJson[T any](sink io.Writer, opts ...any) Interface[T] {
	o := &jsonOutput[T]{
		enc: json.NewEncoder(sink),
	}

	for _, opt := range append([]any{
		JsonOptIndentation[T]("  "),
	}, opts...) {
		if x, ok := opt.(JsonOpt[T]); ok {
			x(o)
		}
	}
	return o
}

type jsonOutput[T any] struct {
	enc    *json.Encoder
	indent string
	items  []*T
}

func (y *jsonOutput[T]) Close() error {
	return nil
}

func (y *jsonOutput[T]) Render() error {
	y.enc.SetIndent(y.indent, y.indent)
	return y.enc.Encode(y.items)
}

func (y *jsonOutput[T]) Append(items []*T) error {
	y.items = append(y.items, items...)
	return nil
}
