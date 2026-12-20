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

package predicate

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/stretchr/testify/assert"
)

var (
	lawDomain = []int{-6, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6}

	lawPredicates = []Predicate[int]{
		func(n int) bool { return n > 0 },
		func(n int) bool { return n%2 == 0 },
		func(n int) bool { return n%3 == 0 },
		IsZero[int](),
		Always[int](),
		Never[int](),
	}
)

// assertSamePredicate checks that two predicates agree on every value of the law domain
func assertSamePredicate(t *testing.T, expected, actual Predicate[int], msg string) {
	t.Helper()
	for _, a := range lawDomain {
		assert.Equal(t, expected(a), actual(a), "%s for input %d", msg, a)
	}
}

// forAll3 runs a law for every triple of sample predicates
func forAll3(law func(p, q, r Predicate[int])) {
	for _, p := range lawPredicates {
		for _, q := range lawPredicates {
			for _, r := range lawPredicates {
				law(p, q, r)
			}
		}
	}
}

func TestBooleanAlgebraLaws_Success(t *testing.T) {
	t.Run("And is associative", func(t *testing.T) {
		forAll3(func(p, q, r Predicate[int]) {
			assertSamePredicate(t,
				F.Pipe2(p, And(q), And(r)),
				F.Pipe1(p, And(F.Pipe1(q, And(r)))),
				"And associativity")
		})
	})

	t.Run("Or is associative", func(t *testing.T) {
		forAll3(func(p, q, r Predicate[int]) {
			assertSamePredicate(t,
				F.Pipe2(p, Or(q), Or(r)),
				F.Pipe1(p, Or(F.Pipe1(q, Or(r)))),
				"Or associativity")
		})
	})

	t.Run("Always is the identity of And", func(t *testing.T) {
		for _, p := range lawPredicates {
			assertSamePredicate(t, p, F.Pipe1(p, And(Always[int]())), "And right identity")
			assertSamePredicate(t, p, F.Pipe1(Always[int](), And(p)), "And left identity")
		}
	})

	t.Run("Never is the identity of Or", func(t *testing.T) {
		for _, p := range lawPredicates {
			assertSamePredicate(t, p, F.Pipe1(p, Or(Never[int]())), "Or right identity")
			assertSamePredicate(t, p, F.Pipe1(Never[int](), Or(p)), "Or left identity")
		}
	})

	t.Run("Never annihilates And and Always annihilates Or", func(t *testing.T) {
		for _, p := range lawPredicates {
			assertSamePredicate(t, Never[int](), F.Pipe1(p, And(Never[int]())), "And annihilator")
			assertSamePredicate(t, Always[int](), F.Pipe1(p, Or(Always[int]())), "Or annihilator")
		}
	})

	t.Run("And and Or are commutative", func(t *testing.T) {
		forAll3(func(p, q, _ Predicate[int]) {
			assertSamePredicate(t, F.Pipe1(p, And(q)), F.Pipe1(q, And(p)), "And commutativity")
			assertSamePredicate(t, F.Pipe1(p, Or(q)), F.Pipe1(q, Or(p)), "Or commutativity")
		})
	})

	t.Run("And and Or distribute over each other", func(t *testing.T) {
		forAll3(func(p, q, r Predicate[int]) {
			assertSamePredicate(t,
				F.Pipe1(p, And(F.Pipe1(q, Or(r)))),
				F.Pipe1(F.Pipe1(p, And(q)), Or(F.Pipe1(p, And(r)))),
				"And distributes over Or")
			assertSamePredicate(t,
				F.Pipe1(p, Or(F.Pipe1(q, And(r)))),
				F.Pipe1(F.Pipe1(p, Or(q)), And(F.Pipe1(p, Or(r)))),
				"Or distributes over And")
		})
	})

	t.Run("De Morgan", func(t *testing.T) {
		forAll3(func(p, q, _ Predicate[int]) {
			assertSamePredicate(t,
				Not(F.Pipe1(p, And(q))),
				F.Pipe1(Not(p), Or(Not(q))),
				"not (p and q) == not p or not q")
			assertSamePredicate(t,
				Not(F.Pipe1(p, Or(q))),
				F.Pipe1(Not(p), And(Not(q))),
				"not (p or q) == not p and not q")
		})
	})

	t.Run("Not is an involution", func(t *testing.T) {
		for _, p := range lawPredicates {
			assertSamePredicate(t, p, Not(Not(p)), "Not involution")
		}
	})

	t.Run("complement laws", func(t *testing.T) {
		for _, p := range lawPredicates {
			assertSamePredicate(t, Never[int](), F.Pipe1(p, And(Not(p))), "p and not p")
			assertSamePredicate(t, Always[int](), F.Pipe1(p, Or(Not(p))), "p or not p")
		}
		assertSamePredicate(t, Never[int](), Not(Always[int]()), "not Always")
		assertSamePredicate(t, Always[int](), Not(Never[int]()), "not Never")
	})

	t.Run("IsNonZero is the complement of IsZero", func(t *testing.T) {
		assertSamePredicate(t, Not(IsZero[int]()), IsNonZero[int](), "IsNonZero")
	})
}

