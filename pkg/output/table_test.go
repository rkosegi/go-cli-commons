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
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTableOutput(t *testing.T) {
	items := mock3Items()
	t.Run("default", func(t *testing.T) {
		var out bytes.Buffer
		tbl, err := New[dummyDto]("table", &out)
		assert.NoError(t, err)
		assert.NoError(t, tbl.Append(items))
		assert.NoError(t, tbl.Render())
		assert.NoError(t, tbl.Close())
		assert.Equal(t, `
┌────────────────────┐
│        ITEM        │
├────────────────────┤
│ &{Alice 10 true}   │
│ &{Bob 20 false}    │
│ &{Charlie 30 true} │
└────────────────────┘
`, "\n"+out.String())
	})
	t.Run("custom", func(t *testing.T) {
		var out bytes.Buffer
		tbl, err := New[dummyDto]("table", &out,
			TableOptHeader[dummyDto]("name", "age", "active"),
			TableOptRowMapFunc[dummyDto](func(item *dummyDto) []any {
				return []any{item.Name, item.Age, Bool2Emoji(item.Active)}
			}),
		)
		assert.NoError(t, err)
		assert.NotNil(t, tbl)
		assert.NoError(t, tbl.Append(items))

		assert.NoError(t, tbl.Render())
		assert.NoError(t, tbl.Close())
		assert.Equal(t, `
┌─────────┬─────┬────────┐
│  NAME   │ AGE │ ACTIVE │
├─────────┼─────┼────────┤
│ Alice   │ 10  │ ✅     │
│ Bob     │ 20  │ ❌     │
│ Charlie │ 30  │ ✅     │
└─────────┴─────┴────────┘
`, "\n"+out.String())

	})
}
