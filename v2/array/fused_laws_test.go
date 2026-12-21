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

package array_test

// The array operations are written as fused single-pass loops for speed.
// These tests pin every fused implementation to its generic derivation
// (Map + Flatten for Chain, two Filters for Partition, Reduce with the monoid
// for Fold and FoldMap, sort.Slice for Sort, ...) built from internal/array,
// so that the two cannot drift apart: same content, same nil vs empty
// results and the same order of callback invocations.

import (
	"slices"
	"sort"
	"strconv"
	"testing"

	A "github.com/IBM/fp-go/v2/array"
	F "github.com/IBM/fp-go/v2/function"
	INTAR "github.com/IBM/fp-go/v2/internal/array"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/ord"
	P "github.com/IBM/fp-go/v2/pair"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

// pinInputs covers nil, empty, short inputs and inputs longer than the
// internal chunk sizes of the fused loops.
var pinInputs = [][]int{nil, {}, {1}, {1, 2}, {3, 1, 2, 5, 4}, A.MakeBy(31, F.Identity[int]), A.MakeBy(32, F.Identity[int]), A.MakeBy(33, F.Identity[int]), A.MakeBy(257, func(i int) int { return (i * 37) % 101 })}

// recorder records the arguments a callback was called with.
type recorder struct{ calls []int }

func (r *recorder) record(a int) { r.calls = append(r.calls, a) }

func genericChain(as []int, f func(int) []int) []int {
	// Map followed by Flatten, normalised to nil for an empty result
	return INTAR.EmptyToNil(slices.Concat(INTAR.MonadMap[[]int, [][]int](as, f)...))
}

func TestFusedLaws_Chain(t *testing.T) {
	kleislis := map[string]func(int) []int{
		"pair":     func(a int) []int { return []int{a, a} },
		"empty":    func(int) []int { return nil },
		"nonnil":   func(int) []int { return []int{} },
		"varying":  func(a int) []int { return A.Replicate(a%4, a) },
		"bigfirst": func(a int) []int { return A.Replicate(max(40-a, 0), a) },
	}
	for name, k := range kleislis {
		for _, in := range pinInputs {
			t.Run(name+"/"+strconv.Itoa(len(in)), func(t *testing.T) {
				rf, rg := &recorder{}, &recorder{}
				got := A.Chain(func(a int) []int { rf.record(a); return k(a) })(in)
				want := genericChain(in, func(a int) []int { rg.record(a); return k(a) })
				assert.Equal(t, want, got)
				assert.Equal(t, want == nil, got == nil)
				assert.Equal(t, rg.calls, rf.calls, "f is called exactly once per element, in order")
				assert.Equal(t, got, A.MonadChain(in, k))
			})
		}
	}
	t.Run("result does not alias the inner slices", func(t *testing.T) {
		inner := []int{1, 2}
		got := A.Chain(func(int) []int { return inner })([]int{0})
		got[0] = 9
		assert.Equal(t, []int{1, 2}, inner)
	})
}

func TestFusedLaws_Partition(t *testing.T) {
	even := func(a int) bool { return a%2 == 0 }
	for _, in := range pinInputs {
		t.Run(strconv.Itoa(len(in)), func(t *testing.T) {
			got := A.Partition(even)(in)
			left := A.Filter(func(a int) bool { return !even(a) })(in)
			right := A.Filter(even)(in)
			assert.Equal(t, left, P.Head(got))
			assert.Equal(t, right, P.Tail(got))
			assert.Equal(t, left == nil, P.Head(got) == nil)
			assert.Equal(t, right == nil, P.Tail(got) == nil)

			gotI := A.PartitionWithIndex(func(i, a int) bool { return even(i + a) })(in)
			leftI := A.FilterWithIndex(func(i, a int) bool { return !even(i + a) })(in)
			rightI := A.FilterWithIndex(func(i, a int) bool { return even(i + a) })(in)
			assert.Equal(t, leftI, P.Head(gotI))
			assert.Equal(t, rightI, P.Tail(gotI))
		})
	}
	t.Run("the predicate is called once per element, in order", func(t *testing.T) {
		r := &recorder{}
		A.Partition(func(a int) bool { r.record(a); return even(a) })([]int{5, 4, 3, 2, 1})
		assert.Equal(t, []int{5, 4, 3, 2, 1}, r.calls)
	})
	t.Run("appending to one side does not modify the other", func(t *testing.T) {
		res := A.Partition(even)([]int{1, 2, 3, 4})
		l, r := P.Head(res), P.Tail(res)
		_ = append(r, 100)
		_ = append(l, 200)
		assert.Equal(t, []int{1, 3}, l)
		assert.Equal(t, []int{2, 4}, r)
	})
}

func TestFusedLaws_Filter(t *testing.T) {
	even := func(a int) bool { return a%2 == 0 }
	for _, in := range pinInputs {
		got := A.Filter(even)(in)
		want := A.FilterWithIndex(func(_ int, a int) bool { return even(a) })(in)
		assert.Equal(t, want, got)
		assert.Equal(t, want == nil, got == nil)

		half := func(a int) O.Option[int] { return O.FromPredicate(even)(a / 2 * 2) }
		gotM := A.FilterMap(half)(in)
		wantM := O.CompactArray(INTAR.MonadMap[[]int, []O.Option[int]](in, half))
		assert.Equal(t, wantM, gotM)
		assert.Equal(t, wantM, A.FilterMapWithIndex(func(_ int, a int) O.Option[int] { return half(a) })(in))
	}
}

func TestFusedLaws_Fold(t *testing.T) {
	m := S.Monoid
	toS := strconv.Itoa
	for _, in := range pinInputs {
		strs := INTAR.MonadMap[[]int, []string](in, toS)
		assert.Equal(t, INTAR.Reduce(strs, m.Concat, m.Empty()), A.Fold(m)(strs))
		assert.Equal(t, INTAR.Reduce(in, func(b string, a int) string { return m.Concat(b, toS(a)) }, m.Empty()), A.FoldMap[int](m)(toS)(in))
		assert.Equal(t, INTAR.ReduceWithIndex(in, func(i int, b string, a int) string { return m.Concat(b, toS(i+a)) }, m.Empty()),
			A.FoldMapWithIndex[int](m)(func(i, a int) string { return toS(i + a) })(in))
		assert.Equal(t, INTAR.Reduce(in, N.MonoidSum[int]().Concat, 0), A.Fold(N.MonoidSum[int]())(in))
	}
}

// sortSlice is the reference implementation of SortByKey based on sort.SliceStable.
func sortSlice[K, T any](o ord.Ord[K], f func(T) K, as []T) []T {
	if len(as) < 2 {
		return as
	}
	cpy := slices.Clone(as)
	sort.SliceStable(cpy, func(i, j int) bool { return o.Compare(f(cpy[i]), f(cpy[j])) < 0 })
	return cpy
}

type pinItem struct {
	Key int
	Pos int
}

func TestFusedLaws_Sort(t *testing.T) {
	ordInt := ord.FromStrictCompare[int]()
	for _, in := range pinInputs {
		assert.Equal(t, sortSlice(ordInt, F.Identity[int], in), A.Sort(ordInt)(in))
	}
	t.Run("equal elements keep their input order (stable)", func(t *testing.T) {
		// many duplicate keys, the position reveals the order of equal elements
		for _, n := range []int{2, 12, 13, 50, 1000} {
			items := A.MakeBy(n, func(i int) pinItem { return pinItem{Key: (i * 7919) % 5, Pos: i} })
			key := func(p pinItem) int { return p.Key }
			assert.Equal(t, sortSlice(ordInt, key, items), A.SortByKey(ordInt, key)(items))
			byKey := ord.ContraMap[int](key)(ordInt)
			assert.Equal(t, sortSlice(byKey, F.Identity[pinItem], items), A.Sort(byKey)(items))
		}
	})
	t.Run("the input is not modified", func(t *testing.T) {
		in := []int{3, 1, 2}
		A.Sort(ordInt)(in)
		assert.Equal(t, []int{3, 1, 2}, in)
	})
}

// genericUniq is the former implementation of Uniq: a filter with a lookup.
func genericUniq[K comparable](f func(int) K, as []int) []int {
	seen := make(map[K]bool)
	return A.Filter(func(a int) bool {
		k := f(a)
		if seen[k] {
			return false
		}
		seen[k] = true
		return true
	})(as)
}

func TestFusedLaws_Uniq(t *testing.T) {
	mod := func(a int) int { return a % 7 }
	for _, in := range pinInputs {
		got := A.Uniq(mod)(in)
		want := genericUniq(mod, in)
		assert.Equal(t, want, got)
		assert.Equal(t, want == nil, got == nil)
		assert.Equal(t, genericUniq(F.Identity[int], in), A.StrictUniq(in))
	}
	t.Run("each call starts with a fresh lookup", func(t *testing.T) {
		u := A.Uniq(mod)
		assert.Equal(t, []int{1, 2}, u([]int{1, 2, 8}))
		assert.Equal(t, []int{1, 2}, u([]int{1, 2, 8}))
	})
}
