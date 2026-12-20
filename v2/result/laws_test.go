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

package result

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	FT "github.com/IBM/fp-go/v2/internal/functor/testing"
	MT "github.com/IBM/fp-go/v2/internal/monad/testing"
	"github.com/IBM/fp-go/v2/internal/utils"
	N "github.com/IBM/fp-go/v2/number"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

var errLaw = errors.New("law")

func lawSamples() []Result[int] {
	return []Result[int]{Right(-3), Right(0), Right(7), Left[int](errLaw)}
}

func halve(n int) Result[int] {
	if n%2 == 0 {
		return Right(n / 2)
	}
	return Left[int](errLaw)
}

type lawState struct {
	X int
	Y string
}

func TestLaws_Monad(t *testing.T) {
	t.Run("type class instances", func(t *testing.T) {
		laws := MT.MonadAssertLaws(t,
			Eq(EQ.FromStrictEquals[int]()),
			Eq(EQ.FromStrictEquals[string]()),
			Eq(EQ.FromStrictEquals[int]()),

			Pointed[int](),
			Pointed[func(int) int](),
			Pointed[func(string) int](),
			Pointed[func(func(int) string) string](),

			Functor[func(string) int, func(func(int) string) func(int) int](),

			Monad[func(int) string, string](),
			Monad[func(int) string, func(int) int](),

			Monad[int, int](),
			Monad[int, string](),
			Monad[int, int](),
			Monad[string, int](),

			strconv.Itoa,
			S.Size,
		)
		for i := range 10 {
			assert.True(t, laws(i*7-20))
		}
	})

	t.Run("left identity, right identity and associativity incl. Left", func(t *testing.T) {
		for i := range 10 {
			assert.Equal(t, halve(i), Chain(halve)(Of(i)))
		}
		for _, r := range lawSamples() {
			assert.Equal(t, r, Chain(Of[int])(r))
			assert.Equal(t,
				F.Pipe2(r, Chain(halve), Chain(halve)),
				Chain(F.Flow2(halve, Chain(halve)))(r),
			)
		}
	})
}

func TestLaws_Functor(t *testing.T) {
	laws := FT.FunctorAssertLaws(t,
		Eq(EQ.FromStrictEquals[int]()),
		Eq(EQ.FromStrictEquals[int]()),
		Functor[int, int](),
		Functor[int, string](),
		Functor[int, int](),
		Functor[string, int](),
		strconv.Itoa,
		S.Size,
	)
	for _, r := range lawSamples() {
		assert.True(t, laws(r))
	}
}

func TestLaws_DerivedOps(t *testing.T) {
	t.Run("Map equals Chain of Of", func(t *testing.T) {
		for _, r := range lawSamples() {
			assert.Equal(t, Map(strconv.Itoa)(r), Chain(F.Flow2(strconv.Itoa, Of[string]))(r))
		}
	})

	t.Run("Ap consistent with Chain", func(t *testing.T) {
		fabs := []Result[func(int) string]{Right(strconv.Itoa), Left[func(int) string](errors.New("fab"))}
		for _, fab := range fabs {
			for _, fa := range lawSamples() {
				assert.Equal(t,
					MonadChain(fab, func(f func(int) string) Result[string] { return Map(f)(fa) }),
					MonadAp(fab, fa),
				)
			}
		}
	})

	t.Run("ChainFirst keeps the original value", func(t *testing.T) {
		for _, r := range lawSamples() {
			assert.Equal(t,
				Chain(func(a int) Result[int] { return MapTo[int](a)(halve(a)) })(r),
				ChainFirst(halve)(r),
			)
		}
	})

	t.Run("MapTo and ChainTo", func(t *testing.T) {
		for _, r := range lawSamples() {
			assert.Equal(t, Map(F.Constant1[int]("x"))(r), MapTo[int]("x")(r))
			// ChainTo ignores the first Result entirely, even a Left (documented behaviour)
			assert.Equal(t, Right("x"), ChainTo[int](Right("x"))(r))
			assert.Equal(t, Right("x"), MonadChainTo(r, Right("x")))
		}
	})

	t.Run("Flap equals Ap of Of", func(t *testing.T) {
		fab := Right(strconv.Itoa)
		assert.Equal(t, Ap[string](Of(3))(fab), Flap[string](3)(fab))
	})
}

func TestLaws_Fold(t *testing.T) {
	t.Run("Of hits onRight", func(t *testing.T) {
		F.Pipe1(Of(42), Fold(func(e error) int { t.Fatal(e); return 0 }, func(n int) int {
			assert.Equal(t, 42, n)
			return n
		}))
	})

	t.Run("Left hits onLeft", func(t *testing.T) {
		F.Pipe1(Left[int](errLaw), Fold(func(e error) int {
			assert.Equal(t, errLaw, e)
			return 0
		}, func(n int) int { t.Fatalf("unexpected %d", n); return n }))
	})

	t.Run("GetOrElse", func(t *testing.T) {
		assert.Equal(t, 42, GetOrElse(F.Constant1[error](0))(Of(42)))
		assert.Equal(t, 0, GetOrElse(F.Constant1[error](0))(Left[int](errLaw)))
	})
}

