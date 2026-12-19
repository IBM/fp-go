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

package option

import (
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/common"
	LT "github.com/IBM/fp-go/v2/optics/lens/testing"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type fcBox struct {
	n int
}

var (
	fcBoxN = L.MakeLens(
		func(b fcBox) int { return b.n },
		func(b fcBox, n int) fcBox { b.n = n; return b },
	)
	fcBoxNRef = L.MakeLensRef(
		func(b *fcBox) int { return b.n },
		func(b *fcBox, n int) *fcBox { b.n = n; return b },
	)
	fcBoxOpt = L.MakeLens(
		func(b fcOptBox) O.Option[int] { return b.n },
		func(b fcOptBox, n O.Option[int]) fcOptBox { b.n = n; return b },
	)
	fcBoxOptRef = L.MakeLensRef(
		func(b *fcOptBox) O.Option[int] { return b.n },
		func(b *fcOptBox, n O.Option[int]) *fcOptBox { b.n = n; return b },
	)
	fcPositive = func(n int) bool { return n > 0 }
)

type fcOptBox struct {
	n O.Option[int]
}

func TestFromPredicate_Characterisation(t *testing.T) {
	t.Run("value variant", func(t *testing.T) {
		l := FromPredicate[fcBox](fcPositive, -1)(fcBoxN)
		assert.Equal(t, O.Some(3), l.Get(fcBox{3}))
		assert.Equal(t, O.None[int](), l.Get(fcBox{0}))
		assert.Equal(t, fcBox{-1}, l.Set(O.None[int]())(fcBox{3}))
		assert.Equal(t, fcBox{5}, l.Set(O.Some(5))(fcBox{3}))
		assert.Equal(t, "Lens", l.String())
		LT.AssertLaws(t, O.Eq(EQ.FromStrictEquals[int]()), EQ.FromStrictEquals[fcBox]())(l)(fcBox{3}, O.Some(7))
	})

	t.Run("ref variant copies and handles nil", func(t *testing.T) {
		l := FromPredicateRef[fcBox](fcPositive, -1)(fcBoxNRef)
		orig := &fcBox{3}
		assert.Equal(t, &fcBox{-1}, l.Set(O.None[int]())(orig))
		assert.Equal(t, &fcBox{3}, orig)
		assert.Equal(t, &fcBox{4}, l.Set(O.Some(4))(nil))
		assert.Equal(t, "Lens", l.String())
	})
}

func TestFromNullableProp_Characterisation(t *testing.T) {
	isPositive := O.FromPredicate(fcPositive)

	t.Run("value variant", func(t *testing.T) {
		l := FromNullableProp[fcBox](isPositive, 10)(fcBoxN)
		assert.Equal(t, 3, l.Get(fcBox{3}))
		assert.Equal(t, 10, l.Get(fcBox{-3}))
		assert.Equal(t, fcBox{-5}, l.Set(-5)(fcBox{3}))
		assert.Equal(t, "Lens", l.String())
	})

	t.Run("ref variant copies and handles nil", func(t *testing.T) {
		l := FromNullablePropRef[fcBox](isPositive, 10)(fcBoxNRef)
		orig := &fcBox{3}
		assert.Equal(t, &fcBox{8}, l.Set(8)(orig))
		assert.Equal(t, &fcBox{3}, orig)
		assert.Equal(t, &fcBox{2}, l.Set(2)(nil))
		assert.Equal(t, 10, l.Get(&fcBox{0}))
	})
}

func TestFromOption_Characterisation(t *testing.T) {
	t.Run("value variant", func(t *testing.T) {
		l := FromOption[fcOptBox](10)(fcBoxOpt)
		assert.Equal(t, 10, l.Get(fcOptBox{O.None[int]()}))
		assert.Equal(t, 3, l.Get(fcOptBox{O.Some(3)}))
		assert.Equal(t, fcOptBox{O.Some(4)}, l.Set(4)(fcOptBox{O.None[int]()}))
		assert.Equal(t, "Lens", l.String())
		LT.AssertLaws(t, EQ.FromStrictEquals[int](), EQ.FromStrictEquals[fcOptBox]())(l)(fcOptBox{O.Some(1)}, 9)
	})

	t.Run("ref variant copies and handles nil", func(t *testing.T) {
		l := FromOptionRef[fcOptBox](10)(fcBoxOptRef)
		orig := &fcOptBox{O.None[int]()}
		assert.Equal(t, &fcOptBox{O.Some(4)}, l.Set(4)(orig))
		assert.Equal(t, &fcOptBox{O.None[int]()}, orig)
		assert.Equal(t, &fcOptBox{O.Some(1)}, l.Set(1)(nil))
	})
}

func TestSet_Characterisation(t *testing.T) {
	assert.Equal(t, fcOptBox{O.Some(2)}, Set[fcOptBox](2)(fcBoxOpt)(fcOptBox{O.None[int]()}))
	assert.Equal(t,
		F.Pipe1(fcOptBox{O.None[int]()}, fcBoxOpt.Set(O.Some(2))),
		F.Pipe1(fcOptBox{O.None[int]()}, Set[fcOptBox](2)(fcBoxOpt)),
	)
}
