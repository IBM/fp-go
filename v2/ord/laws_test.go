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

package ord_test

import (
	"math"
	"testing"
	"time"

	F "github.com/IBM/fp-go/v2/function"
	O "github.com/IBM/fp-go/v2/ord"
	OT "github.com/IBM/fp-go/v2/ord/testing"
	"github.com/stretchr/testify/assert"
)

type pair struct {
	a int
	b string
}

var (
	ints   = []int{-3, -1, 0, 1, 2, 2, 7}
	strs   = []string{"", "a", "ab", "abc", "b", "B"}
	floats = []float64{math.Inf(-1), -1.5, 0, 0.5, 2, math.Inf(1)}
	times  = []time.Time{
		time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2023, 1, 1, 1, 0, 0, 0, time.FixedZone("CET", 3600)),
		time.Date(2023, 1, 1, 0, 0, 0, 1, time.UTC),
		time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
		time.Time{},
	}
	pairs = []pair{{0, "a"}, {0, "b"}, {1, "a"}, {1, "a"}, {-1, "z"}, {2, ""}}

	intOrd = O.FromStrictCompare[int]()
	strOrd = O.FromStrictCompare[string]()
	byA    = O.ContraMap[int](func(p pair) int { return p.a })(intOrd)
	byB    = O.ContraMap[string](func(p pair) string { return p.b })(strOrd)
	byLen  = O.ContraMap[int](func(s string) int { return len(s) })(intOrd)
)

// forAll3 runs law on every triple of the given values.
func forAll3[A any](data []A, law func(x, y, z A) bool) {
	for _, x := range data {
		for _, y := range data {
			for _, z := range data {
				law(x, y, z)
			}
		}
	}
}

// assertSameOrd asserts that two Ord instances agree on Compare and Equals for every pair of values.
func assertSameOrd[A any](t *testing.T, expected, actual O.Ord[A], data []A) {
	t.Helper()
	for _, x := range data {
		for _, y := range data {
			assert.Equal(t, expected.Compare(x, y), actual.Compare(x, y), "Compare(%v, %v)", x, y)
			assert.Equal(t, expected.Equals(x, y), actual.Equals(x, y), "Equals(%v, %v)", x, y)
		}
	}
}

func TestOrdLaws_Success(t *testing.T) {
	t.Run("FromStrictCompare int", func(t *testing.T) {
		forAll3(ints, OT.AssertLaws(t, intOrd))
	})
	t.Run("FromStrictCompare string", func(t *testing.T) {
		forAll3(strs, OT.AssertLaws(t, strOrd))
	})
	t.Run("FromStrictCompare float", func(t *testing.T) {
		forAll3(floats, OT.AssertLaws(t, O.FromStrictCompare[float64]()))
	})
	t.Run("FromCompare", func(t *testing.T) {
		forAll3(ints, OT.AssertLaws(t, O.FromCompare(intOrd.Compare)))
	})
	t.Run("OrdTime", func(t *testing.T) {
		forAll3(times, OT.AssertLaws(t, O.OrdTime()))
	})
	t.Run("Reverse", func(t *testing.T) {
		forAll3(ints, OT.AssertLaws(t, O.Reverse(intOrd)))
	})
	t.Run("ContraMap", func(t *testing.T) {
		forAll3(strs, OT.AssertLaws(t, byLen))
		forAll3(pairs, OT.AssertLaws(t, byA))
	})
	t.Run("Semigroup concat", func(t *testing.T) {
		forAll3(pairs, OT.AssertLaws(t, O.Semigroup[pair]().Concat(byA, byB)))
	})
	t.Run("Monoid empty", func(t *testing.T) {
		forAll3(ints, OT.AssertLaws(t, O.Monoid[int]().Empty()))
	})
}

