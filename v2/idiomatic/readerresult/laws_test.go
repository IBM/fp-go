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

package readerresult_test

import (
	"errors"
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	RR "github.com/IBM/fp-go/v2/idiomatic/readerresult"
	RRT "github.com/IBM/fp-go/v2/idiomatic/readerresult/testing"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/stretchr/testify/assert"
)

type lawEnv struct{ Base int }

var (
	errLaw  = errors.New("law")
	sample  = lawEnv{Base: 3}
	eqInt   = RRT.Eq(EQ.FromStrictEquals[int](), sample)
	eqStr   = RRT.Eq(EQ.FromStrictEquals[string](), sample)
	eqInts  = RRT.Eq(EQ.FromEquals(func(a, b []int) bool { return assert.ObjectsAreEqual(a, b) }), sample)
	samples = []RR.ReaderResult[lawEnv, int]{
		RR.Of[lawEnv](1),
		RR.Left[lawEnv, int](errLaw),
		RR.Asks(func(e lawEnv) int { return e.Base }),
	}
)

func TestMonadLaws_Success(t *testing.T) {
	laws := RRT.AssertLaws(t,
		EQ.FromStrictEquals[int](),
		EQ.FromStrictEquals[string](),
		EQ.FromStrictEquals[bool](),
		strconv.Itoa,
		func(s string) bool { return len(s) > 1 },
		sample,
	)
	for i := range 20 {
		assert.True(t, laws(i*7-50))
	}
}

func TestDerivedLaws_Success(t *testing.T) {
	f := func(a int) RR.ReaderResult[lawEnv, string] {
		return func(e lawEnv) (string, error) {
			if a < 0 {
				return "", errLaw
			}
			return strconv.Itoa(a + e.Base), nil
		}
	}
	for _, fa := range samples {
		// Map == Chain . Of
		assert.True(t, eqStr.Equals(RR.Map[lawEnv](strconv.Itoa)(fa), RR.Chain(F.Flow2(strconv.Itoa, RR.Of[lawEnv, string]))(fa)))
		// Ap consistent with Chain
		fab := RR.Of[lawEnv](N.Add(2))
		assert.True(t, eqInt.Equals(RR.MonadAp(fab, fa), RR.MonadChain(fab, func(g func(int) int) RR.ReaderResult[lawEnv, int] {
			return RR.MonadMap(fa, g)
		})))
		// Flatten == Chain(Identity)
		assert.True(t, eqStr.Equals(RR.Flatten(RR.Map[lawEnv](f)(fa)), RR.Chain(f)(fa)))
		// Flap == Map(apply)
		assert.True(t, eqInt.Equals(RR.MonadFlap(RR.Map[lawEnv](N.Add[int])(fa), 5), RR.Map[lawEnv](N.Add(5))(fa)))
		// MapLeft(Identity) and BiMap(Identity, Identity) are identities
		assert.True(t, eqInt.Equals(RR.MapLeft[lawEnv, int](F.Identity[error])(fa), fa))
		assert.True(t, eqInt.Equals(RR.BiMap[lawEnv](F.Identity[error], F.Identity[int])(fa), fa))
		// ChainFirstLeft keeps the original value
		assert.True(t, eqInt.Equals(RR.ChainFirstLeft[int](func(e error) RR.ReaderResult[lawEnv, string] {
			return RR.Left[lawEnv, string](e)
		})(fa), fa))
		// OrElse(Left) is identity, Alt with Left is identity
		assert.True(t, eqInt.Equals(RR.OrElse(RR.Left[lawEnv, int])(fa), fa))
		assert.True(t, eqInt.Equals(RR.MonadAlt(fa, F.Constant(RR.Left[lawEnv, int](errLaw))), fa))
		// GetOrElse(Of) of Fold
		get := RR.GetOrElse(F.Constant1[error](reader.Of[lawEnv](-1)))(fa)(sample)
		fold := RR.Fold(F.Constant1[error](reader.Of[lawEnv](-1)), reader.Of[lawEnv, int])(fa)(sample)
		assert.Equal(t, get, fold)
	}
}

