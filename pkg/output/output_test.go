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
	"testing"

	"github.com/stretchr/testify/assert"
)

type dummyDto struct {
	Name   string `json:"name"`
	Age    int    `json:"age"`
	Active bool   `json:"active"`
}

func mock3Items() []*dummyDto {
	return []*dummyDto{
		{Name: "Alice", Age: 10, Active: true},
		{Name: "Bob", Age: 20, Active: false},
		{Name: "Charlie", Age: 30, Active: true},
	}
}

func TestCompressText(t *testing.T) {
	in := "Aptent quis, tellus eu ante malesuada"
	assert.Equal(t, "Aptent…suada", CompressText(in, 10))
	assert.Equal(t, "Aptent quis…suada", CompressText(in, 15))
	assert.Equal(t, "Aptent quis, tel…suada", CompressText(in, 20))
	assert.Equal(t, "Aptent quis, tellus e…suada", CompressText(in, 25))
	assert.Equal(t, in, CompressText(in, len(in)))
}
