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

package pair

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	FT "github.com/IBM/fp-go/v2/internal/functor/testing"
	MT "github.com/IBM/fp-go/v2/monoid/testing"
	N "github.com/IBM/fp-go/v2/number"
	SG "github.com/IBM/fp-go/v2/semigroup"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

var lawPairs = []Pair[int, string]{
	MakePair(0, ""),
	MakePair(1, "a"),
	MakePair(-7, "hello"),
	MakePair(42, "world"),
}

func double(n int) int { return n * 2 }

func TestFunctorLaws_Success(t *testing.T) {
	t.Run("MapTail satisfies identity and composition", func(t *testing.T) {
		laws := FT.AssertLaws(t,
			FromStrictEquals[int, string](),
			FromStrictEquals[int, string](),
			MonadMapTail[int, string, string],
			MonadMapTail[int, string, int],
			MonadMapTail[int, string, string],
			MonadMapTail[int, int, string],
			S.Size,
			strconv.Itoa,
		)
		for _, p := range lawPairs {
			assert.True(t, laws(p))
		}
	})

	t.Run("Map satisfies identity and composition", func(t *testing.T) {
		laws := FT.AssertLaws(t,
			FromStrictEquals[int, string](),
			FromStrictEquals[int, string](),
			MonadMap[int, string, string],
			MonadMap[int, string, int],
			MonadMap[int, string, string],
			MonadMap[int, int, string],
			S.Size,
			strconv.Itoa,
		)
		for _, p := range lawPairs {
			assert.True(t, laws(p))
		}
	})

	t.Run("MapHead satisfies identity and composition", func(t *testing.T) {
		laws := FT.AssertLaws(t,
			FromStrictEquals[int, string](),
			FromStrictEquals[string, string](),
			MonadMapHead[string, int, int],
			MonadMapHead[string, int, int],
			MonadMapHead[string, int, string],
			MonadMapHead[string, int, string],
			double,
			strconv.Itoa,
		)
		for _, p := range lawPairs {
			assert.True(t, laws(p))
		}
	})

	t.Run("curried variants agree with Monad variants", func(t *testing.T) {
		for _, p := range lawPairs {
			assert.Equal(t, MonadMapTail(p, S.Size), MapTail[int](S.Size)(p))
			assert.Equal(t, MonadMap(p, S.Size), Map[int](S.Size)(p))
			assert.Equal(t, MonadMapHead(p, double), MapHead[string](double)(p))
			assert.Equal(t, MonadBiMap(p, double, S.Size), BiMap(double, S.Size)(p))
		}
	})
}

func TestBifunctorLaws_Success(t *testing.T) {
	t.Run("BiMap identity", func(t *testing.T) {
		for _, p := range lawPairs {
			assert.Equal(t, p, BiMap(F.Identity[int], F.Identity[string])(p))
		}
	})

	t.Run("BiMap composition", func(t *testing.T) {
		for _, p := range lawPairs {
			left := BiMap(F.Flow2(double, strconv.Itoa), F.Flow2(S.Size, double))(p)
			right := F.Pipe2(p, BiMap(double, S.Size), BiMap(strconv.Itoa, double))
			assert.Equal(t, left, right)
		}
	})

	t.Run("BiMap equals MapHead composed with MapTail", func(t *testing.T) {
		for _, p := range lawPairs {
			bi := BiMap(strconv.Itoa, S.Size)(p)
			assert.Equal(t, bi, F.Pipe2(p, MapHead[string](strconv.Itoa), MapTail[string](S.Size)))
			assert.Equal(t, bi, F.Pipe2(p, MapTail[int](S.Size), MapHead[int](strconv.Itoa)))
		}
	})

	t.Run("MapHead and MapTail are BiMap with identity", func(t *testing.T) {
		for _, p := range lawPairs {
			assert.Equal(t, MapHead[string](double)(p), BiMap(double, F.Identity[string])(p))
			assert.Equal(t, MapTail[int](S.Size)(p), BiMap(F.Identity[int], S.Size)(p))
		}
	})
}

func TestBiMap_EdgeCases(t *testing.T) {
	t.Run("head function is evaluated before tail function", func(t *testing.T) {
		var calls []string
		f := func(n int) int { calls = append(calls, "head"); return n }
		g := func(s string) string { calls = append(calls, "tail"); return s }
		MonadBiMap(MakePair(1, "a"), f, g)
		assert.Equal(t, []string{"head", "tail"}, calls)
	})
}

func TestSwap_Success(t *testing.T) {
	t.Run("Swap is an involution", func(t *testing.T) {
		for _, p := range lawPairs {
			assert.Equal(t, p, Swap(Swap(p)))
		}
	})

	t.Run("Swap exchanges MapHead and MapTail", func(t *testing.T) {
		for _, p := range lawPairs {
			assert.Equal(t, Swap(MapHead[string](double)(p)), MapTail[string](double)(Swap(p)))
			assert.Equal(t, Swap(MapTail[int](S.Size)(p)), MapHead[int](S.Size)(Swap(p)))
		}
	})

	t.Run("Swap exchanges ChainHead and ChainTail", func(t *testing.T) {
		sg := S.Semigroup
		f := func(n int) Pair[int, string] { return MakePair(n+1, strconv.Itoa(n)) }
		for _, p := range lawPairs {
			assert.Equal(t,
				Swap(MonadChainHead(sg, p, f)),
				MonadChainTail(sg, Swap(p), F.Flow2(f, Swap[int, string])),
			)
		}
	})

	t.Run("Swap exchanges ApHead and ApTail", func(t *testing.T) {
		sg := S.Semigroup
		fab := MakePair(double, "!")
		for _, p := range lawPairs {
			assert.Equal(t,
				Swap(MonadApHead(sg, fab, p)),
				MonadApTail(sg, Swap(fab), Swap(p)),
			)
		}
	})
}

