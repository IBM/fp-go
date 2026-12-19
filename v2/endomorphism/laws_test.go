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

package endomorphism

import (
	"slices"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	M "github.com/IBM/fp-go/v2/monoid"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/stretchr/testify/assert"
)

// samples are the inputs on which endomorphisms are compared extensionally.
var samples = []int{-7, -1, 0, 1, 2, 5, 13, 100}

// assertEndoEqual asserts that two endomorphisms agree on all samples.
func assertEndoEqual(t *testing.T, expected, actual Endomorphism[int], msg string) {
	t.Helper()
	for _, x := range samples {
		assert.Equal(t, expected(x), actual(x), "%s (input %d)", msg, x)
	}
}

// lawFunctions is a set of endomorphisms used to instantiate the laws.
var lawFunctions = []Endomorphism[int]{double, increment, square, negate, N.Add(-3), F.Identity[int]}

func TestMonoidLaws_Success(t *testing.T) {
	m := Monoid[int]()
	sg := Semigroup[int]()

	t.Run("empty behaves as F.Identity", func(t *testing.T) {
		assertEndoEqual(t, F.Identity[int], m.Empty(), "Empty")
		assertEndoEqual(t, F.Identity[int], Identity[int](), "Identity")
	})

	for _, f := range lawFunctions {
		t.Run("left and right identity", func(t *testing.T) {
			assertEndoEqual(t, f, m.Concat(m.Empty(), f), "left identity")
			assertEndoEqual(t, f, m.Concat(f, m.Empty()), "right identity")
		})
		for _, g := range lawFunctions {
			for _, h := range lawFunctions {
				t.Run("associativity", func(t *testing.T) {
					assertEndoEqual(t, m.Concat(m.Concat(f, g), h), m.Concat(f, m.Concat(g, h)), "monoid associativity")
					assertEndoEqual(t, sg.Concat(sg.Concat(f, g), h), sg.Concat(f, sg.Concat(g, h)), "semigroup associativity")
				})
			}
		}
	}
}

func TestMonoidLaws_Integration(t *testing.T) {
	t.Run("concat is right-to-left function composition", func(t *testing.T) {
		for _, f := range lawFunctions {
			for _, g := range lawFunctions {
				assertEndoEqual(t, F.Flow2(g, f), Monoid[int]().Concat(f, g), "monoid concat")
				assertEndoEqual(t, F.Flow2(g, f), Semigroup[int]().Concat(f, g), "semigroup concat")
			}
		}
	})

	t.Run("ConcatAll equals M.ConcatAll over the monoid", func(t *testing.T) {
		for n := range len(lawFunctions) + 1 {
			es := lawFunctions[:n]
			assertEndoEqual(t, M.ConcatAll(Monoid[int]())(es), ConcatAll(es), "ConcatAll")
		}
	})

	t.Run("Reduce equals Build of reversed ConcatAll", func(t *testing.T) {
		for n := range len(lawFunctions) + 1 {
			es := slices.Clone(lawFunctions[:n])
			expected := Reduce(es)
			slices.Reverse(es)
			assert.Equal(t, expected, Build(ConcatAll(es)))
		}
	})
}

func TestMonoidLaws_EdgeCases(t *testing.T) {
	t.Run("ConcatAll of empty and nil slice is identity", func(t *testing.T) {
		assertEndoEqual(t, F.Identity[int], ConcatAll([]Endomorphism[int]{}), "empty")
		assertEndoEqual(t, F.Identity[int], ConcatAll[int](nil), "nil")
	})

	t.Run("Reduce of empty slice is zero value", func(t *testing.T) {
		assert.Equal(t, 0, Reduce([]Endomorphism[int]{}))
		assert.Equal(t, "", Reduce[string](nil))
	})

	t.Run("ConcatAll applies each function exactly once, last first", func(t *testing.T) {
		var order []string
		trace := func(name string) Endomorphism[int] {
			return func(x int) int {
				order = append(order, name)
				return x
			}
		}
		composed := ConcatAll([]Endomorphism[int]{trace("f"), trace("g"), trace("h")})
		assert.Empty(t, order, "ConcatAll must not run functions at construction")
		composed(0)
		assert.Equal(t, []string{"h", "g", "f"}, order)
	})
}

func TestFunctorLaws_Success(t *testing.T) {
	for _, ma := range lawFunctions {
		t.Run("identity", func(t *testing.T) {
			assertEndoEqual(t, ma, Map(F.Identity[int])(ma), "Map(Identity)")
			assertEndoEqual(t, ma, MonadMap(F.Identity[int], ma), "MonadMap(Identity)")
		})
		for _, f := range lawFunctions {
			for _, g := range lawFunctions {
				t.Run("composition", func(t *testing.T) {
					assertEndoEqual(t,
						MonadMap(F.Flow2(g, f), ma),
						MonadMap(f, MonadMap(g, ma)),
						"MonadMap(f . g) == MonadMap(f) . MonadMap(g)")
					// the curried Map(f) is Compose(f), so it applies f before its argument
					assertEndoEqual(t,
						Map(F.Flow2(f, g))(ma),
						F.Pipe2(ma, Map(g), Map(f)),
						"Map(g . f) == Map(f) . Map(g)")
				})
			}
		}
	}
}