func TestBindLaws_Success(t *testing.T) {
	type S struct{ A, B int }
	setA := func(a int) func(S) S { return func(s S) S { s.A = a; return s } }
	setB := func(b int) func(S) S { return func(s S) S { s.B = b; return s } }
	eqS := RRT.Eq(EQ.FromStrictEquals[S](), sample)
	k := func(s S) RR.ReaderResult[lawEnv, int] { return RR.Asks(func(e lawEnv) int { return e.Base + s.A }) }
	for _, fa := range samples {
		start := RR.BindTo[lawEnv](func(a int) S { return S{A: a} })(fa)
		// Bind == manual Chain/Map
		assert.True(t, eqS.Equals(RR.Bind(setB, k)(start), RR.Chain(func(s S) RR.ReaderResult[lawEnv, S] {
			return RR.Map[lawEnv](func(b int) S { return setB(b)(s) })(k(s))
		})(start)))
		// Let == Map
		assert.True(t, eqS.Equals(RR.Let[lawEnv](setB, func(s S) int { return s.A * 2 })(start),
			RR.Map[lawEnv](func(s S) S { return setB(s.A * 2)(s) })(start)))
		// ApS == Bind with constant
		assert.True(t, eqS.Equals(RR.ApS(setA, fa)(RR.Of[lawEnv](S{})), RR.Bind(setA, F.Constant1[S](fa))(RR.Of[lawEnv](S{}))))
	}
}

func TestTraversableLaws_Success(t *testing.T) {
	as := []int{1, 2, 3}
	// traverse with Of == Of
	assert.True(t, eqInts.Equals(RR.TraverseArray(RR.Of[lawEnv, int])(as), RR.Of[lawEnv](as)))
	// Sequence == Traverse(Identity)
	rrs := []RR.ReaderResult[lawEnv, int]{RR.Of[lawEnv](1), RR.Asks(func(e lawEnv) int { return e.Base })}
	assert.True(t, eqInts.Equals(RR.SequenceArray(rrs), RR.TraverseArray(F.Identity[RR.ReaderResult[lawEnv, int]])(rrs)))
	assert.True(t, eqInts.Equals(RR.SequenceArray(append(rrs, RR.Left[lawEnv, int](errLaw))), RR.Left[lawEnv, []int](errLaw)))
}

func TestMonoidLaws_Success(t *testing.T) {
	monoids := map[string]RR.Monoid[lawEnv, int]{
		"applicative": RR.ApplicativeMonoid[lawEnv](N.MonoidSum[int]()),
		"alternative": RR.AlternativeMonoid[lawEnv](N.MonoidSum[int]()),
		"alt":         RR.AltMonoid(F.Constant(RR.Left[lawEnv, int](errLaw))),
	}
	for name, m := range monoids {
		t.Run(name, func(t *testing.T) {
			for _, x := range samples {
				// the alternative monoid recovers a failure with its (successful) empty value,
				// so identity only holds for successful computations
				if _, err := x(sample); name != "alternative" || err == nil {
					assert.True(t, eqInt.Equals(m.Concat(m.Empty(), x), x))
					assert.True(t, eqInt.Equals(m.Concat(x, m.Empty()), x))
				}
				for _, y := range samples {
					for _, z := range samples {
						assert.True(t, eqInt.Equals(m.Concat(m.Concat(x, y), z), m.Concat(x, m.Concat(y, z))))
					}
				}
			}
		})
	}
}

func TestLiftMorphism_Success(t *testing.T) {
	// FromReader preserves Of and Chain
	rf := func(a int) reader.Reader[lawEnv, int] { return func(e lawEnv) int { return a * e.Base } }
	ra := func(e lawEnv) int { return e.Base + 1 }
	assert.True(t, eqInt.Equals(RR.FromReader(reader.Of[lawEnv](4)), RR.Of[lawEnv](4)))
	assert.True(t, eqInt.Equals(RR.FromReader(reader.Chain(rf)(ra)), RR.Chain(F.Flow2(rf, RR.FromReader[lawEnv, int]))(RR.FromReader(ra))))
	// FromResult preserves Of and Chain
	assert.True(t, eqInt.Equals(RR.FromResult[lawEnv](4, nil), RR.Of[lawEnv](4)))
	assert.True(t, eqInt.Equals(RR.ChainReaderK[lawEnv](func(a int) (int, error) { return a + 1, nil })(RR.FromResult[lawEnv](1, nil)), RR.FromResult[lawEnv](2, nil)))
}
