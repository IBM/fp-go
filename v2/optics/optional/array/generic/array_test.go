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

package generic

import (
	"testing"

	AR "github.com/IBM/fp-go/v2/array"
	EQ "github.com/IBM/fp-go/v2/eq"
	OT "github.com/IBM/fp-go/v2/optics/optional/testing"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type ints []int

func TestAt_Success(t *testing.T) {
	as := ints{1, 2, 3}
	assert.Equal(t, O.Of(2), At[ints](1).GetOption(as))
	assert.Equal(t, ints{1, 5, 3}, At[ints](1).Set(5)(as))
	assert.Equal(t, ints{1, 2, 3}, as)
}

func TestAt_Failure(t *testing.T) {
	as := ints{1, 2, 3}
	assert.Equal(t, O.None[int](), At[ints](3).GetOption(as))
	assert.Equal(t, as, At[ints](3).Set(5)(as))
	assert.Equal(t, O.None[int](), At[ints](-1).GetOption(as))
	assert.Equal(t, as, At[ints](-1).Set(5)(as))
}

func TestAt_Laws(t *testing.T) {
	eqa := EQ.FromStrictEquals[int]()
	eqs := EQ.ContraMap(func(as ints) []int { return as })(AR.Eq(eqa))
	for idx := range 3 {
		laws := OT.AssertStrictLaws(t, eqa, eqs)(At[ints](idx))
		for _, as := range []ints{nil, {1}, {1, 2}, {1, 2, 3}} {
			assert.True(t, laws(as, 10, 20))
		}
	}
}