func TestLaws_ShortCircuit(t *testing.T) {
	never := func(t *testing.T) func(int) Result[int] {
		return func(n int) Result[int] { t.Fatalf("called with %d", n); return Of(n) }
	}

	t.Run("Chain, ChainFirst, Map, Bind do not call f after Left", func(t *testing.T) {
		left := Left[int](errLaw)
		assert.Equal(t, left, Chain(never(t))(left))
		assert.Equal(t, left, ChainFirst(never(t))(left))
		assert.Equal(t, left, Map(F.Flow2(never(t), GetOrElse(F.Constant1[error](0))))(left))
		assert.Equal(t, Left[lawState](errLaw), F.Pipe1(
			Left[lawState](errLaw),
			Bind(func(x int) func(lawState) lawState { return func(s lawState) lawState { s.X = x; return s } },
				func(s lawState) Result[int] { return never(t)(s.X) }),
		))
	})

	t.Run("Ap returns the Left of the function first", func(t *testing.T) {
		e1, e2 := errors.New("e1"), errors.New("e2")
		assert.Equal(t, Left[string](e1), MonadAp(Left[func(int) string](e1), Left[int](e2)))
		assert.Equal(t, Left[string](e2), MonadAp(Right(strconv.Itoa), Left[int](e2)))
	})

	t.Run("TraverseArray returns the first Left", func(t *testing.T) {
		e1, e2 := errors.New("e1"), errors.New("e2")
		f := func(n int) Result[int] {
			switch n {
			case 1:
				return Left[int](e1)
			case 2:
				return Left[int](e2)
			}
			return Of(n)
		}
		assert.Equal(t, Left[[]int](e1), TraverseArray(f)([]int{0, 1, 2}))
	})
}

func TestLaws_Traversable(t *testing.T) {
	data := []int{1, 2, 3, 4}

	t.Run("traverse with Of equals Of", func(t *testing.T) {
		assert.Equal(t, Of(data), TraverseArray(Of[int])(data))
		m := map[string]int{"a": 1, "b": 2}
		assert.Equal(t, Of(m), TraverseRecord[string](Of[int])(m))
		assert.Equal(t, Of(data), F.Pipe1(TraverseSeq(Of[int])(slices.Values(data)), Map(slices.Collect[int])))
	})

	t.Run("Sequence equals Traverse of Identity", func(t *testing.T) {
		for _, r := range lawSamples() {
			as := []Result[int]{Right(1), r, Right(2)}
			assert.Equal(t, TraverseArray(F.Identity[Result[int]])(as), SequenceArray(as))
			m := map[string]Result[int]{"a": Right(1), "b": r}
			assert.Equal(t, TraverseRecord[string](F.Identity[Result[int]])(m), SequenceRecord(m))
		}
	})

	t.Run("traverse composes Map", func(t *testing.T) {
		assert.Equal(t,
			Map(func(as []int) []string {
				out := make([]string, len(as))
				for i, a := range as {
					out[i] = strconv.Itoa(a)
				}
				return out
			})(TraverseArray(Of[int])(data)),
			TraverseArray(F.Flow2(strconv.Itoa, Of[string]))(data),
		)
	})

	t.Run("TraverseArray of a failing function", func(t *testing.T) {
		assert.Equal(t, Left[[]int](errLaw), TraverseArray(halve)(data))
		assert.Equal(t, Of([]int{1, 2}), TraverseArray(halve)([]int{2, 4}))
	})
}

func TestLaws_DoNotation(t *testing.T) {
	setX := func(x int) func(lawState) lawState { return func(s lawState) lawState { s.X = x; return s } }
	setY := func(y string) func(lawState) lawState { return func(s lawState) lawState { s.Y = y; return s } }

	t.Run("Bind and Let match manual Chain and Map", func(t *testing.T) {
		for _, r := range lawSamples() {
			start := Map(func(x int) lawState { return lawState{X: x} })(r)
			bindX := func(s lawState) Result[int] { return halve(s.X) }
			letY := func(s lawState) string { return strconv.Itoa(s.X) }

			assert.Equal(t,
				Chain(func(s lawState) Result[lawState] { return Map(func(x int) lawState { return setX(x)(s) })(bindX(s)) })(start),
				Bind(setX, bindX)(start),
			)
			assert.Equal(t, Map(func(s lawState) lawState { return setY(letY(s))(s) })(start), Let(setY, letY)(start))
			assert.Equal(t, Map(setY("c"))(start), LetTo(setY, "c")(start))
			assert.Equal(t, Map(setX(5))(start), ApS(setX, Right(5))(start))
			assert.Equal(t, Map(func(x int) lawState { return lawState{X: x} })(r), BindTo(func(x int) lawState { return lawState{X: x} })(r))
		}
	})

	t.Run("full pipeline", func(t *testing.T) {
		res := F.Pipe3(
			Do(lawState{}),
			Bind(setX, F.Constant1[lawState](Right(4))),
			Let(setY, func(s lawState) string { return strconv.Itoa(s.X) }),
			Map(func(s lawState) int { return s.X + S.Size(s.Y) }),
		)
		assert.Equal(t, Of(5), res)
	})
}

func TestLaws_Alt(t *testing.T) {
	samples := append(lawSamples(), Left[int](errors.New("other")))
	t.Run("associativity", func(t *testing.T) {
		for _, a := range samples {
			for _, b := range samples {
				for _, c := range samples {
					assert.Equal(t,
						MonadAlt(MonadAlt(a, F.Constant(b)), F.Constant(c)),
						MonadAlt(a, F.Constant(MonadAlt(b, F.Constant(c)))),
					)
				}
			}
		}
	})

	t.Run("second is lazy", func(t *testing.T) {
		assert.Equal(t, Of(1), Alt(func() Result[int] { t.Fatal("evaluated"); return Of(0) })(Of(1)))
	})

	t.Run("ApplicativeMonoid laws on sums", func(t *testing.T) {
		m := ApplicativeMonoid(N.MonoidSum[int]())
		for _, a := range samples {
			assert.Equal(t, a, m.Concat(m.Empty(), a))
			assert.Equal(t, a, m.Concat(a, m.Empty()))
		}
		assert.Equal(t, Of(utils.Inc(1)), m.Concat(Of(1), Of(1)))
	})
}
