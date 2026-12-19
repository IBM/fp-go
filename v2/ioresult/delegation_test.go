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

package ioresult

import (
	"errors"
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/utils"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioeither"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

// errDelegation is the error used by the delegation tests.
var errDelegation = errors.New("delegation")

// samples returns a Right and a Left IOResult used as inputs for the delegation tests.
func samples() []IOResult[int] {
	return []IOResult[int]{Of(21), Left[int](errDelegation)}
}

// assertSame runs both computations and checks that they produce the same Result.
func assertSame[E, A any](t *testing.T, expected, actual ioeither.IOEither[E, A]) {
	t.Helper()
	assert.Equal(t, expected(), actual())
}

func TestDelegation_Constructors(t *testing.T) {
	t.Run("Left, Right, Of, MonadOf", func(t *testing.T) {
		assertSame(t, ioeither.Left[int](errDelegation), Left[int](errDelegation))
		assertSame(t, ioeither.Right[error](1), Right(1))
		assertSame(t, ioeither.Of[error](1), Of(1))
		assertSame(t, ioeither.MonadOf[error](1), MonadOf(1))
	})

	t.Run("LeftIO, RightIO, FromIO, FromLazy", func(t *testing.T) {
		assertSame(t, ioeither.LeftIO[int](io.Of(errDelegation)), LeftIO[int](io.Of(errDelegation)))
		assertSame(t, ioeither.RightIO[error](io.Of(1)), RightIO(io.Of(1)))
		assertSame(t, ioeither.FromIO[error](io.Of(1)), FromIO(io.Of(1)))
		assertSame(t, ioeither.FromLazy[error](io.Of(1)), FromLazy(io.Of(1)))
	})

	t.Run("FromEither, FromResult, FromEitherI, FromResultI", func(t *testing.T) {
		for _, r := range []Result[int]{result.Of(1), result.Left[int](errDelegation)} {
			assertSame(t, ioeither.FromEither(r), FromEither(r))
			assertSame(t, ioeither.FromEither(r), FromResult(r))
		}
		assertSame(t, ioeither.FromEither(result.Of(1)), FromEitherI(1, nil))
		assertSame(t, ioeither.FromEither(result.Left[int](errDelegation)), FromResultI(1, errDelegation))
	})

	t.Run("FromOption, FromIOOption", func(t *testing.T) {
		onNone := F.Constant(errDelegation)
		for _, o := range []O.Option[int]{O.Of(1), O.None[int]()} {
			assertSame(t, ioeither.FromOption[int](onNone)(o), FromOption[int](onNone)(o))
			assertSame(t, ioeither.FromIOOption[int](onNone)(io.Of(o)), FromIOOption[int](onNone)(io.Of(o)))
		}
	})

	t.Run("TryCatch, TryCatchError", func(t *testing.T) {
		ok := func() (int, error) { return 1, nil }
		ko := func() (int, error) { return 0, errDelegation }
		for _, f := range []func() (int, error){ok, ko} {
			assertSame(t, ioeither.TryCatch(f, F.Identity[error]), TryCatch(f, F.Identity[error]))
			assertSame(t, ioeither.TryCatchError(f), TryCatchError(f))
		}
	})
}

func TestDelegation_Functor(t *testing.T) {
	for _, s := range samples() {
		assertSame(t, ioeither.MonadMap(s, utils.Double), MonadMap(s, utils.Double))
		assertSame(t, ioeither.Map[error](utils.Double)(s), Map(utils.Double)(s))
		assertSame(t, ioeither.MonadMapTo(s, "x"), MonadMapTo(s, "x"))
		assertSame(t, ioeither.MapTo[error, int]("x")(s), MapTo[int]("x")(s))
		assertSame(t, ioeither.MonadMapLeft(s, error.Error), MonadMapLeft(s, error.Error))
		assertSame(t, ioeither.MonadBiMap(s, error.Error, strconv.Itoa), MonadBiMap(s, error.Error, strconv.Itoa))
		assertSame(t, ioeither.BiMap(error.Error, strconv.Itoa)(s), BiMap(error.Error, strconv.Itoa)(s))
		assertSame(t, ioeither.MapLeft[int](error.Error)(s), MapLeft[int](error.Error)(s))
		assertSame(t, ioeither.Swap(s), Swap(s))
		assert.Equal(t, ioeither.ToIOOption(s)(), ToIOOption(s)())
	}
}

func TestDelegation_Chain(t *testing.T) {
	k := F.Flow2(utils.Double, Of[int])
	kl := F.Flow3(error.Error, result.Eitherize1(strconv.Atoi), FromResult[int])
	ek := F.Flow2(N.Add(1), result.Of[int])
	iok := F.Flow2(N.Add(2), io.Of[int])
	ok := F.Flow2(N.Add(3), O.Of[int])
	onNone := F.Constant(errDelegation)
	for _, s := range samples() {
		assertSame(t, ioeither.MonadChain(s, k), MonadChain(s, k))
		assertSame(t, ioeither.Chain(k)(s), Chain(k)(s))
		assertSame(t, ioeither.MonadChainFirst(s, k), MonadChainFirst(s, k))
		assertSame(t, ioeither.ChainFirst(k)(s), ChainFirst(k)(s))
		assertSame(t, ioeither.MonadTap(s, k), MonadTap(s, k))
		assertSame(t, ioeither.Tap(k)(s), Tap(k)(s))
		assertSame(t, ioeither.MonadChainEitherK(s, ek), MonadChainEitherK(s, ek))
		assertSame(t, ioeither.MonadChainEitherK(s, ek), MonadChainResultK(s, ek))
		assertSame(t, ioeither.ChainEitherK(ek)(s), ChainEitherK(ek)(s))
		assertSame(t, ioeither.ChainEitherK(ek)(s), ChainResultK(ek)(s))
		assertSame(t, ioeither.MonadChainFirstEitherK(s, ek), MonadChainFirstEitherK(s, ek))
		assertSame(t, ioeither.MonadChainFirstEitherK(s, ek), MonadChainFirstResultK(s, ek))
		assertSame(t, ioeither.MonadTapEitherK(s, ek), MonadTapEitherK(s, ek))
		assertSame(t, ioeither.MonadTapEitherK(s, ek), MonadTapResultK(s, ek))
		assertSame(t, ioeither.ChainFirstEitherK(ek)(s), ChainFirstEitherK(ek)(s))
		assertSame(t, ioeither.ChainFirstEitherK(ek)(s), ChainFirstResultK(ek)(s))
		assertSame(t, ioeither.TapEitherK(ek)(s), TapEitherK(ek)(s))
		assertSame(t, ioeither.TapEitherK(ek)(s), TapResultK(ek)(s))
		assertSame(t, ioeither.MonadChainIOK(s, iok), MonadChainIOK(s, iok))
		assertSame(t, ioeither.ChainIOK[error](iok)(s), ChainIOK(iok)(s))
		assertSame(t, ioeither.ChainLazyK[error](iok)(s), ChainLazyK(iok)(s))
		assertSame(t, ioeither.MonadChainFirstIOK(s, iok), MonadChainFirstIOK(s, iok))
		assertSame(t, ioeither.MonadTapIOK(s, iok), MonadTapIOK(s, iok))
		assertSame(t, ioeither.ChainFirstIOK[error](iok)(s), ChainFirstIOK(iok)(s))
		assertSame(t, ioeither.TapIOK[error](iok)(s), TapIOK(iok)(s))
		assertSame(t, ioeither.ChainOptionK[int, int](onNone)(ok)(s), ChainOptionK[int, int](onNone)(ok)(s))
		assertSame(t, ioeither.MonadChainTo(s, Of("b")), MonadChainTo(s, Of("b")))
		assertSame(t, ioeither.ChainTo[int](Of("b"))(s), ChainTo[int](Of("b"))(s))
		assertSame(t, ioeither.Flatten(Of(s)), Flatten(Of(s)))
		assertSame(t, ioeither.MonadChainLeft(s, kl), MonadChainLeft(s, kl))
		assertSame(t, ioeither.ChainLeft(kl)(s), ChainLeft(kl)(s))
		assertSame(t, ioeither.MonadChainFirstLeft(s, kl), MonadChainFirstLeft(s, kl))
		assertSame(t, ioeither.MonadTapLeft(s, kl), MonadTapLeft(s, kl))
		assertSame(t, ioeither.ChainFirstLeft[int](kl)(s), ChainFirstLeft[int](kl)(s))
		assertSame(t, ioeither.TapLeft[int](kl)(s), TapLeft[int](kl)(s))
		assertSame(t, ioeither.OrElse(kl)(s), OrElse(kl)(s))
		assertSame(t, ioeither.MonadAlt(s, F.Constant(Of(0))), MonadAlt(s, F.Constant(Of(0))))
		assertSame(t, ioeither.Alt(F.Constant(Of(0)))(s), Alt(F.Constant(Of(0)))(s))
	}
}

func TestDelegation_ChainI(t *testing.T) {
	ok := func(a int) func() (string, error) {
		return func() (string, error) { return strconv.Itoa(a), nil }
	}
	ko := func(int) func() (string, error) {
		return func() (string, error) { return "", errDelegation }
	}
	for _, s := range samples() {
		for _, f := range []func(int) func() (string, error){ok, ko} {
			expected := ioeither.Chain(F.Flow2(f, TryCatchError[string]))(s)
			assertSame(t, expected, MonadChainI(s, f))
			assertSame(t, expected, ChainI(f)(s))
		}
	}
}

func TestDelegation_Apply(t *testing.T) {
	fabs := []IOResult[func(int) int]{Of(utils.Double), Left[func(int) int](errDelegation)}
	for _, fab := range fabs {
		for _, s := range samples() {
			assertSame(t, ioeither.MonadAp(fab, s), MonadAp(fab, s))
			assertSame(t, ioeither.Ap[int](s)(fab), Ap[int](s)(fab))
			assertSame(t, ioeither.MonadApPar(fab, s), MonadApPar(fab, s))
			assertSame(t, ioeither.ApPar[int](s)(fab), ApPar[int](s)(fab))
			assertSame(t, ioeither.MonadApSeq(fab, s), MonadApSeq(fab, s))
			assertSame(t, ioeither.ApSeq[int](s)(fab), ApSeq[int](s)(fab))
			assertSame(t, ioeither.MonadApFirst(s, fab), MonadApFirst(s, fab))
			assertSame(t, ioeither.ApFirst[int](fab)(s), ApFirst[int](fab)(s))
			assertSame(t, ioeither.MonadApSecond(fab, s), MonadApSecond(fab, s))
			assertSame(t, ioeither.ApSecond[func(int) int](s)(fab), ApSecond[func(int) int](s)(fab))
		}
		assertSame(t, ioeither.MonadFlap(fab, 3), MonadFlap(fab, 3))
		assertSame(t, ioeither.Flap[error, int](3)(fab), Flap[int](3)(fab))
	}
}

func TestDelegation_Fold(t *testing.T) {
	onLeft := F.Flow2(error.Error, io.Of[string])
	onRight := F.Flow2(strconv.Itoa, io.Of[string])
	for _, s := range samples() {
		assert.Equal(t, ioeither.Fold(onLeft, onRight)(s)(), Fold(onLeft, onRight)(s)())
		assert.Equal(t, ioeither.MonadFold(s, onLeft, onRight)(), MonadFold(s, onLeft, onRight)())
		assert.Equal(t, ioeither.GetOrElse(F.Constant1[error](io.Of(0)))(s)(), GetOrElse(F.Constant1[error](io.Of(0)))(s)())
		assert.Equal(t, ioeither.GetOrElseOf(F.Constant1[error](0))(s)(), GetOrElseOf(F.Constant1[error](0))(s)())
	}
}

func TestDelegation_Bind(t *testing.T) {
	setter := F.Curry2(func(b int, a int) int { return a + b })
	k := F.Flow2(utils.Double, Of[int])
	for _, s := range samples() {
		assertSame(t, ioeither.Bind(setter, k)(s), Bind(setter, k)(s))
		assertSame(t, ioeither.Let[error](setter, utils.Double)(s), Let(setter, utils.Double)(s))
		assertSame(t, ioeither.LetTo[error](setter, 5)(s), LetTo(setter, 5)(s))
		assertSame(t, ioeither.BindTo[error](utils.Double)(s), BindTo(utils.Double)(s))
		assertSame(t, ioeither.ApS(setter, s)(Of(1)), ApS(setter, s)(Of(1)))
	}
	assertSame(t, ioeither.Do[error](1), Do(1))
}

func TestDelegation_Traverse(t *testing.T) {
	k := func(a int) IOResult[int] {
		return F.Ternary(N.MoreThan(2), F.Constant1[int](Left[int](errDelegation)), Of[int])(a)
	}
	ki := func(i, a int) IOResult[int] { return k(a + i) }
	kr := func(_ string, a int) IOResult[int] { return k(a) }
	for _, as := range [][]int{nil, {1, 2}, {1, 2, 3}} {
		assertSame(t, ioeither.TraverseArray(k)(as), TraverseArray(k)(as))
		assertSame(t, ioeither.TraverseArraySeq(k)(as), TraverseArraySeq(k)(as))
		assertSame(t, ioeither.TraverseArrayPar(k)(as), TraverseArrayPar(k)(as))
		assertSame(t, ioeither.TraverseArrayWithIndex(ki)(as), TraverseArrayWithIndex(ki)(as))
		assertSame(t, ioeither.TraverseArrayWithIndexSeq(ki)(as), TraverseArrayWithIndexSeq(ki)(as))
		assertSame(t, ioeither.TraverseArrayWithIndexPar(ki)(as), TraverseArrayWithIndexPar(ki)(as))
		ios := TraverseArray(F.Flow2(Of[int], Of[IOResult[int]]))(as)()
		F.Pipe1(ios, result.Fold(
			func(e error) []IOResult[int] { t.Fatal(e); return nil },
			func(ms []IOResult[int]) []IOResult[int] {
				assertSame(t, ioeither.SequenceArray(ms), SequenceArray(ms))
				assertSame(t, ioeither.SequenceArraySeq(ms), SequenceArraySeq(ms))
				assertSame(t, ioeither.SequenceArrayPar(ms), SequenceArrayPar(ms))
				return ms
			},
		))
	}
	for _, m := range []map[string]int{nil, {"a": 1}, {"a": 1, "b": 3}} {
		assertSame(t, ioeither.TraverseRecord[string](k)(m), TraverseRecord[string](k)(m))
		assertSame(t, ioeither.TraverseRecordSeq[string](k)(m), TraverseRecordSeq[string](k)(m))
		assertSame(t, ioeither.TraverseRecordPar[string](k)(m), TraverseRecordPar[string](k)(m))
		assertSame(t, ioeither.TraverseRecordWithIndex(kr)(m), TraverseRecordWithIndex(kr)(m))
		assertSame(t, ioeither.TraverseRecordWithIndexSeq(kr)(m), TraverseRecordWithIndexSeq(kr)(m))
		assertSame(t, ioeither.TraverseRecordWithIndexPar(kr)(m), TraverseRecordWithIndexPar(kr)(m))
		ms := map[string]IOResult[int]{}
		for key, v := range m {
			ms[key] = k(v)
		}
		assertSame(t, ioeither.SequenceRecord(ms), SequenceRecord(ms))
		assertSame(t, ioeither.SequenceRecordSeq(ms), SequenceRecordSeq(ms))
		assertSame(t, ioeither.SequenceRecordPar(ms), SequenceRecordPar(ms))
	}
}

func TestDelegation_Instances(t *testing.T) {
	t.Run("Eq and FromStrictEquals", func(t *testing.T) {
		eqe := ioeither.FromStrictEquals[error, int]()
		eqr := FromStrictEquals[int]()
		eqc := Eq(result.FromStrictEquals[int]())
		for _, x := range samples() {
			for _, y := range samples() {
				assert.Equal(t, eqe.Equals(x, y), eqr.Equals(x, y))
				assert.Equal(t, eqe.Equals(x, y), eqc.Equals(x, y))
			}
		}
	})

	t.Run("Pointed, Functor, Monad", func(t *testing.T) {
		assertSame(t, ioeither.Pointed[error, int]().Of(1), Pointed[int]().Of(1))
		for _, s := range samples() {
			assertSame(t, ioeither.Functor[error, int, int]().Map(utils.Double)(s), Functor[int, int]().Map(utils.Double)(s))
			m := Monad[int, int]()
			me := ioeither.Monad[error, int, int]()
			assertSame(t, me.Of(1), m.Of(1))
			assertSame(t, me.Map(utils.Double)(s), m.Map(utils.Double)(s))
			assertSame(t, me.Chain(F.Flow2(utils.Double, Of[int]))(s), m.Chain(F.Flow2(utils.Double, Of[int]))(s))
			assertSame(t, me.Ap(s)(Of(utils.Double)), m.Ap(s)(Of(utils.Double)))
		}
	})

	t.Run("Monoids and Semigroup", func(t *testing.T) {
		for _, x := range samples() {
			for _, y := range samples() {
				assertSame(t, ioeither.ApplicativeMonoid[error](N.MonoidSum[int]()).Concat(x, y), ApplicativeMonoid(N.MonoidSum[int]()).Concat(x, y))
				assertSame(t, ioeither.ApplicativeMonoidSeq[error](N.MonoidSum[int]()).Concat(x, y), ApplicativeMonoidSeq(N.MonoidSum[int]()).Concat(x, y))
				assertSame(t, ioeither.ApplicativeMonoidPar[error](N.MonoidSum[int]()).Concat(x, y), ApplicativeMonoidPar(N.MonoidSum[int]()).Concat(x, y))
				assertSame(t, ioeither.AltSemigroup[error, int]().Concat(x, y), AltSemigroup[int]().Concat(x, y))
			}
		}
		assertSame(t, ioeither.ApplicativeMonoid[error](N.MonoidSum[int]()).Empty(), ApplicativeMonoid(N.MonoidSum[int]()).Empty())
	})
}
