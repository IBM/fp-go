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

package readerresult

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/common"
	"github.com/IBM/fp-go/v2/lazy"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	RE "github.com/IBM/fp-go/v2/readereither"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

// The tests in this file characterise readerresult as the specialisation
// ReaderEither[R, error, A]: every function that delegates to (or re-implements)
// readereither must behave exactly like readereither.X[R, error].

type delegEnv struct{ Base int }

type delegState struct {
	X int
	Y int
}

var (
	delegErr  = errors.New("deleg error")
	delegErr2 = errors.New("deleg error 2")
	delegEnvs = []delegEnv{{Base: 0}, {Base: 3}, {Base: -2}}

	delegLensX = L.MakeLens(
		func(s delegState) int { return s.X },
		func(s delegState, x int) delegState { s.X = x; return s },
	)
)

// delegSamples returns a constant success, a constant failure and an environment dependent value
func delegSamples() []ReaderResult[delegEnv, int] {
	return []ReaderResult[delegEnv, int]{
		Of[delegEnv](1),
		Left[delegEnv, int](delegErr),
		func(e delegEnv) Result[int] {
			if e.Base < 0 {
				return result.Left[int](delegErr2)
			}
			return result.Of(e.Base)
		},
	}
}

func delegKleisli(a int) ReaderResult[delegEnv, int] {
	return func(e delegEnv) Result[int] {
		if a+e.Base > 2 {
			return result.Left[int](fmt.Errorf("too big: %d", a+e.Base))
		}
		return result.Of(a + e.Base)
	}
}

func delegResultK(a int) Result[string] {
	if a%2 == 0 {
		return result.Of(strconv.Itoa(a))
	}
	return result.Left[string](fmt.Errorf("odd: %d", a))
}

func delegOnLeft(err error) ReaderResult[delegEnv, int] {
	return func(e delegEnv) Result[int] {
		if e.Base > 0 {
			return result.Of(e.Base * 10)
		}
		return result.Left[int](fmt.Errorf("recover failed: %w", err))
	}
}

func assertSameR[A any](t *testing.T, expected, actual Reader[delegEnv, A]) {
	t.Helper()
	for _, e := range delegEnvs {
		assert.Equal(t, expected(e), actual(e))
	}
}

func assertSameOp[A, B any](t *testing.T, expected, actual func(ReaderResult[delegEnv, A]) ReaderResult[delegEnv, B], inputs []ReaderResult[delegEnv, A]) {
	t.Helper()
	for _, in := range inputs {
		assertSameR(t, expected(in), actual(in))
	}
}

func TestDelegation_Constructors(t *testing.T) {
	getBase := func(e delegEnv) int { return e.Base }
	getErr := func(e delegEnv) error { return fmt.Errorf("env %d", e.Base) }
	idiomatic := func(e delegEnv) (int, error) {
		if e.Base < 0 {
			return 0, delegErr
		}
		return e.Base * 2, nil
	}

	for _, r := range []Result[int]{result.Of(5), result.Left[int](delegErr)} {
		assertSameR(t, RE.FromEither[delegEnv](r), FromEither[delegEnv](r))
		assertSameR(t, RE.FromEither[delegEnv](r), FromResult[delegEnv](r))
	}
	assertSameR(t, RE.Curry0(idiomatic), FromIdiomatic(idiomatic))
	assertSameR(t, RE.Curry0(idiomatic), FromReaderResultI(idiomatic))
	assertSameR(t, RE.RightReader[error](getBase), RightReader(getBase))
	assertSameR(t, RE.LeftReader[int](getErr), LeftReader[int](getErr))
	assertSameR(t, RE.Left[delegEnv, int](delegErr), Left[delegEnv, int](delegErr))
	assertSameR(t, RE.Right[delegEnv, error](7), Right[delegEnv](7))
	assertSameR(t, RE.FromReader[error](getBase), FromReader(getBase))
	assertSameR(t, RE.Of[delegEnv, error](7), Of[delegEnv](7))
	assertSameR(t, RE.OfLazy[delegEnv, error](lazy.Of(7)), OfLazy[delegEnv](lazy.Of(7)))
	assertSameR(t, RE.Ask[delegEnv, error](), Ask[delegEnv]())
	assertSameR(t, RE.Ask[delegEnv, error](), Identity[delegEnv]())
	assertSameR(t, RE.Asks[error](getBase), Asks(getBase))
	assertSameR(t, RE.Do[delegEnv, error](delegState{X: 1}), Do[delegEnv](delegState{X: 1}))

	for _, o := range []Option[int]{option.Some(3), option.None[int]()} {
		assertSameR(t, RE.FromOption[delegEnv, int](lazy.Of(delegErr))(o), FromOption[delegEnv, int](lazy.Of(delegErr))(o))
		ro := reader.Of[delegEnv](o)
		assertSameR(t, RE.FromReaderOption[delegEnv, int](lazy.Of(delegErr))(ro), FromReaderOption[delegEnv, int](lazy.Of(delegErr))(ro))
	}
	for _, a := range []int{-1, 0, 4} {
		assertSameR(t,
			RE.FromPredicate[delegEnv](N.MoreThan(0), func(x int) error { return fmt.Errorf("bad %d", x) })(a),
			FromPredicate[delegEnv](N.MoreThan(0), func(x int) error { return fmt.Errorf("bad %d", x) })(a),
		)
	}
}

