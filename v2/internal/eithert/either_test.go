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

package eithert

import (
	"strconv"
	"testing"

	ET "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/utils"
	"github.com/IBM/fp-go/v2/io"
	"github.com/stretchr/testify/assert"
)

// counted returns an IO that increments the counter every time it is executed
func counted[A any](counter *int, value A) io.IO[A] {
	return func() A {
		*counter++
		return value
	}
}

func TestChain_Success(t *testing.T) {
	t.Run("chains Right values", func(t *testing.T) {
		res := ioChain(ioOf(2), F.Flow2(strconv.Itoa, ioOf[string]))
		assert.Equal(t, ET.Right[string]("2"), res())
	})

	t.Run("curried Chain runs the effect of the continuation once", func(t *testing.T) {
		count := 0
		res := ioChainC(func(n int) ioE[int] { return counted(&count, ET.Right[string](n+1)) })(ioOf(1))
		assert.Equal(t, 0, count)
		assert.Equal(t, ET.Right[string](2), res())
		assert.Equal(t, 1, count)
	})
}

func TestChain_Failure(t *testing.T) {
	t.Run("Left short-circuits MonadChain", func(t *testing.T) {
		called := false
		res := ioChain(ioLeft[int]("e"), func(n int) ioE[int] { called = true; return ioOf(n) })
		assert.Equal(t, ET.Left[int]("e"), res())
		assert.False(t, called)
	})

	t.Run("Left short-circuits Chain", func(t *testing.T) {
		called := false
		res := ioChainC(func(n int) ioE[int] { called = true; return ioOf(n) })(ioLeft[int]("e"))
		assert.Equal(t, ET.Left[int]("e"), res())
		assert.False(t, called)
	})

	t.Run("Left short-circuits Map", func(t *testing.T) {
		called := false
		res := ioMapC(func(n int) int { called = true; return n })(ioLeft[int]("e"))
		assert.Equal(t, ET.Left[int]("e"), res())
		assert.False(t, called)
	})

	t.Run("Ap with Left function or value", func(t *testing.T) {
		assert.Equal(t, ET.Left[int]("ef"), ioAp(ioLeft[func(int) int]("ef"), ioOf(1))())
		assert.Equal(t, ET.Left[int]("ea"), ioAp(ioOf(utils.Inc), ioLeft[int]("ea"))())
		assert.Equal(t, ET.Left[int]("ea"), ioApC[int](ioLeft[int]("ea"))(ioOf(utils.Inc))())
	})
}

func TestBiMap_Success(t *testing.T) {
	fmap := io.MonadMap[ET.Either[string, int], ET.Either[int, string]]
	cmap := io.Map[ET.Either[string, int], ET.Either[int, string]]

	t.Run("maps the Right side", func(t *testing.T) {
		assert.Equal(t, ET.Right[int]("3"), MonadBiMap(fmap, ioOf(3), utils.StringLen, strconv.Itoa)())
		assert.Equal(t, ET.Right[int]("3"), BiMap(cmap, utils.StringLen, strconv.Itoa)(ioOf(3))())
	})

	t.Run("maps the Left side", func(t *testing.T) {
		assert.Equal(t, ET.Left[string](4), MonadBiMap(fmap, ioLeft[int]("boom"), utils.StringLen, strconv.Itoa)())
		assert.Equal(t, ET.Left[string](4), BiMap(cmap, utils.StringLen, strconv.Itoa)(ioLeft[int]("boom"))())
	})
}

func TestMapLeft_Success(t *testing.T) {
	fmap := io.MonadMap[ET.Either[string, int], ET.Either[int, int]]
	cmap := io.Map[ET.Either[string, int], ET.Either[int, int]]

	t.Run("maps the Left value", func(t *testing.T) {
		assert.Equal(t, ET.Left[int](4), MonadMapLeft(fmap, ioLeft[int]("boom"), utils.StringLen)())
		assert.Equal(t, ET.Left[int](4), MapLeft(cmap, utils.StringLen)(ioLeft[int]("boom"))())
	})

	t.Run("keeps the Right value", func(t *testing.T) {
		assert.Equal(t, ET.Right[int](1), MonadMapLeft(fmap, ioOf(1), utils.StringLen)())
		assert.Equal(t, ET.Right[int](1), MapLeft(cmap, utils.StringLen)(ioOf(1))())
	})
}

