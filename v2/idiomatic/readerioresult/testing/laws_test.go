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
	"errors"
	"strconv"
	"testing"

	"github.com/IBM/fp-go/v2/either"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/idiomatic/ioresult"
	RIOR "github.com/IBM/fp-go/v2/idiomatic/readerioresult"
	"github.com/IBM/fp-go/v2/io"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/stretchr/testify/assert"
)

var errBoom = errors.New("boom")

func TestMonadLaws_Success(t *testing.T) {
	eqa := EQ.FromStrictEquals[bool]()
	eqb := EQ.FromStrictEquals[int]()
	eqc := EQ.FromStrictEquals[string]()

	ab := func(a bool) int {
		if a {
			return 1
		}
		return 0
	}

	laws := AssertLaws(t, eqa, eqb, eqc, ab, strconv.Itoa, 7)

	assert.True(t, laws(true))
	assert.True(t, laws(false))
}

func TestEq_Success(t *testing.T) {
	eq := Eq(EQ.FromStrictEquals[int](), 3)
	assert.True(t, eq.Equals(RIOR.Ask[int](), RIOR.Of[int](3)))
	assert.True(t, eq.Equals(RIOR.Left[int, int](errBoom), RIOR.Left[int, int](errBoom)))
}

func TestEq_Failure(t *testing.T) {
	eq := Eq(EQ.FromStrictEquals[int](), 3)
	assert.False(t, eq.Equals(RIOR.Ask[int](), RIOR.Of[int](4)))
	assert.False(t, eq.Equals(RIOR.Left[int, int](errBoom), RIOR.Of[int](3)))
}

// samples are environment dependent computations, including a failure.
func samples() []RIOR.ReaderIOResult[int, int] {
	return []RIOR.ReaderIOResult[int, int]{
		RIOR.Of[int](1),
		RIOR.Ask[int](),
		RIOR.Asks(N.Mul(3)),
		RIOR.Left[int, int](errBoom),
	}
}

// k is an environment dependent Kleisli arrow that fails for negative inputs.
func k(a int) RIOR.ReaderIOResult[int, string] {
	if a < 0 {
		return RIOR.Left[int, string](errBoom)
	}
	return RIOR.Asks(func(r int) string { return strconv.Itoa(a + r) })
}

func TestDerivedLaws_Success(t *testing.T) {
	eqi := Eq(EQ.FromStrictEquals[int](), 5)
	eqs := Eq(EQ.FromStrictEquals[string](), 5)

	for i, fa := range samples() {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			// Map == Chain . Of
			assert.True(t, eqs.Equals(RIOR.MonadMap(fa, strconv.Itoa), RIOR.MonadChain(fa, F.Flow2(strconv.Itoa, RIOR.Of[int, string]))))
			assert.True(t, eqs.Equals(F.Pipe1(fa, RIOR.Map[int](strconv.Itoa)), RIOR.MonadMap(fa, strconv.Itoa)))
			// Ap consistent with Chain
			fab := RIOR.Asks(func(r int) func(int) string { return F.Flow2(N.Add(r), strconv.Itoa) })
			viaChain := RIOR.MonadChain(fab, func(f func(int) string) RIOR.ReaderIOResult[int, string] { return RIOR.MonadMap(fa, f) })
			assert.True(t, eqs.Equals(RIOR.MonadAp(fab, fa), viaChain))
			assert.True(t, eqs.Equals(RIOR.MonadApSeq(fab, fa), viaChain))
			assert.True(t, eqs.Equals(RIOR.MonadApPar(fab, fa), viaChain))
			assert.True(t, eqs.Equals(F.Pipe1(fab, RIOR.Ap[string](fa)), viaChain))
			// ChainFirst keeps the original value
			keep := RIOR.MonadChain(fa, func(a int) RIOR.ReaderIOResult[int, int] { return RIOR.MonadMapTo(k(a), a) })
			assert.True(t, eqi.Equals(RIOR.MonadChainFirst(fa, k), keep))
			assert.True(t, eqi.Equals(F.Pipe1(fa, RIOR.ChainFirst(k)), keep))
			// Chain == curried Chain
			assert.True(t, eqs.Equals(F.Pipe1(fa, RIOR.Chain(k)), RIOR.MonadChain(fa, k)))
			// Flatten == Chain(Identity)
			assert.True(t, eqi.Equals(RIOR.Flatten(RIOR.Of[int](fa)), fa))
			// Flap == Map(apply)
			fns := RIOR.MonadMap(fa, F.Curry2(func(a, b int) int { return a*10 + b }))
			assert.True(t, eqi.Equals(RIOR.MonadFlap(fns, 4), RIOR.MonadMap(fa, func(a int) int { return a*10 + 4 })))
			assert.True(t, eqi.Equals(F.Pipe1(fns, RIOR.Flap[int, int](4)), RIOR.MonadFlap(fns, 4)))
		})
	}
}

func TestLiftMorphisms_Success(t *testing.T) {
	eqs := Eq(EQ.FromStrictEquals[string](), 5)
	f := func(a int) ioresult.IOResult[string] { return ioresult.Of(strconv.Itoa(a)) }

	t.Run("FromIOResult preserves Of and Chain", func(t *testing.T) {
		assert.True(t, eqs.Equals(RIOR.FromIOResult[int](ioresult.Of("x")), RIOR.Of[int]("x")))
		ma := ioresult.Of(3)
		assert.True(t, eqs.Equals(
			RIOR.FromIOResult[int](ioresult.MonadChain(ma, f)),
			RIOR.MonadChain(RIOR.FromIOResult[int](ma), F.Flow2(f, RIOR.FromIOResult[int, string])),
		))
	})
	t.Run("FromReader preserves Of and Chain", func(t *testing.T) {
		assert.True(t, eqs.Equals(RIOR.FromReader(reader.Of[int]("x")), RIOR.Of[int]("x")))
		ma := N.Mul(2)
		g := func(a int) reader.Reader[int, string] { return func(r int) string { return strconv.Itoa(a + r) } }
		assert.True(t, eqs.Equals(
			RIOR.FromReader(reader.MonadChain(ma, g)),
			RIOR.MonadChain(RIOR.FromReader(ma), F.Flow2(g, RIOR.FromReader[int, string])),
		))
	})
	t.Run("FromIO preserves Of and Chain", func(t *testing.T) {
		assert.True(t, eqs.Equals(RIOR.FromIO[int, error](io.Of("x")), RIOR.Of[int]("x")))
		g := F.Flow2(strconv.Itoa, io.Of[string])
		assert.True(t, eqs.Equals(
			RIOR.FromIO[int, error](io.MonadChain(io.Of(3), g)),
			RIOR.MonadChain(RIOR.FromIO[int, error](io.Of(3)), F.Flow2(g, RIOR.FromIO[int, error, string])),
		))
	})
	t.Run("FromEither preserves Of and Chain", func(t *testing.T) {
		assert.True(t, eqs.Equals(RIOR.FromEither[int](either.Of[error]("x")), RIOR.Of[int]("x")))
		g := F.Flow2(strconv.Itoa, either.Of[error, string])
		assert.True(t, eqs.Equals(
			RIOR.FromEither[int](either.MonadChain(either.Of[error](3), g)),
			RIOR.MonadChain(RIOR.FromEither[int](either.Of[error](3)), F.Flow2(g, RIOR.FromEither[int, string])),
		))
	})
}