func TestDelegation_Functor(t *testing.T) {
	in := delegSamples()
	for _, fa := range in {
		assertSameR(t, RE.MonadMap(fa, N.Mul(3)), MonadMap(fa, N.Mul(3)))
		assertSameR(t, RE.MonadBiMap(fa, errors.Unwrap, strconv.Itoa), MonadBiMap(fa, errors.Unwrap, strconv.Itoa))
		assertSameR(t, RE.MonadMapLeft(fa, errors.Unwrap), MonadMapLeft(fa, errors.Unwrap))
		fab := MonadMap(fa, N.Add[int])
		assertSameR(t, RE.MonadFlap(fab, 10), MonadFlap(fab, 10))
		assertSameR(t, RE.Flap[delegEnv, error, int](10)(fab), Flap[delegEnv, int](10)(fab))
	}
	assertSameOp(t, RE.Map[delegEnv, error](N.Mul(3)), Map[delegEnv](N.Mul(3)), in)
	assertSameOp(t, RE.BiMap[delegEnv](errors.Unwrap, strconv.Itoa), BiMap[delegEnv](errors.Unwrap, strconv.Itoa), in)
	assertSameOp(t, RE.MapLeft[delegEnv, error, error, int](errors.Unwrap), MapLeft[delegEnv, int](errors.Unwrap), in)
}

func TestDelegation_Chain(t *testing.T) {
	in := delegSamples()
	readerK := func(a int) Reader[delegEnv, int] { return func(e delegEnv) int { return a * e.Base } }
	optionK := func(a int) Option[int] {
		if a > 0 {
			return option.Some(a)
		}
		return option.None[int]()
	}
	for _, fa := range in {
		assertSameR(t, RE.MonadChain(fa, delegKleisli), MonadChain(fa, delegKleisli))
		assertSameR(t, RE.MonadChainReaderK[error](fa, readerK), MonadChainReaderK(fa, readerK))
		assertSameR(t, RE.MonadChainEitherK(fa, delegResultK), MonadChainEitherK(fa, delegResultK))
		assertSameR(t, RE.MonadChainFirst(fa, delegKleisli), MonadChainFirst(fa, delegKleisli))
		assertSameR(t, RE.MonadChainFirstEitherK(fa, delegResultK), MonadChainFirstEitherK(fa, delegResultK))
		assertSameR(t, RE.MonadChainFirstEitherK(fa, delegResultK), MonadChainFirstResultK(fa, delegResultK))
		assertSameR(t, RE.MonadTapEitherK(fa, delegResultK), MonadTapEitherK(fa, delegResultK))
		assertSameR(t, RE.MonadTapEitherK(fa, delegResultK), MonadTapResultK(fa, delegResultK))
		nested := MonadMap(fa, delegKleisli)
		assertSameR(t, RE.Flatten(nested), Flatten(nested))
	}
	assertSameOp(t, RE.Chain(delegKleisli), Chain(delegKleisli), in)
	assertSameOp(t, RE.ChainReaderK[error](readerK), ChainReaderK(readerK), in)
	assertSameOp(t, RE.ChainEitherK[delegEnv](delegResultK), ChainEitherK[delegEnv](delegResultK), in)
	assertSameOp(t, RE.ChainOptionK[delegEnv, int, int](lazy.Of(delegErr))(optionK), ChainOptionK[delegEnv, int, int](lazy.Of(delegErr))(optionK), in)
	assertSameOp(t, RE.ChainFirst(delegKleisli), ChainFirst(delegKleisli), in)
	assertSameOp(t, RE.ChainFirstEitherK[delegEnv](delegResultK), ChainFirstEitherK[delegEnv](delegResultK), in)
	assertSameOp(t, RE.ChainFirstEitherK[delegEnv](delegResultK), ChainFirstResultK[delegEnv](delegResultK), in)
	assertSameOp(t, RE.TapEitherK[delegEnv](delegResultK), TapEitherK[delegEnv](delegResultK), in)
	assertSameOp(t, RE.TapEitherK[delegEnv](delegResultK), TapResultK[delegEnv](delegResultK), in)
}