func TestMatchE_Success(t *testing.T) {
	onLeft := F.Flow2(utils.StringLen, io.Of[int])
	onRight := F.Flow2(utils.Double, io.Of[int])
	mchain := io.MonadChain[ET.Either[string, int], int]

	t.Run("hits the Right branch", func(t *testing.T) {
		assert.Equal(t, 6, MatchE(mchain, onLeft, onRight)(ioOf(3))())
		assert.Equal(t, 6, FoldE(mchain, ioOf(3), onLeft, onRight)())
	})

	t.Run("hits the Left branch", func(t *testing.T) {
		assert.Equal(t, 4, MatchE(mchain, onLeft, onRight)(ioLeft[int]("boom"))())
		assert.Equal(t, 4, FoldE(mchain, ioLeft[int]("boom"), onLeft, onRight)())
	})
}

func TestGetOrElse_Success(t *testing.T) {
	mchain := io.MonadChain[ET.Either[string, int], int]

	t.Run("GetOrElse", func(t *testing.T) {
		onLeft := F.Flow2(utils.StringLen, io.Of[int])
		assert.Equal(t, 3, GetOrElse(mchain, io.Of[int], onLeft)(ioOf(3))())
		assert.Equal(t, 4, GetOrElse(mchain, io.Of[int], onLeft)(ioLeft[int]("boom"))())
	})

	t.Run("GetOrElseOf", func(t *testing.T) {
		assert.Equal(t, 3, GetOrElseOf(mchain, io.Of[int], utils.StringLen)(ioOf(3))())
		assert.Equal(t, 4, GetOrElseOf(mchain, io.Of[int], utils.StringLen)(ioLeft[int]("boom"))())
	})
}

func TestOrElse_Success(t *testing.T) {
	mchain := io.MonadChain[ET.Either[string, int], ET.Either[int, int]]
	mof := io.Of[ET.Either[int, int]]

	t.Run("recovers from Left", func(t *testing.T) {
		onLeft := F.Flow3(utils.StringLen, ET.Right[int, int], mof)
		assert.Equal(t, ET.Right[int](4), OrElse(mchain, mof, onLeft)(ioLeft[int]("boom"))())
	})

	t.Run("replaces the Left", func(t *testing.T) {
		onLeft := F.Flow3(utils.StringLen, ET.Left[int, int], mof)
		assert.Equal(t, ET.Left[int](4), OrElse(mchain, mof, onLeft)(ioLeft[int]("boom"))())
	})

	t.Run("keeps Right and does not call the handler", func(t *testing.T) {
		called := false
		onLeft := func(string) io.IO[ET.Either[int, int]] { called = true; return mof(ET.Right[int](0)) }
		assert.Equal(t, ET.Right[int](1), OrElse(mchain, mof, onLeft)(ioOf(1))())
		assert.False(t, called)
	})
}

func TestOrLeft_Success(t *testing.T) {
	mchain := io.MonadChain[ET.Either[string, int], ET.Either[int, int]]
	mmap := io.MonadMap[int, ET.Either[int, int]]
	mof := io.Of[ET.Either[int, int]]
	onLeft := F.Flow2(utils.StringLen, io.Of[int])

	assert.Equal(t, ET.Left[int](4), OrLeft(mchain, mmap, mof, onLeft)(ioLeft[int]("boom"))())
	assert.Equal(t, ET.Right[int](1), OrLeft(mchain, mmap, mof, onLeft)(ioOf(1))())
}

func TestChainLeft_Success(t *testing.T) {
	fchain := io.MonadChain[ET.Either[string, int], ET.Either[int, int]]
	cchain := io.Chain[ET.Either[string, int], ET.Either[int, int]]
	fof := io.Of[ET.Either[int, int]]
	f := F.Flow3(utils.StringLen, ET.Left[int, int], fof)

	t.Run("transforms Left", func(t *testing.T) {
		assert.Equal(t, ET.Left[int](4), MonadChainLeft(fchain, fof, ioLeft[int]("boom"), f)())
		assert.Equal(t, ET.Left[int](4), ChainLeft(cchain, fof, f)(ioLeft[int]("boom"))())
	})

	t.Run("recovers Left", func(t *testing.T) {
		g := F.Flow3(utils.StringLen, ET.Right[int, int], fof)
		assert.Equal(t, ET.Right[int](4), MonadChainLeft(fchain, fof, ioLeft[int]("boom"), g)())
		assert.Equal(t, ET.Right[int](4), ChainLeft(cchain, fof, g)(ioLeft[int]("boom"))())
	})

	t.Run("passes Right through without calling f", func(t *testing.T) {
		called := false
		g := func(e string) io.IO[ET.Either[int, int]] { called = true; return f(e) }
		assert.Equal(t, ET.Right[int](1), MonadChainLeft(fchain, fof, ioOf(1), g)())
		assert.Equal(t, ET.Right[int](1), ChainLeft(cchain, fof, g)(ioOf(1))())
		assert.False(t, called)
	})
}

