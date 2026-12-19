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

package optiont

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/utils"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/lazy"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

func TestChain_Success(t *testing.T) {
	t.Run("chains Some values", func(t *testing.T) {
		res := ioChain(ioOf(2), F.Flow2(strconv.Itoa, ioOf[string]))
		assert.Equal(t, O.Some("2"), res())
	})

	t.Run("curried Chain runs the effect of the continuation once", func(t *testing.T) {
		count := 0
		res := ioChainC(func(n int) ioO[int] {
			return func() O.Option[int] { count++; return O.Some(n + 1) }
		})(ioOf(1))
		assert.Equal(t, 0, count)
		assert.Equal(t, O.Some(2), res())
		assert.Equal(t, 1, count)
	})
}

func TestChain_Failure(t *testing.T) {
	t.Run("None short-circuits MonadChain", func(t *testing.T) {
		called := false
		res := ioChain(ioNone[int](), func(n int) ioO[int] { called = true; return ioOf(n) })
		assert.Equal(t, O.None[int](), res())
		assert.False(t, called)
	})

	t.Run("None short-circuits Chain", func(t *testing.T) {
		called := false
		res := ioChainC(func(n int) ioO[int] { called = true; return ioOf(n) })(ioNone[int]())
		assert.Equal(t, O.None[int](), res())
		assert.False(t, called)
	})

	t.Run("None short-circuits Map", func(t *testing.T) {
		called := false
		res := ioMapC(func(n int) int { called = true; return n })(ioNone[int]())
		assert.Equal(t, O.None[int](), res())
		assert.False(t, called)
	})

	t.Run("Ap with None function or value", func(t *testing.T) {
		assert.Equal(t, O.None[int](), ioAp(ioNone[func(int) int](), ioOf(1))())
		assert.Equal(t, O.None[int](), ioAp(ioOf(utils.Inc), ioNone[int]())())
		assert.Equal(t, O.None[int](), ioApC[int](ioNone[int]())(ioOf(utils.Inc))())
	})
}

func TestMatchE_Success(t *testing.T) {
	onNone := lazy.Of(io.Of(-1))
	onSome := F.Flow2(utils.Double, io.Of[int])

	t.Run("hits the Some branch", func(t *testing.T) {
		assert.Equal(t, 6, MatchE(io.Chain[O.Option[int], int], onNone, onSome)(ioOf(3))())
		assert.Equal(t, 6, MonadMatchE(ioOf(3), io.MonadChain[O.Option[int], int], onNone, onSome)())
	})

	t.Run("hits the None branch", func(t *testing.T) {
		assert.Equal(t, -1, MatchE(io.Chain[O.Option[int], int], onNone, onSome)(ioNone[int]())())
		assert.Equal(t, -1, MonadMatchE(ioNone[int](), io.MonadChain[O.Option[int], int], onNone, onSome)())
	})
}

func TestGetOrElse_Success(t *testing.T) {
	getOrElse := GetOrElse(io.Chain[O.Option[int], int], lazy.Of(io.Of(-1)), io.Of[int])
	assert.Equal(t, 3, getOrElse(ioOf(3))())
	assert.Equal(t, -1, getOrElse(ioNone[int]())())
}

func TestOrElse_Success(t *testing.T) {
	orElse := OrElse(io.Chain[O.Option[int], O.Option[int]], io.Of[O.Option[int]], lazy.Of(ioOf(2)))

	t.Run("keeps Some", func(t *testing.T) {
		assert.Equal(t, O.Some(1), orElse(ioOf(1))())
	})

	t.Run("replaces None", func(t *testing.T) {
		assert.Equal(t, O.Some(2), orElse(ioNone[int]())())
	})

	t.Run("handler may return None", func(t *testing.T) {
		assert.Equal(t, O.None[int](), OrElse(io.Chain[O.Option[int], O.Option[int]], io.Of[O.Option[int]], ioNone[int])(ioNone[int]())())
	})

	t.Run("handler is not called for Some", func(t *testing.T) {
		called := false
		onNone := func() ioO[int] { called = true; return ioOf(0) }
		assert.Equal(t, O.Some(1), OrElse(io.Chain[O.Option[int], O.Option[int]], io.Of[O.Option[int]], onNone)(ioOf(1))())
		assert.False(t, called)
	})
}

func TestAlt_Success(t *testing.T) {
	fof := io.Of[O.Option[int]]
	fchain := io.MonadChain[O.Option[int], O.Option[int]]
	cchain := io.Chain[O.Option[int], O.Option[int]]

	t.Run("second is not evaluated when first is Some", func(t *testing.T) {
		called := false
		second := func() ioO[int] { called = true; return ioOf(2) }
		assert.Equal(t, O.Some(1), MonadAlt(fof, fchain, ioOf(1), second)())
		assert.Equal(t, O.Some(1), Alt(fof, cchain, second)(ioOf(1))())
		assert.False(t, called)
	})

	t.Run("second is used when first is None", func(t *testing.T) {
		count := 0
		second := func() ioO[int] { count++; return ioOf(2) }
		res := MonadAlt(fof, fchain, ioNone[int](), second)
		assert.Equal(t, 0, count)
		assert.Equal(t, O.Some(2), res())
		assert.Equal(t, 1, count)
		assert.Equal(t, O.Some(2), Alt(fof, cchain, second)(ioNone[int]())())
		assert.Equal(t, 2, count)
	})

	t.Run("both None yields None", func(t *testing.T) {
		assert.Equal(t, O.None[int](), MonadAlt(fof, fchain, ioNone[int](), ioNone[int])())
		assert.Equal(t, O.None[int](), Alt(fof, cchain, ioNone[int])(ioNone[int]())())
	})
}

func TestChainOptionK_Success(t *testing.T) {
	positive := O.FromPredicate(N.MoreThan(0))

	t.Run("FromOptionK lifts the result", func(t *testing.T) {
		assert.Equal(t, O.Some(1), FromOptionK(io.Of[O.Option[int]], positive)(1)())
		assert.Equal(t, O.None[int](), FromOptionK(io.Of[O.Option[int]], positive)(-1)())
	})

	t.Run("ChainOptionK", func(t *testing.T) {
		chain := ChainOptionK(io.Chain[O.Option[int], O.Option[int]], io.Of[O.Option[int]], positive)
		assert.Equal(t, O.Some(42), chain(ioOf(42))())
		assert.Equal(t, O.None[int](), chain(ioOf(-1))())
		assert.Equal(t, O.None[int](), chain(ioNone[int]())())
	})

	t.Run("MonadChainOptionK", func(t *testing.T) {
		fchain := io.MonadChain[O.Option[int], O.Option[int]]
		assert.Equal(t, O.Some(42), MonadChainOptionK(fchain, io.Of[O.Option[int]], ioOf(42), positive)())
		assert.Equal(t, O.None[int](), MonadChainOptionK(fchain, io.Of[O.Option[int]], ioOf(-1), positive)())
		assert.Equal(t, O.None[int](), MonadChainOptionK(fchain, io.Of[O.Option[int]], ioNone[int](), positive)())
	})
}

func TestConstructors_EdgeCases(t *testing.T) {
	assert.Equal(t, O.Some(0), ioOf(0)())
	assert.Equal(t, O.None[int](), ioNone[int]()())
	assert.Equal(t, O.Some(3), OfF(io.MonadMap[int, O.Option[int]], io.Of(3))())
	assert.Equal(t, O.Some(3), SomeF(io.MonadMap[int, O.Option[int]], io.Of(3))())
}
