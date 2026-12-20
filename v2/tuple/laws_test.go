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

package tuple

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	MT "github.com/IBM/fp-go/v2/monoid/testing"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/ord"
	OT "github.com/IBM/fp-go/v2/ord/testing"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

var lawTuples2 = []Tuple2[string, int]{
	MakeTuple2("", 0),
	MakeTuple2("a", 1),
	MakeTuple2("a", 2),
	MakeTuple2("b", -1),
	MakeTuple2("b", 1),
}

func TestOrdLaws_Success(t *testing.T) {
	t.Run("Ord1", func(t *testing.T) {
		laws := OT.AssertLaws(t, Ord1(O.FromStrictCompare[int]()))
		data := []Tuple1[int]{MakeTuple1(-1), MakeTuple1(0), MakeTuple1(3)}
		for _, x := range data {
			for _, y := range data {
				for _, z := range data {
					assert.True(t, laws(x, y, z))
				}
			}
		}
	})

	t.Run("Ord2", func(t *testing.T) {
		laws := OT.AssertLaws(t, Ord2(O.FromStrictCompare[string](), O.FromStrictCompare[int]()))
		for _, x := range lawTuples2 {
			for _, y := range lawTuples2 {
				for _, z := range lawTuples2 {
					assert.True(t, laws(x, y, z))
				}
			}
		}
	})

	t.Run("Ord3", func(t *testing.T) {
		laws := OT.AssertLaws(t, Ord3(O.FromStrictCompare[int](), O.FromStrictCompare[string](), O.FromStrictCompare[int]()))
		data := []Tuple3[int, string, int]{
			MakeTuple3(1, "a", 1),
			MakeTuple3(1, "a", 2),
			MakeTuple3(1, "b", 0),
			MakeTuple3(2, "", 0),
		}
		for _, x := range data {
			for _, y := range data {
				for _, z := range data {
					assert.True(t, laws(x, y, z))
				}
			}
		}
	})
}

func TestOrd_EdgeCases(t *testing.T) {
	t.Run("Ord2 compares lexicographically", func(t *testing.T) {
		o := Ord2(O.FromStrictCompare[string](), O.FromStrictCompare[int]())
		assert.Equal(t, -1, o.Compare(MakeTuple2("a", 9), MakeTuple2("b", 0)))
		assert.Equal(t, 1, o.Compare(MakeTuple2("a", 9), MakeTuple2("a", 0)))
	})
}

func TestMonoidLaws_Success(t *testing.T) {
	t.Run("Monoid1", func(t *testing.T) {
		data := []Tuple1[string]{MakeTuple1(""), MakeTuple1("a"), MakeTuple1("b")}
		assert.True(t, MT.AssertLaws(t, Monoid1(S.Monoid))(data))
	})

	t.Run("Monoid2", func(t *testing.T) {
		assert.True(t, MT.AssertLaws(t, Monoid2(S.Monoid, N.MonoidProduct[int]()))(lawTuples2))
	})

	t.Run("Monoid3", func(t *testing.T) {
		data := []Tuple3[string, int, string]{
			MakeTuple3("", 0, ""),
			MakeTuple3("a", 1, "x"),
			MakeTuple3("b", 2, "y"),
		}
		assert.True(t, MT.AssertLaws(t, Monoid3(S.Monoid, N.MonoidSum[int](), S.Monoid))(data))
	})
}

func TestBiMap_Laws(t *testing.T) {
	t.Run("BiMap identity", func(t *testing.T) {
		for _, tp := range lawTuples2 {
			assert.Equal(t, tp, BiMap(F.Identity[int], F.Identity[string])(tp))
		}
	})

	t.Run("BiMap composition", func(t *testing.T) {
		double := N.Mul(2)
		for _, tp := range lawTuples2 {
			assert.Equal(t,
				BiMap(F.Flow2(double, strconv.Itoa), F.Flow2(S.Size, double))(tp),
				F.Pipe2(tp, BiMap(double, S.Size), BiMap(strconv.Itoa, double)),
			)
		}
	})

	t.Run("BiMap equals Map2 with swapped arguments", func(t *testing.T) {
		for _, tp := range lawTuples2 {
			assert.Equal(t, Map2(S.Size, strconv.Itoa)(tp), BiMap(strconv.Itoa, S.Size)(tp))
		}
	})

	t.Run("BiMap evaluates the first element first", func(t *testing.T) {
		var calls []string
		f := func(s string) string { calls = append(calls, "fst"); return s }
		g := func(n int) int { calls = append(calls, "snd"); return n }
		BiMap(g, f)(MakeTuple2("a", 1))
		assert.Equal(t, []string{"fst", "snd"}, calls)
	})
}

func TestSwap_Laws(t *testing.T) {
	t.Run("Swap is an involution", func(t *testing.T) {
		for _, tp := range lawTuples2 {
			assert.Equal(t, tp, Swap(Swap(tp)))
		}
	})

	t.Run("Swap commutes with BiMap", func(t *testing.T) {
		for _, tp := range lawTuples2 {
			assert.Equal(t,
				Swap(BiMap(strconv.Itoa, S.Size)(tp)),
				BiMap(S.Size, strconv.Itoa)(Swap(tp)),
			)
		}
	})
}

func TestTupled_Laws(t *testing.T) {
	t.Run("Untupled2 is the inverse of Tupled2", func(t *testing.T) {
		f := func(s string, n int) string { return s + strconv.Itoa(n) }
		assert.Equal(t, f("a", 1), Untupled2(Tupled2(f))("a", 1))
		for _, tp := range lawTuples2 {
			assert.Equal(t, tp, Tupled2(MakeTuple2[string, int])(tp))
		}
	})
}