func TestChainFirstLeft_Success(t *testing.T) {
	fchain := io.MonadChain[ET.Either[string, int], ET.Either[string, int]]
	cchain := io.Chain[ET.Either[string, int], ET.Either[string, int]]
	fmap := io.MonadMap[ET.Either[int, bool], ET.Either[string, int]]
	cmap := io.Map[ET.Either[int, bool], ET.Either[string, int]]
	fof := io.Of[ET.Either[string, int]]

	for _, result := range []ET.Either[int, bool]{ET.Left[bool](1), ET.Right[int](true)} {
		t.Run("keeps the original Left and runs the side effect once", func(t *testing.T) {
			count := 0
			seen := ""
			f := func(e string) io.IO[ET.Either[int, bool]] { seen = e; return counted(&count, result) }

			res := MonadChainFirstLeft(fchain, fmap, fof, ioLeft[int]("boom"), f)
			assert.Equal(t, 0, count)
			assert.Equal(t, ET.Left[int]("boom"), res())
			assert.Equal(t, 1, count)
			assert.Equal(t, "boom", seen)

			res = ChainFirstLeft(cchain, cmap, fof, f)(ioLeft[int]("bang"))
			assert.Equal(t, ET.Left[int]("bang"), res())
			assert.Equal(t, 2, count)
			assert.Equal(t, "bang", seen)
		})
	}

	t.Run("does not call f for Right", func(t *testing.T) {
		called := false
		f := func(string) io.IO[ET.Either[int, bool]] { called = true; return io.Of(ET.Right[int](true)) }
		assert.Equal(t, ET.Right[string](1), MonadChainFirstLeft(fchain, fmap, fof, ioOf(1), f)())
		assert.Equal(t, ET.Right[string](1), ChainFirstLeft(cchain, cmap, fof, f)(ioOf(1))())
		assert.False(t, called)
	})
}

func TestAlt_Success(t *testing.T) {
	fof := io.Of[ET.Either[string, int]]
	fchain := io.MonadChain[ET.Either[string, int], ET.Either[string, int]]
	cchain := io.Chain[ET.Either[string, int], ET.Either[string, int]]

	t.Run("second is not evaluated when first is Right", func(t *testing.T) {
		called := false
		second := func() ioE[int] { called = true; return ioOf(2) }
		assert.Equal(t, ET.Right[string](1), MonadAlt(fof, fchain, ioOf(1), second)())
		assert.Equal(t, ET.Right[string](1), Alt(fof, cchain, second)(ioOf(1))())
		assert.False(t, called)
	})

	t.Run("second is used when first is Left", func(t *testing.T) {
		count := 0
		second := func() ioE[int] { count++; return ioOf(2) }
		res := MonadAlt(fof, fchain, ioLeft[int]("e"), second)
		assert.Equal(t, 0, count)
		assert.Equal(t, ET.Right[string](2), res())
		assert.Equal(t, 1, count)
		assert.Equal(t, ET.Right[string](2), Alt(fof, cchain, second)(ioLeft[int]("e"))())
		assert.Equal(t, 2, count)
	})

	t.Run("both Left yields the second Left", func(t *testing.T) {
		second := func() ioE[int] { return ioLeft[int]("second") }
		assert.Equal(t, ET.Left[int]("second"), MonadAlt(fof, fchain, ioLeft[int]("first"), second)())
		assert.Equal(t, ET.Left[int]("second"), Alt(fof, cchain, second)(ioLeft[int]("first"))())
	})
}

func TestConstructors_EdgeCases(t *testing.T) {
	assert.Equal(t, ET.Right[string](0), ioOf(0)())
	assert.Equal(t, ET.Left[int](""), ioLeft[int]("")())
	assert.Equal(t, ET.Right[string](3), RightF(io.MonadMap[int, ET.Either[string, int]], io.Of(3))())
}