func TestOrdLaws_Failure(t *testing.T) {
	t.Run("inconsistent Equals is detected", func(t *testing.T) {
		mt := new(testing.T)
		bad := O.MakeOrd(intOrd.Compare, func(x, y int) bool { return true })
		assert.False(t, OT.AssertLaws(mt, bad)(1, 2, 3))
		assert.True(t, mt.Failed())
	})
	t.Run("non-total compare is detected", func(t *testing.T) {
		mt := new(testing.T)
		bad := O.FromCompare(func(x, y int) int {
			if x == y {
				return 0
			}
			return 1
		})
		assert.False(t, OT.AssertLaws(mt, bad)(1, 2, 3))
		assert.True(t, mt.Failed())
	})
}

func TestReverse_Laws(t *testing.T) {
	t.Run("involution", func(t *testing.T) {
		assertSameOrd(t, intOrd, O.Reverse(O.Reverse(intOrd)), ints)
		assertSameOrd(t, byLen, O.Reverse(O.Reverse(byLen)), strs)
	})
	t.Run("swaps arguments and keeps Equals", func(t *testing.T) {
		rev := O.Reverse(intOrd)
		for _, x := range ints {
			for _, y := range ints {
				assert.Equal(t, intOrd.Compare(y, x), rev.Compare(x, y))
				assert.Equal(t, intOrd.Equals(x, y), rev.Equals(x, y))
			}
		}
	})
	t.Run("swaps Min and Max", func(t *testing.T) {
		for _, x := range ints {
			for _, y := range ints {
				assert.Equal(t, O.Max(intOrd)(x, y), O.Min(O.Reverse(intOrd))(x, y))
				assert.Equal(t, O.Min(intOrd)(x, y), O.Max(O.Reverse(intOrd))(x, y))
			}
		}
	})
}

func TestContraMap_Laws(t *testing.T) {
	t.Run("identity", func(t *testing.T) {
		assertSameOrd(t, intOrd, O.ContraMap[int](F.Identity[int])(intOrd), ints)
	})
	t.Run("composition", func(t *testing.T) {
		f := func(p pair) string { return p.b }
		g := func(s string) int { return len(s) }
		assertSameOrd(t,
			O.ContraMap[int](F.Flow2(f, g))(intOrd),
			O.ContraMap[string](f)(O.ContraMap[int](g)(intOrd)),
			pairs,
		)
	})
	t.Run("Equals is derived through f", func(t *testing.T) {
		eqAlways := O.MakeOrd(intOrd.Compare, func(x, y int) bool { return x%2 == y%2 })
		m := O.ContraMap[int](func(s string) int { return len(s) })(eqAlways)
		for _, x := range strs {
			for _, y := range strs {
				assert.Equal(t, len(x)%2 == len(y)%2, m.Equals(x, y))
			}
		}
	})
}

func TestMinMax_Laws(t *testing.T) {
	minI, maxI := O.Min(intOrd), O.Max(intOrd)
	t.Run("bounds and membership", func(t *testing.T) {
		for _, x := range ints {
			for _, y := range ints {
				lo, hi := minI(x, y), maxI(x, y)
				assert.True(t, lo <= x && lo <= y && (lo == x || lo == y))
				assert.True(t, hi >= x && hi >= y && (hi == x || hi == y))
				assert.Equal(t, x+y, lo+hi)
			}
		}
	})
	t.Run("ties pick first argument", func(t *testing.T) {
		p, q := pair{1, "first"}, pair{1, "second"}
		assert.Equal(t, p, O.Min(byA)(p, q))
		assert.Equal(t, p, O.Max(byA)(p, q))
		assert.Equal(t, q, O.Min(byA)(q, p))
		assert.Equal(t, q, O.Max(byA)(q, p))
	})
	t.Run("idempotent", func(t *testing.T) {
		for _, x := range ints {
			assert.Equal(t, x, minI(x, x))
			assert.Equal(t, x, maxI(x, x))
		}
	})
}

