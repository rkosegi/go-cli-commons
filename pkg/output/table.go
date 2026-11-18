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

	"github.com/olekukonko/tablewriter"
	"github.com/samber/lo"
)

type TableOpt[T any] func(any)

func defMappingFn[T any](item *T) []any {
	return []any{fmt.Sprintf("%v", item)}
}

func TableOptDefaultRowMapFunc[T any]() TableOpt[T] {
	return TableOptRowMapFunc(defMappingFn[T])
}

func TableOptRowMapFunc[T any](fn func(item *T) []any) TableOpt[T] {
	return func(o any) {
		if x, ok := o.(*tableOutput[T]); ok {
			x.itemMapFn = fn
		}
	}
}

func TableOptDefaultHeader[T any]() TableOpt[T] {
	return TableOptHeader[T]("item")
}

func TableOptHeader[T any](names ...string) TableOpt[T] {
	return func(o any) {
		if x, ok := o.(*tableOutput[T]); ok {
			x.tw.Header(lo.Map(names, func(item string, _ int) any {
				return item
			}))
		}
	}
}

func NewTable[T any](sink io.Writer, opts ...any) Interface[T] {
	t := &tableOutput[T]{
		tw: tablewriter.NewWriter(sink),
	}

	for _, opt := range append([]any{
		TableOptDefaultRowMapFunc[T](),
		TableOptDefaultHeader[T](),
	}, opts...) {
		if x, ok := opt.(TableOpt[T]); ok {
			x(t)
		}
	}
	return t
}

type tableOutput[T any] struct {
	itemMapFn func(item *T) []any
	tw        *tablewriter.Table
}

func (to *tableOutput[T]) Append(items []*T) error {
	return lo.ForEachErr(items, func(item *T, _ int) error {
		if err := to.tw.Append(to.itemMapFn(item)); err != nil {
			return err
		}
		return nil
	})
}

func (to *tableOutput[T]) Render() error {
	return to.tw.Render()
}

func (to *tableOutput[T]) Close() error {
	return to.tw.Close()
}