func TestDelegation_Apply(t *testing.T) {
	in := delegSamples()
	for _, fab := range in {
		fs := MonadMap(fab, N.Sub[int])
		for _, fa := range in {
			assertSameR(t, RE.MonadAp(fs, fa), MonadAp(fs, fa))
			assertSameR(t, RE.Ap[int](fa)(fs), Ap[int](fa)(fs))
		}
	}
}

func TestDelegation_Error(t *testing.T) {
	in := delegSamples()
	enrich := func(err error) Reader[delegEnv, error] {
		return func(e delegEnv) error { return fmt.Errorf("env %d: %w", e.Base, err) }
	}
	onRight := func(a int) Reader[delegEnv, string] { return reader.Of[delegEnv](strconv.Itoa(a)) }
	onLeft := func(err error) Reader[delegEnv, string] { return reader.Of[delegEnv](err.Error()) }
	getOrElse := func(err error) Reader[delegEnv, int] { return func(e delegEnv) int { return -e.Base } }

	for _, fa := range in {
		assertSameR(t, RE.Fold(onLeft, onRight)(fa), Fold(onLeft, onRight)(fa))
		assertSameR(t, RE.GetOrElse(getOrElse)(fa), GetOrElse(getOrElse)(fa))
		for _, fb := range in {
			assertSameR(t, RE.MonadAlt(fa, lazy.Of(fb)), MonadAlt(fa, lazy.Of(fb)))
			assertSameR(t, RE.Alt(lazy.Of(fb))(fa), Alt(lazy.Of(fb))(fa))
		}
		assertSameR(t, RE.MonadChainFirstLeft[int](fa, delegOnLeft), MonadChainFirstLeft(fa, delegOnLeft))
		assertSameR(t, RE.MonadTapLeft[int](fa, delegOnLeft), MonadTapLeft(fa, delegOnLeft))
	}
	assertSameOp(t, RE.OrElse(delegOnLeft), OrElse(delegOnLeft), in)
	assertSameOp(t, RE.OrLeft[int](enrich), OrLeft[delegEnv, int](enrich), in)
	assertSameOp(t, RE.ChainFirstLeft[int](delegOnLeft), ChainFirstLeft[int](delegOnLeft), in)
	assertSameOp(t, RE.TapLeft[int](delegOnLeft), TapLeft[int](delegOnLeft), in)
}

func TestDelegation_Environment(t *testing.T) {
	in := delegSamples()
	shift := func(e delegEnv) delegEnv { return delegEnv{Base: e.Base + 1} }
	for _, fa := range in {
		assertSameR(t, RE.Local[error, int](shift)(fa), Local[int](shift)(fa))
		for _, e := range delegEnvs {
			assert.Equal(t, RE.Read[error, int](e)(fa), Read[int](e)(fa))
		}
	}
}

