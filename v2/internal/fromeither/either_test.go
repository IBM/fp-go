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

package fromeither_test

import (
	"strconv"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	FE "github.com/IBM/fp-go/v2/internal/fromeither"
	IO "github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type (
	// Either is the monad used to instantiate the helpers (fromEither = Identity)
	Either[A any] = E.Either[string, A]
	// IOEither is the monad used to check laziness of the helpers
	IOEither[A any] = IOE.IOEither[string, A]

	state struct {
		a int
		b string
	}
)

var (
	onNone  = F.Constant("none")
	isEven  = func(n int) bool { return n%2 == 0 }
	onOdd   = func(n int) string { return "odd " + strconv.Itoa(n) }
	toEven  = E.FromPredicate(isEven, onOdd)
	toEvenS = F.Flow2(toEven, E.Map[string](strconv.Itoa))
)

func TestFromPredicate_Success(t *testing.T) {
	f := FE.FromPredicate(F.Identity[Either[int]], isEven, onOdd)
	assert.Equal(t, E.Right[string](2), f(2))
}

func TestFromPredicate_Failure(t *testing.T) {
	f := FE.FromPredicate(F.Identity[Either[int]], isEven, onOdd)
	assert.Equal(t, E.Left[int]("odd 3"), f(3))
}

func TestFromOption_Success(t *testing.T) {
	assert.Equal(t, E.Right[string](1), FE.FromOption(F.Identity[Either[int]], onNone)(O.Some(1)))
	assert.Equal(t, E.Right[string](1), FE.MonadFromOption(F.Identity[Either[int]], onNone, O.Some(1)))
}

func TestFromOption_Failure(t *testing.T) {
	assert.Equal(t, E.Left[int]("none"), FE.FromOption(F.Identity[Either[int]], onNone)(O.None[int]()))
	assert.Equal(t, E.Left[int]("none"), FE.MonadFromOption(F.Identity[Either[int]], onNone, O.None[int]()))
}

func TestFromOptionK_Success(t *testing.T) {
	f := FE.FromOptionK[int](F.Identity[Either[int]], onNone)(O.FromPredicate(isEven))
	assert.Equal(t, E.Right[string](2), f(2))
	assert.Equal(t, E.Left[int]("none"), f(3))
}

func TestChainEitherK_Success(t *testing.T) {
	op := FE.ChainEitherK(E.Chain[string, int, string], F.Identity[Either[string]], toEvenS)
	assert.Equal(t, E.Right[string]("2"), op(E.Right[string](2)))
	assert.Equal(t, E.Right[string]("2"), FE.MonadChainEitherK(E.MonadChain[string, int, string], F.Identity[Either[string]], E.Right[string](2), toEvenS))
}

func TestChainEitherK_Failure(t *testing.T) {
	op := FE.ChainEitherK(E.Chain[string, int, string], F.Identity[Either[string]], toEvenS)
	assert.Equal(t, E.Left[string]("odd 3"), op(E.Right[string](3)))
	assert.Equal(t, E.Left[string]("odd 3"), FE.MonadChainEitherK(E.MonadChain[string, int, string], F.Identity[Either[string]], E.Right[string](3), toEvenS))
}

func TestChainEitherK_EdgeCases(t *testing.T) {
	t.Run("short-circuits on Left without calling f", func(t *testing.T) {
		calls := 0
		f := func(n int) Either[string] {
			calls++
			return toEvenS(n)
		}
		op := FE.ChainEitherK(E.Chain[string, int, string], F.Identity[Either[string]], f)
		assert.Equal(t, E.Left[string]("boom"), op(E.Left[int]("boom")))
		assert.Equal(t, E.Left[string]("boom"), FE.MonadChainEitherK(E.MonadChain[string, int, string], F.Identity[Either[string]], E.Left[int]("boom"), f))
		assert.Equal(t, 0, calls)
	})

	t.Run("lazy in IOEither", func(t *testing.T) {
		calls := 0
		f := func(n int) Either[int] {
			calls++
			return E.Right[string](n + 1)
		}
		io := FE.ChainEitherK(IOE.Chain[string, int, int], IOE.FromEither[string, int], f)(IOE.Of[string](1))
		assert.Equal(t, 0, calls)
		for i := range 2 {
			assert.Equal(t, E.Right[string](2), io())
			assert.Equal(t, i+1, calls)
		}
	})
}