func TestClamp_Laws(t *testing.T) {
	values := []int{-10, -1, 0, 1, 5, 9, 10, 11, 100}
	clamp := O.Clamp(intOrd)(0, 10)
	t.Run("result within bounds", func(t *testing.T) {
		for _, x := range values {
			c := clamp(x)
			assert.True(t, c >= 0 && c <= 10)
			assert.Equal(t, c, clamp(c), "idempotent")
			assert.Equal(t, O.Max(intOrd)(0, O.Min(intOrd)(10, x)), c)
		}
	})
	t.Run("identity inside bounds", func(t *testing.T) {
		for x := range 11 {
			assert.Equal(t, x, clamp(x))
		}
	})
	t.Run("bounds win ties", func(t *testing.T) {
		low, hi := pair{0, "low"}, pair{5, "hi"}
		c := O.Clamp(byA)(low, hi)
		assert.Equal(t, low, c(pair{0, "x"}))
		assert.Equal(t, hi, c(pair{5, "x"}))
		assert.Equal(t, pair{3, "x"}, c(pair{3, "x"}))
	})
	t.Run("inverted bounds prefer low", func(t *testing.T) {
		c := O.Clamp(intOrd)(10, 0)
		assert.Equal(t, 10, c(5))
		assert.Equal(t, 10, c(-5))
		assert.Equal(t, 0, c(15))
	})
}

func TestComparisons_Laws(t *testing.T) {
	lt, leq, gt, geq := O.Lt(intOrd), O.Leq(intOrd), O.Gt(intOrd), O.Geq(intOrd)
	between := O.Between(intOrd)
	for _, a := range ints {
		for _, b := range ints {
			assert.Equal(t, b < a, lt(a)(b))
			assert.Equal(t, b <= a, leq(a)(b))
			assert.Equal(t, b > a, gt(a)(b))
			assert.Equal(t, b >= a, geq(a)(b))
			assert.Equal(t, !geq(a)(b), lt(a)(b), "Lt is not Geq")
			assert.Equal(t, !leq(a)(b), gt(a)(b), "Gt is not Leq")
			assert.Equal(t, gt(a)(b), O.Lt(O.Reverse(intOrd))(a)(b), "Lt of Reverse is Gt")
			for _, x := range ints {
				assert.Equal(t, geq(a)(x) && lt(b)(x), between(a, b)(x), "Between is [lo, hi)")
			}
		}
	}
}

func TestOrdSemigroup_Laws(t *testing.T) {
	s := O.Semigroup[pair]()
	m := O.Monoid[pair]()
	rev := O.Reverse(byA)
	ords := []O.Ord[pair]{byA, byB, rev, m.Empty()}

	t.Run("associativity", func(t *testing.T) {
		for _, a := range ords {
			for _, b := range ords {
				for _, c := range ords {
					assertSameOrd(t, s.Concat(s.Concat(a, b), c), s.Concat(a, s.Concat(b, c)), pairs)
				}
			}
		}
	})
	t.Run("monoid identity", func(t *testing.T) {
		for _, a := range ords {
			assertSameOrd(t, a, m.Concat(a, m.Empty()), pairs)
			assertSameOrd(t, a, m.Concat(m.Empty(), a), pairs)
		}
	})
	t.Run("lexicographic", func(t *testing.T) {
		lex := s.Concat(byA, byB)
		for _, x := range pairs {
			for _, y := range pairs {
				expected := byA.Compare(x, y)
				if expected == 0 {
					expected = byB.Compare(x, y)
				}
				assert.Equal(t, expected, lex.Compare(x, y))
			}
		}
	})
}

func TestMinMaxSemigroup_Laws(t *testing.T) {
	for name, s := range map[string]interface{ Concat(int, int) int }{
		"Min": O.MinSemigroup(intOrd),
		"Max": O.MaxSemigroup(intOrd),
	} {
		t.Run(name, func(t *testing.T) {
			for _, x := range ints {
				assert.Equal(t, x, s.Concat(x, x), "idempotent")
				for _, y := range ints {
					assert.Equal(t, s.Concat(x, y), s.Concat(y, x), "commutative")
					for _, z := range ints {
						assert.Equal(t, s.Concat(s.Concat(x, y), z), s.Concat(x, s.Concat(y, z)), "associative")
					}
				}
			}
		})
	}
}