func TestBooleanAlgebraLaws_EdgeCases(t *testing.T) {
	t.Run("And short-circuits and evaluates first before second", func(t *testing.T) {
		var calls []string
		first := func(b bool) Predicate[int] {
			return func(int) bool { calls = append(calls, "first"); return b }
		}
		second := func(int) bool { calls = append(calls, "second"); return true }

		assert.False(t, F.Pipe1(first(false), And(second))(0))
		assert.Equal(t, []string{"first"}, calls)

		calls = nil
		assert.True(t, F.Pipe1(first(true), And(second))(0))
		assert.Equal(t, []string{"first", "second"}, calls)
	})

	t.Run("Or short-circuits and evaluates first before second", func(t *testing.T) {
		var calls []string
		first := func(b bool) Predicate[int] {
			return func(int) bool { calls = append(calls, "first"); return b }
		}
		second := func(int) bool { calls = append(calls, "second"); return false }

		assert.True(t, F.Pipe1(first(true), Or(second))(0))
		assert.Equal(t, []string{"first"}, calls)

		calls = nil
		assert.False(t, F.Pipe1(first(false), Or(second))(0))
		assert.Equal(t, []string{"first", "second"}, calls)
	})

	t.Run("combinators do not evaluate predicates at construction time", func(t *testing.T) {
		count := 0
		p := func(int) bool { count++; return true }
		_ = Not(p)
		_ = F.Pipe1(p, And(p))
		_ = F.Pipe1(p, Or(p))
		_ = F.Pipe1(p, ContraMap(F.Flow2(strconv.Itoa, func(s string) int { count++; return len(s) })))
		_ = SemigroupAll[int]().Concat(p, p)
		_ = MonoidAny[int]().Concat(p, p)
		assert.Equal(t, 0, count)
	})

	t.Run("Not evaluates the predicate exactly once", func(t *testing.T) {
		count := 0
		p := func(int) bool { count++; return true }
		assert.False(t, Not(p)(1))
		assert.Equal(t, 1, count)
	})
}

func TestMonoidLaws_Success(t *testing.T) {
	monoids := map[string]Monoid[int]{
		"MonoidAny": MonoidAny[int](),
		"MonoidAll": MonoidAll[int](),
	}

	for name, m := range monoids {
		t.Run(name+" associativity", func(t *testing.T) {
			forAll3(func(p, q, r Predicate[int]) {
				assertSamePredicate(t,
					m.Concat(m.Concat(p, q), r),
					m.Concat(p, m.Concat(q, r)),
					name+" associativity")
			})
		})

		t.Run(name+" identity", func(t *testing.T) {
			for _, p := range lawPredicates {
				assertSamePredicate(t, p, m.Concat(p, m.Empty()), name+" right identity")
				assertSamePredicate(t, p, m.Concat(m.Empty(), p), name+" left identity")
			}
		})
	}

	t.Run("monoids agree with semigroups and operators", func(t *testing.T) {
		forAll3(func(p, q, _ Predicate[int]) {
			assertSamePredicate(t, F.Pipe1(p, Or(q)), MonoidAny[int]().Concat(p, q), "MonoidAny == Or")
			assertSamePredicate(t, F.Pipe1(p, And(q)), MonoidAll[int]().Concat(p, q), "MonoidAll == And")
			assertSamePredicate(t, F.Pipe1(p, Or(q)), SemigroupAny[int]().Concat(p, q), "SemigroupAny == Or")
			assertSamePredicate(t, F.Pipe1(p, And(q)), SemigroupAll[int]().Concat(p, q), "SemigroupAll == And")
		})
		assertSamePredicate(t, Never[int](), MonoidAny[int]().Empty(), "MonoidAny empty")
		assertSamePredicate(t, Always[int](), MonoidAll[int]().Empty(), "MonoidAll empty")
	})
}

func TestContraMapLaws_Success(t *testing.T) {
	t.Run("identity", func(t *testing.T) {
		for _, p := range lawPredicates {
			assertSamePredicate(t, p, F.Pipe1(p, ContraMap(F.Identity[int])), "ContraMap identity")
		}
	})

	t.Run("composition", func(t *testing.T) {
		f := func(n int) int { return n * 3 }
		g := func(n int) int { return n - 1 }
		for _, p := range lawPredicates {
			assertSamePredicate(t,
				F.Pipe2(p, ContraMap(f), ContraMap(g)),
				F.Pipe1(p, ContraMap(F.Flow2(g, f))),
				"ContraMap composition")
		}
	})

	t.Run("ContraMap is a boolean algebra homomorphism", func(t *testing.T) {
		f := func(n int) int { return n + 1 }
		forAll3(func(p, q, _ Predicate[int]) {
			assertSamePredicate(t,
				F.Pipe1(F.Pipe1(p, And(q)), ContraMap(f)),
				F.Pipe1(F.Pipe1(p, ContraMap(f)), And(F.Pipe1(q, ContraMap(f)))),
				"ContraMap preserves And")
			assertSamePredicate(t,
				F.Pipe1(F.Pipe1(p, Or(q)), ContraMap(f)),
				F.Pipe1(F.Pipe1(p, ContraMap(f)), Or(F.Pipe1(q, ContraMap(f)))),
				"ContraMap preserves Or")
			assertSamePredicate(t,
				F.Pipe1(Not(p), ContraMap(f)),
				Not(F.Pipe1(p, ContraMap(f))),
				"ContraMap preserves Not")
		})
	})
}

func TestFoldLaws_Success(t *testing.T) {
	t.Run("Fold with constant branches reproduces the predicate", func(t *testing.T) {
		for _, p := range lawPredicates {
			assertSamePredicate(t, p, Fold(Never[int](), Always[int]())(p), "Fold identity")
			assertSamePredicate(t, Not(p), Fold(Always[int](), Never[int]())(p), "Fold negation")
		}
	})
}
