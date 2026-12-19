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

package testing

import (
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/common"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type box struct {
	value int
}

var (
	eqInt = EQ.FromStrictEquals[int]()
	eqBox = EQ.FromStrictEquals[box]()

	// positive focuses on strictly positive values, Set is a no-op otherwise
	positive = common.MakeOptional(
		F.Flow2(func(b box) int { return b.value }, O.FromPredicate(N.MoreThan(0))),
		func(b box, v int) box {
			if b.value > 0 {
				b.value = v
			}
			return b
		},
	)

	// upsert always writes, even if the focus is absent
	upsert = common.MakeOptional(
		F.Flow2(func(b box) int { return b.value }, O.FromPredicate(N.MoreThan(0))),
		func(b box, v int) box { return box{value: v} },
	)
)

func TestAssertLaws_Success(t *testing.T) {
	laws := AssertLaws(t, eqInt, eqBox)(positive)
	for i := range 5 {
		assert.True(t, laws(box{value: i - 2}, i+1, i+2))
	}
}

func TestAssertStrictLaws_Success(t *testing.T) {
	laws := AssertStrictLaws(t, eqInt, eqBox)(positive)
	for i := range 5 {
		assert.True(t, laws(box{value: i - 2}, i+1, i+2))
	}
}

func TestAssertLaws_EdgeCases(t *testing.T) {
	t.Run("upserting optional satisfies the non strict laws", func(t *testing.T) {
		laws := AssertLaws(t, eqInt, eqBox)(upsert)
		for i := range 5 {
			assert.True(t, laws(box{value: i - 2}, i+1, i+2))
		}
	})
	t.Run("laws hold vacuously when the focus is absent", func(t *testing.T) {
		assert.True(t, OptionalSetGet[box](t, eqInt)(upsert)(box{}, 1))
		assert.True(t, OptionalGetSet[box, int](t, eqBox)(upsert)(box{}))
		assert.True(t, OptionalNoOp[box, int](t, eqBox)(upsert)(box{value: 1}, 2))
	})
}
