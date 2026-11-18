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
	"fmt"
	"io"
)

func CompressText(text string, maxLen int) string {
	if len(text) > maxLen {
		return text[0:maxLen-4] + "…" + text[len(text)-5:]
	}
	return text
}

func Bool2Emoji(v bool) string {
	if v {
		return "✅"
	}
	return "❌"
}

type Interface[T any] interface {
	io.Closer
	Render() error
	// Append appends one item to the output
	Append([]*T) error
}

func MustNew[T any](otype string, sink io.Writer, opts ...any) Interface[T] {
	x, err := New[T](otype, sink, opts...)
	if err != nil {
		panic(err)
	}
	return x
}

func New[T any](otype string, sink io.Writer, opts ...any) (Interface[T], error) {
	switch otype {
	case "table":
		return NewTable[T](sink, opts...), nil
	case "json":
		return NewYaml[T](sink, opts...), nil
	case "yaml":
		return nil, nil

	default:
		return nil, fmt.Errorf("unknown output type: %s", otype)
	}
}
