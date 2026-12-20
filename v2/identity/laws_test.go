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

package identity

import (
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	FT "github.com/IBM/fp-go/v2/internal/functor/testing"
	MT "github.com/IBM/fp-go/v2/internal/monad/testing"
	N "github.com/IBM/fp-go/v2/number"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

type lawState struct {
	X int
	Y string
}

func TestLaws_Monad(t *testing.T) {
	ab := strconv.Itoa
	bc := S.Size

	laws := MT.MonadAssertLaws(t,
		EQ.FromStrictEquals[int](),
		EQ.FromStrictEquals[string](),
		EQ.FromStrictEquals[int](),

		Monad[int, int](),
		Monad[func(int) int, int](),
		Monad[func(string) int, int](),
		Monad[func(func(int) string) string, int](),

		Monad[func(string) int, func(func(int) string) func(int) int](),

		Monad[func(int) string, string](),
		Monad[func(int) string, func(int) int](),

		Monad[int, int](),
		Monad[int, string](),
		Monad[int, int](),
		Monad[string, int](),

		ab,
		bc,
	)

	for i := range 10 {
		assert.True(t, laws(i*7-20))
	}
}

func TestLaws_Functor(t *testing.T) {
	laws := FT.AssertLaws(t,
		EQ.FromStrictEquals[int](),
		EQ.FromStrictEquals[int](),
		MonadMap[int, int],
		MonadMap[int, string],
		MonadMap[int, int],
		MonadMap[string, int],
		strconv.Itoa,
		S.Size,
	)

	for i := range 10 {
		assert.True(t, laws(i))
	}
}

func TestLaws_DerivedOps(t *testing.T) {
	t.Run("Map equals Chain composed with Of", func(t *testing.T) {
		for i := range 10 {
			assert.Equal(t, Map(strconv.Itoa)(i), Chain(F.Flow2(strconv.Itoa, Of[string]))(i))
		}
	})

	t.Run("Ap is consistent with Chain", func(t *testing.T) {
		f := N.Mul(3)
		for i := range 10 {
			viaChain := F.Pipe1(Of(f), Chain(func(g func(int) int) int {
				return F.Pipe1(Of(i), Map(g))
			}))
			assert.Equal(t, viaChain, F.Pipe1(Of(f), Ap[int](i)))
		}
	})

	t.Run("Monad and curried variants agree", func(t *testing.T) {
		f := N.Add(5)
		for i := range 10 {
			assert.Equal(t, Map(f)(i), MonadMap(i, f))
			assert.Equal(t, Chain(f)(i), MonadChain(i, f))
			assert.Equal(t, Ap[int](i)(f), MonadAp(f, i))
			assert.Equal(t, Flap[int](i)(f), MonadFlap(f, i))
			assert.Equal(t, MapTo[int]("x")(i), MonadMapTo(i, "x"))
			assert.Equal(t, ChainFirst(f)(i), MonadChainFirst(i, f))
		}
	})

	t.Run("ChainFirst keeps original value and runs the function once", func(t *testing.T) {
		calls := 0
		seen := ""
		result := F.Pipe1(42, ChainFirst(func(n int) string {
			calls++
			seen = strconv.Itoa(n)
			return seen
		}))
		assert.Equal(t, 42, result)
		assert.Equal(t, 1, calls)
		assert.Equal(t, "42", seen)
	})

	t.Run("Flap equals Ap", func(t *testing.T) {
		f := N.Sub(1)
		assert.Equal(t, Ap[int](10)(f), Flap[int](10)(f))
		assert.Equal(t, 9, Flap[int](10)(f))
	})

	t.Run("MakeTraversable with Of equals Of", func(t *testing.T) {
		traverse := MakeTraversable[int, int, int]()
		for i := range 10 {
			assert.Equal(t, Of(i), traverse(Of[int])(i))
		}
	})
}

func TestLaws_DoNotation(t *testing.T) {
	setX := func(x int) func(lawState) lawState {
		return func(s lawState) lawState { s.X = x; return s }
	}
	setY := func(y string) func(lawState) lawState {
		return func(s lawState) lawState { s.Y = y; return s }
	}

	t.Run("Bind matches manual code", func(t *testing.T) {
		f := func(s lawState) int { return s.X + 1 }
		s := lawState{X: 1, Y: "a"}
		assert.Equal(t, setX(f(s))(s), Bind(setX, f)(s))
	})

	t.Run("Let matches manual code", func(t *testing.T) {
		f := func(s lawState) string { return s.Y + strconv.Itoa(s.X) }
		s := lawState{X: 3, Y: "b"}
		assert.Equal(t, setY(f(s))(s), Let(setY, f)(s))
	})

	t.Run("Bind and Let coincide", func(t *testing.T) {
		f := func(s lawState) int { return s.X * 2 }
		s := lawState{X: 4}
		assert.Equal(t, Let(setX, f)(s), Bind(setX, f)(s))
	})

	t.Run("LetTo and ApS match manual code", func(t *testing.T) {
		s := lawState{X: 1}
		assert.Equal(t, setY("c")(s), LetTo(setY, "c")(s))
		assert.Equal(t, setY("c")(s), ApS(setY, "c")(s))
	})

	t.Run("BindTo matches manual code", func(t *testing.T) {
		mk := func(x int) lawState { return lawState{X: x} }
		assert.Equal(t, mk(7), BindTo(mk)(7))
	})

	t.Run("full pipeline matches manual code", func(t *testing.T) {
		result := F.Pipe3(
			Do(lawState{}),
			Bind(setX, F.Constant1[lawState](10)),
			Let(setY, func(s lawState) string { return strconv.Itoa(s.X) }),
			Map(func(s lawState) string { return s.Y + "!" }),
		)
		assert.Equal(t, "10!", result)
	})
}
