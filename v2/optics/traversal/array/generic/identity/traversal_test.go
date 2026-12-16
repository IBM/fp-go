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
	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	TT "github.com/IBM/fp-go/v2/optics/traversal/testing"
	"github.com/stretchr/testify/assert"
)

type ints []int

var eqInts = EQ.ContraMap(func(as ints) []int { return as })(AR.Eq(EQ.FromStrictEquals[int]()))

func TestFromArray_Success(t *testing.T) {
	assert.Equal(t, ints{2, 4}, FromArray[ints]()(N.Mul(2))(ints{1, 2}))
}

func TestAt_Success(t *testing.T) {
	tr := At[ints, ints, int](0)(F.Identity[func(ints) ints])
	assert.Equal(t, ints{2, 2}, tr(N.Mul(2))(ints{1, 2}))
	assert.Equal(t, ints{}, tr(N.Mul(2))(ints{}))
}

func TestTraversal_Laws(t *testing.T) {
	for _, tr := range []func(func(int) int) func(ints) ints{
		FromArray[ints](),
		At[ints, ints, int](1)(F.Identity[func(ints) ints]),
	} {
		laws := TT.AssertLaws[ints, int](t, eqInts)(tr)
		for _, s := range []ints{nil, {}, {1}, {1, 2, 3}} {
			assert.True(t, laws(s, N.Mul(2), N.Add(1)))
		}
	}
}