func TestDelegation_Bind(t *testing.T) {
	initX := func(x int) delegState { return delegState{X: x} }
	setY := func(y int) func(delegState) delegState { return func(s delegState) delegState { s.Y = y; return s } }
	stateK := func(s delegState) ReaderResult[delegEnv, int] { return delegKleisli(s.X) }
	stateReaderK := func(s delegState) Reader[delegEnv, int] { return func(e delegEnv) int { return s.X + e.Base } }
	stateResultK := func(s delegState) Result[int] {
		return F.Pipe1(delegResultK(s.X), result.Map(func(s string) int { return len(s) }))
	}
	inS := []ReaderResult[delegEnv, delegState]{
		Do[delegEnv](delegState{X: 1}),
		Do[delegEnv](delegState{X: 2}),
		Left[delegEnv, delegState](delegErr),
	}
	values := delegSamples()

	assertSameOp(t, RE.Bind(setY, stateK), Bind(setY, stateK), inS)
	assertSameOp(t, RE.Let[delegEnv, error](setY, func(s delegState) int { return s.X * 2 }), Let[delegEnv](setY, func(s delegState) int { return s.X * 2 }), inS)
	assertSameOp(t, RE.LetTo[delegEnv, error](setY, 9), LetTo[delegEnv](setY, 9), inS)
	assertSameOp(t, RE.BindL(delegLensX, delegKleisli), BindL(delegLensX, delegKleisli), inS)
	assertSameOp(t, RE.LetL[delegEnv, error](delegLensX, N.Mul(5)), LetL[delegEnv](delegLensX, N.Mul(5)), inS)
	assertSameOp(t, RE.LetToL[delegEnv, error](delegLensX, 4), LetToL[delegEnv](delegLensX, 4), inS)
	assertSameOp(t, RE.BindReaderK[delegEnv, error](setY, stateReaderK), BindReaderK(setY, stateReaderK), inS)
	assertSameOp(t, RE.BindEitherK[delegEnv](setY, stateResultK), BindEitherK[delegEnv](setY, stateResultK), inS)
	assertSameOp(t, RE.BindEitherK[delegEnv](setY, stateResultK), BindResultK[delegEnv](setY, stateResultK), inS)
	for _, fa := range values {
		assertSameOp(t, RE.ApS(setY, fa), ApS(setY, fa), inS)
		assertSameOp(t, RE.ApSL(delegLensX, fa), ApSL(delegLensX, fa), inS)
		assertSameR(t, RE.BindTo[delegEnv, error](initX)(fa), BindTo[delegEnv](initX)(fa))
	}
	for _, r := range []Result[int]{result.Of(5), result.Left[int](delegErr)} {
		assertSameOp(t, RE.ApEitherS[delegEnv](setY, r), ApEitherS[delegEnv](setY, r), inS)
		assertSameOp(t, RE.ApEitherS[delegEnv](setY, r), ApResultS[delegEnv](setY, r), inS)
		assertSameR(t, RE.BindToEither[delegEnv, error](initX)(r), BindToEither[delegEnv](initX)(r))
		assertSameR(t, RE.BindToEither[delegEnv, error](initX)(r), BindToResult[delegEnv](initX)(r))
	}
	getBase := func(e delegEnv) int { return e.Base }
	assertSameOp(t, RE.ApReaderS[delegEnv, error](setY, getBase), ApReaderS(setY, getBase), inS)
	assertSameR(t, RE.BindToReader[delegEnv, error](initX)(getBase), BindToReader[delegEnv](initX)(getBase))
}

