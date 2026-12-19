// Copyright (c) 2023 - 2025 IBM Corp.
// All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package tailrec

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestStringerInterface verifies fmt.Stringer implementation
func TestStringerInterface(t *testing.T) {
	t.Run("Bounce String", func(t *testing.T) {
		tramp := Bounce[string](42)
		result := tramp.String()
		assert.Equal(t, "Bounce(42)", result)
	})

	t.Run("Land String", func(t *testing.T) {
		tramp := Land[int]("done")
		result := tramp.String()
		assert.Equal(t, "Land(done)", result)
	})

	t.Run("fmt.Sprint uses String", func(t *testing.T) {
		tramp := Bounce[string](42)
		result := fmt.Sprint(tramp)
		assert.Equal(t, "Bounce(42)", result)
	})
}

// TestFormatterInterface verifies fmt.Formatter implementation
func TestFormatterInterface(t *testing.T) {
	t.Run("default %v format", func(t *testing.T) {
		tramp := Bounce[string](42)
		result := fmt.Sprintf("%v", tramp)
		assert.Equal(t, "Bounce(42)", result)
	})

	t.Run("detailed %+v format for Bounce", func(t *testing.T) {
		tramp := Bounce[string](42)
		result := fmt.Sprintf("%+v", tramp)
		assert.Contains(t, result, "Trampoline[Bounce]")
		assert.Contains(t, result, "Bounce: 42")
		assert.Contains(t, result, "Landed: false")
	})

	t.Run("detailed %+v format for Land", func(t *testing.T) {
		tramp := Land[int]("done")
		result := fmt.Sprintf("%+v", tramp)
		assert.Contains(t, result, "Trampoline[Land]")
		assert.Contains(t, result, "Land: done")
		assert.Contains(t, result, "Landed: true")
	})

	t.Run("%#v format uses String", func(t *testing.T) {
		tramp := Bounce[string](42)
		result := fmt.Sprintf("%#v", tramp)
		assert.Equal(t, "Bounce(42)", result)
	})

	t.Run("%s format", func(t *testing.T) {
		tramp := Land[int]("result")
		result := fmt.Sprintf("%s", tramp)
		assert.Equal(t, "Land(result)", result)
	})

	t.Run("%q format", func(t *testing.T) {
		tramp := Bounce[string](42)
		result := fmt.Sprintf("%q", tramp)
		assert.Equal(t, "\"Bounce(42)\"", result)
	})

	t.Run("unknown verb format", func(t *testing.T) {
		tramp := Bounce[string](42)
		result := fmt.Sprintf("%x", tramp)
		assert.Contains(t, result, "%!x")
		assert.Contains(t, result, "Trampoline[B, L]")
		assert.Contains(t, result, "Bounce(42)")
	})
}