func TestMonadLaws_Success(t *testing.T) {
	of := F.Identity[int]
	for _, m := range lawFunctions {
		t.Run("left and right identity", func(t *testing.T) {
			assertEndoEqual(t, m, MonadChain(of, m), "left identity")
			assertEndoEqual(t, m, MonadChain(m, of), "right identity")
		})
		for _, f := range lawFunctions {
			t.Run("derived operations", func(t *testing.T) {
				assertEndoEqual(t, MonadChain(m, f), Chain(f)(m), "MonadChain == Chain")
				assertEndoEqual(t, MonadMap(m, f), Map(f)(m), "Map(f)(m) == MonadMap(m, f)")
				assertEndoEqual(t, Compose(f)(m), Map(f)(m), "Map == Compose")
				assertEndoEqual(t, MonadAp(f, m), Ap(m)(f), "MonadAp == Ap")
				assertEndoEqual(t, MonadCompose(f, m), Compose(m)(f), "MonadCompose == Compose")
				assertEndoEqual(t, MonadCompose(f, m), MonadChain(m, f), "Compose is flipped Chain")
				assertEndoEqual(t, MonadMap(f, m), MonadAp(f, m), "Map == Ap")
				assertEndoEqual(t, m, MonadChainFirst(m, f), "MonadChainFirst keeps first result")
				assertEndoEqual(t, m, ChainFirst(f)(m), "ChainFirst keeps first result")
			})
			for _, g := range lawFunctions {
				t.Run("associativity", func(t *testing.T) {
					assertEndoEqual(t, MonadChain(MonadChain(m, f), g), MonadChain(m, MonadChain(f, g)), "chain associativity")
					assertEndoEqual(t, MonadAp(MonadAp(m, f), g), MonadAp(m, MonadAp(f, g)), "ap associativity")
				})
			}
		}
	}
}

func TestChainFirst_Success(t *testing.T) {
	t.Run("runs effect exactly once on the result of the first", func(t *testing.T) {
		var seen []int
		record := func(x int) int {
			seen = append(seen, x)
			return x * 1000
		}
		chained := F.Pipe1(double, ChainFirst(record))
		assert.Empty(t, seen, "ChainFirst must not run functions at construction")
		assert.Equal(t, 10, chained(5))
		assert.Equal(t, []int{10}, seen)
	})
}

func TestFlatten_Success(t *testing.T) {
	t.Run("applies outer transformation to identity", func(t *testing.T) {
		for _, f := range lawFunctions {
			assertEndoEqual(t, f, Flatten(Map(f)), "Flatten(Map(f)) == f")
			assertEndoEqual(t, f, Flatten(Compose(f)), "Flatten(Compose(f)) == f")
			assertEndoEqual(t, f, Flatten(F.Constant1[Endomorphism[int]](f)), "Flatten(const f) == f")
		}
	})
}

func TestJoin_Success(t *testing.T) {
	t.Run("self application", func(t *testing.T) {
		assertEndoEqual(t, square, Join(func(a int) Endomorphism[int] { return N.Mul(a) }), "Join(Mul) == square")
		assertEndoEqual(t, double, Join(func(a int) Endomorphism[int] { return N.Add(a) }), "Join(Add) == double")
	})

	t.Run("Join of a constant Kleisli is the constant endomorphism", func(t *testing.T) {
		for _, f := range lawFunctions {
			assertEndoEqual(t, f, Join(F.Constant1[int](f)), "Join(const f) == f")
		}
	})
}

func TestRead_Success(t *testing.T) {
	t.Run("Read applies endomorphisms to the captured value", func(t *testing.T) {
		for _, x := range samples {
			for _, f := range lawFunctions {
				assert.Equal(t, f(x), Read(x)(f))
			}
		}
	})

	t.Run("Read of zero value equals Build", func(t *testing.T) {
		for _, f := range lawFunctions {
			assert.Equal(t, Build(f), Read(0)(f))
		}
	})

	t.Run("Read distributes over composition", func(t *testing.T) {
		for _, f := range lawFunctions {
			for _, g := range lawFunctions {
				assert.Equal(t, Read(Read(5)(g))(f), Read(5)(MonadCompose(f, g)))
			}
		}
	})
}

func TestFromSemigroup_Integration(t *testing.T) {
	t.Run("FromSemigroup is a semigroup homomorphism into endomorphisms", func(t *testing.T) {
		sg := N.SemigroupSum[int]()
		k := FromSemigroup(sg)
		for _, a := range samples {
			for _, b := range samples {
				// k(a) . k(b) == k(b + a) under data-last: (x + b) + a
				assertEndoEqual(t, k(sg.Concat(b, a)), MonadCompose(k(a), k(b)), "homomorphism")
			}
		}
	})
}