func TestChainOptionK_Success(t *testing.T) {
	op := FE.ChainOptionK[int](E.MonadChain[string, int, int], F.Identity[Either[int]], onNone)(O.FromPredicate(isEven))
	assert.Equal(t, E.Right[string](2), op(E.Right[string](2)))
}

func TestChainOptionK_Failure(t *testing.T) {
	op := FE.ChainOptionK[int](E.MonadChain[string, int, int], F.Identity[Either[int]], onNone)(O.FromPredicate(isEven))
	assert.Equal(t, E.Left[int]("none"), op(E.Right[string](3)))
	assert.Equal(t, E.Left[int]("boom"), op(E.Left[int]("boom")))
}

func TestChainFirstEitherK_Success(t *testing.T) {
	op := FE.ChainFirstEitherK(E.Chain[string, int, int], E.Map[string, string, int], F.Identity[Either[string]], toEvenS)
	assert.Equal(t, E.Right[string](2), op(E.Right[string](2)))
	assert.Equal(t, E.Right[string](2), FE.MonadChainFirstEitherK(E.MonadChain[string, int, int], E.MonadMap[string, string, int], F.Identity[Either[string]], E.Right[string](2), toEvenS))
}

func TestChainFirstEitherK_Failure(t *testing.T) {
	op := FE.ChainFirstEitherK(E.Chain[string, int, int], E.Map[string, string, int], F.Identity[Either[string]], toEvenS)
	assert.Equal(t, E.Left[int]("odd 3"), op(E.Right[string](3)))
	assert.Equal(t, E.Left[int]("boom"), op(E.Left[int]("boom")))
	assert.Equal(t, E.Left[int]("odd 3"), FE.MonadChainFirstEitherK(E.MonadChain[string, int, int], E.MonadMap[string, string, int], F.Identity[Either[string]], E.Right[string](3), toEvenS))
}

func TestChainFirstEitherK_EdgeCases(t *testing.T) {
	t.Run("lazy in IOEither and keeps the original value", func(t *testing.T) {
		calls := 0
		f := func(n int) Either[string] {
			calls++
			return E.Right[string](strconv.Itoa(n))
		}
		io := FE.ChainFirstEitherK(IOE.Chain[string, int, int], IOE.Map[string, string, int], IOE.FromEither[string, string], f)(IOE.Of[string](5))
		assert.Equal(t, 0, calls)
		assert.Equal(t, E.Right[string](5), io())
		assert.Equal(t, 1, calls)
	})
}

func TestBindEitherK_Success(t *testing.T) {
	setB := func(b string) func(state) state {
		return func(s state) state {
			s.b = b
			return s
		}
	}
	getB := func(s state) Either[string] { return toEvenS(s.a) }

	bind := FE.BindEitherK(E.Chain[string, state, state], E.Map[string, string, state], F.Identity[Either[string]], setB, getB)
	manual := E.Chain(func(s state) Either[state] {
		return F.Pipe1(getB(s), E.Map[string](F.Flip(setB)(s)))
	})

	for _, s := range []Either[state]{
		E.Right[string](state{a: 2}),
		E.Right[string](state{a: 3}),
		E.Left[state]("boom"),
	} {
		assert.Equal(t, manual(s), bind(s))
	}
	assert.Equal(t, E.Right[string](state{a: 2, b: "2"}), bind(E.Right[string](state{a: 2})))
}

func TestFromEither_Integration(t *testing.T) {
	io := F.Pipe2(
		IOE.Of[string](O.Some(4)),
		IOE.Chain(FE.FromOption(IOE.FromEither[string, int], onNone)),
		FE.ChainEitherK(IOE.Chain[string, int, string], IOE.FromEither[string, string], toEvenS),
	)
	assert.Equal(t, E.Right[string]("4"), IO.Run(io))
}