func TestDelegation_Traverse(t *testing.T) {
	inputs := [][]int{nil, {}, {0}, {0, 1}, {0, 1, 2, 3}}
	withIndex := func(i, a int) ReaderResult[delegEnv, int] { return delegKleisli(i * a) }
	for _, as := range inputs {
		assertSameR(t, RE.TraverseArray(delegKleisli)(as), TraverseArray(delegKleisli)(as))
		assertSameR(t, RE.TraverseArrayWithIndex(withIndex)(as), TraverseArrayWithIndex(withIndex)(as))
		rrs := make([]ReaderResult[delegEnv, int], len(as))
		for i, a := range as {
			rrs[i] = delegKleisli(a)
		}
		assertSameR(t, RE.SequenceArray(rrs), SequenceArray(rrs))
	}
	in := delegSamples()
	for _, a := range in {
		assertSameR(t, RE.SequenceT1(a), SequenceT1(a))
		for _, b := range in {
			assertSameR(t, RE.SequenceT2(a, b), SequenceT2(a, b))
			assertSameR(t, RE.SequenceT3(a, b, a), SequenceT3(a, b, a))
			assertSameR(t, RE.SequenceT4(a, b, a, b), SequenceT4(a, b, a, b))
		}
	}
}

func TestDelegation_Monoid(t *testing.T) {
	in := delegSamples()
	mre := RE.ApplicativeMonoid[delegEnv, error](N.MonoidSum[int]())
	mrr := ApplicativeMonoid[delegEnv](N.MonoidSum[int]())
	are := RE.AlternativeMonoid[delegEnv, error](N.MonoidSum[int]())
	arr := AlternativeMonoid[delegEnv](N.MonoidSum[int]())
	zero := lazy.Of(Left[delegEnv, int](delegErr))
	lre := RE.AltMonoid(zero)
	lrr := AltMonoid(zero)
	assertSameR(t, mre.Empty(), mrr.Empty())
	assertSameR(t, are.Empty(), arr.Empty())
	assertSameR(t, lre.Empty(), lrr.Empty())
	for _, x := range in {
		for _, y := range in {
			assertSameR(t, mre.Concat(x, y), mrr.Concat(x, y))
			assertSameR(t, are.Concat(x, y), arr.Concat(x, y))
			assertSameR(t, lre.Concat(x, y), lrr.Concat(x, y))
		}
	}
}

func TestDelegation_Curry(t *testing.T) {
	f0 := func(e delegEnv) (int, error) { return e.Base, nil }
	f1 := func(e delegEnv, a int) (int, error) {
		if a < 0 {
			return 0, delegErr
		}
		return e.Base + a, nil
	}
	f2 := func(e delegEnv, a, b int) (int, error) { return f1(e, a-b) }
	f3 := func(e delegEnv, a, b, c int) (int, error) { return f1(e, a-b-c) }

	assertSameR(t, RE.Curry0(f0), Curry0(f0))
	assertSameR(t, RE.From0(f0)(), From0(f0)())
	for _, a := range []int{-1, 2} {
		assertSameR(t, RE.Curry1(f1)(a), Curry1(f1)(a))
		assertSameR(t, RE.Curry2(f2)(a)(1), Curry2(f2)(a)(1))
		assertSameR(t, RE.Curry3(f3)(a)(1)(0), Curry3(f3)(a)(1)(0))
		assertSameR(t, RE.From1(f1)(a), From1(f1)(a))
		assertSameR(t, RE.From2(f2)(a, 1), From2(f2)(a, 1))
		assertSameR(t, RE.From3(f3)(a, 1, 0), From3(f3)(a, 1, 0))
		for _, e := range delegEnvs {
			v1, err1 := RE.Uncurry1(Curry1(f1))(e, a)
			w1, errw1 := Uncurry1(Curry1(f1))(e, a)
			assert.Equal(t, v1, w1)
			assert.Equal(t, err1, errw1)
			v2, err2 := RE.Uncurry2(Curry2(f2))(e, a, 1)
			w2, errw2 := Uncurry2(Curry2(f2))(e, a, 1)
			assert.Equal(t, v2, w2)
			assert.Equal(t, err2, errw2)
			v3, err3 := RE.Uncurry3(Curry3(f3))(e, a, 1, 0)
			w3, errw3 := Uncurry3(Curry3(f3))(e, a, 1, 0)
			assert.Equal(t, v3, w3)
			assert.Equal(t, err3, errw3)
		}
	}
}