func TestChainAp_Success(t *testing.T) {
	sg := S.Semigroup

	t.Run("ChainHead combines tails in order", func(t *testing.T) {
		f := func(n int) Pair[string, string] { return MakePair(strconv.Itoa(n), "!") }
		assert.Equal(t, MakePair("5", "hello!"), MonadChainHead(sg, MakePair(5, "hello"), f))
		assert.Equal(t, MonadChainHead(sg, MakePair(5, "hello"), f), ChainHead(sg, f)(MakePair(5, "hello")))
	})

	t.Run("ApHead is consistent with ChainHead", func(t *testing.T) {
		fab := MakePair(strconv.Itoa, "!")
		for _, p := range lawPairs {
			assert.Equal(t,
				MonadChainHead(sg, p, func(a int) Pair[string, string] {
					return MonadMapHead(fab, func(f func(int) string) string { return f(a) })
				}),
				MonadApHead(sg, fab, p),
			)
			assert.Equal(t, MonadApHead(sg, fab, p), ApHead[string, int, string](sg, p)(fab))
		}
	})

	t.Run("ApTail is consistent with ChainTail", func(t *testing.T) {
		isg := N.SemigroupSum[int]()
		fab := MakePair(10, S.Size)
		for _, p := range lawPairs {
			assert.Equal(t,
				MonadChainTail(isg, p, func(s string) Pair[int, int] { return MonadMapTail(fab, func(f func(string) int) int { return f(s) }) }),
				MonadApTail(isg, fab, p),
			)
			assert.Equal(t, MonadApTail(isg, fab, p), ApTail[int, string, int](isg, p)(fab))
			assert.Equal(t, MonadAp(isg, fab, p), Ap[int, string, int](isg, p)(fab))
		}
	})
}

func TestChainAp_EdgeCases(t *testing.T) {
	t.Run("MonadChainHead calls f before concat", func(t *testing.T) {
		var calls []string
		sg := SG.MakeSemigroup(func(l, r string) string { calls = append(calls, "concat"); return l + r })
		f := func(n int) Pair[int, string] { calls = append(calls, "f"); return MakePair(n, "x") }
		MonadChainHead[string](sg, MakePair(1, "a"), f)
		assert.Equal(t, []string{"f", "concat"}, calls)
	})

	t.Run("MonadApHead applies function before concat", func(t *testing.T) {
		var calls []string
		sg := SG.MakeSemigroup(func(l, r string) string { calls = append(calls, "concat"); return l + r })
		f := func(n int) int { calls = append(calls, "f"); return n }
		MonadApHead[string](sg, MakePair(f, "x"), MakePair(1, "a"))
		assert.Equal(t, []string{"f", "concat"}, calls)
	})

	t.Run("MonadApTail concats before applying function", func(t *testing.T) {
		var calls []string
		sg := SG.MakeSemigroup(func(l, r string) string { calls = append(calls, "concat"); return l + r })
		f := func(n int) int { calls = append(calls, "f"); return n }
		MonadApTail[string](sg, MakePair("x", f), MakePair("a", 1))
		assert.Equal(t, []string{"concat", "f"}, calls)
	})
}

func TestMonoidLaws_Success(t *testing.T) {
	data := []Pair[string, string]{
		MakePair("", ""),
		MakePair("a", "1"),
		MakePair("b", "2"),
		MakePair("c", "3"),
	}

	t.Run("Monoid", func(t *testing.T) {
		assert.True(t, MT.AssertLaws(t, Monoid(S.Monoid, S.Monoid))(data))
	})

	t.Run("ApplicativeMonoid", func(t *testing.T) {
		assert.True(t, MT.AssertLaws(t, ApplicativeMonoid(S.Monoid, S.Monoid))(data))
	})

	t.Run("ApplicativeMonoidTail", func(t *testing.T) {
		assert.True(t, MT.AssertLaws(t, ApplicativeMonoidTail(S.Monoid, S.Monoid))(data))
	})

	t.Run("ApplicativeMonoidHead", func(t *testing.T) {
		assert.True(t, MT.AssertLaws(t, ApplicativeMonoidHead(S.Monoid, S.Monoid))(data))
	})

	t.Run("ApplicativeMonoidHead is the swapped ApplicativeMonoidTail", func(t *testing.T) {
		head := ApplicativeMonoidHead(S.Monoid, S.Monoid)
		tail := ApplicativeMonoidTail(S.Monoid, S.Monoid)
		for _, x := range data {
			for _, y := range data {
				assert.Equal(t, head.Concat(x, y), Swap(tail.Concat(Swap(x), Swap(y))))
			}
		}
	})
}
