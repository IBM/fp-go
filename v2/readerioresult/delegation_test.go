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

package readerioresult

import (
	"context"
	"errors"
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/common"
	"github.com/IBM/fp-go/v2/internal/utils"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioresult"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readerio"
	RIOE "github.com/IBM/fp-go/v2/readerioeither"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

type delEnv struct{ Base int }

var (
	errDel = errors.New("delegation")
	envDel = delEnv{Base: 10}
)

// delSamples returns a Right, an environment dependent Right and a Left computation.
func delSamples() []ReaderIOResult[delEnv, int] {
	return []ReaderIOResult[delEnv, int]{
		Of[delEnv](21),
		Asks(func(e delEnv) int { return e.Base }),
		Left[delEnv, int](errDel),
	}
}

// assertSameRIOE runs both computations with envDel and checks that they produce the same Either.
func assertSameRIOE[E, A any](t *testing.T, expected, actual RIOE.ReaderIOEither[delEnv, E, A]) {
	t.Helper()
	assert.Equal(t, expected(envDel)(), actual(envDel)())
}

func TestDelegation_Constructors(t *testing.T) {
	t.Run("Of, Right, Left, ThrowError, Ask, Asks", func(t *testing.T) {
		assertSameRIOE(t, RIOE.Of[delEnv, error](1), Of[delEnv](1))
		assertSameRIOE(t, RIOE.Right[delEnv, error](1), Right[delEnv](1))
		assertSameRIOE(t, RIOE.Left[delEnv, int](errDel), Left[delEnv, int](errDel))
		assertSameRIOE(t, RIOE.ThrowError[delEnv, int](errDel), ThrowError[delEnv, int](errDel))
		assertSameRIOE(t, RIOE.Ask[delEnv, error](), Ask[delEnv]())
		assertSameRIOE(t, RIOE.Ask[delEnv, error](), Identity[delEnv]())
		base := func(e delEnv) int { return e.Base }
		assertSameRIOE(t, RIOE.Asks[error](base), Asks(base))
	})

	t.Run("From IO, Reader, Either, ReaderEither", func(t *testing.T) {
		base := reader.Reader[delEnv, int](func(e delEnv) int { return e.Base })
		assertSameRIOE(t, RIOE.FromIO[delEnv, error](io.Of(1)), FromIO[delEnv](io.Of(1)))
		assertSameRIOE(t, RIOE.RightIO[delEnv, error](io.Of(1)), RightIO[delEnv](io.Of(1)))
		assertSameRIOE(t, RIOE.LeftIO[delEnv, int](io.Of(errDel)), LeftIO[delEnv, int](io.Of(errDel)))
		assertSameRIOE(t, RIOE.FromLazy[delEnv, error](io.Of(1)), FromLazy[delEnv](io.Of(1)))
		assertSameRIOE(t, RIOE.FromReader[error](base), FromReader(base))
		assertSameRIOE(t, RIOE.RightReader[error](base), RightReader(base))
		assertSameRIOE(t, RIOE.LeftReader[int](reader.Of[delEnv](errDel)), LeftReader[int](reader.Of[delEnv](errDel)))
		assertSameRIOE(t, RIOE.FromReaderIO[error](readerio.Of[delEnv](1)), FromReaderIO(readerio.Of[delEnv](1)))
		assertSameRIOE(t, RIOE.RightReaderIO[error](readerio.Of[delEnv](1)), RightReaderIO(readerio.Of[delEnv](1)))
		assertSameRIOE(t, RIOE.LeftReaderIO[int](readerio.Of[delEnv](errDel)), LeftReaderIO[int](readerio.Of[delEnv](errDel)))
		for _, r := range []Result[int]{result.Of(1), result.Left[int](errDel)} {
			assertSameRIOE(t, RIOE.FromEither[delEnv](r), FromEither[delEnv](r))
			assertSameRIOE(t, RIOE.FromEither[delEnv](r), FromResult[delEnv](r))
			assertSameRIOE(t, RIOE.FromIOEither[delEnv](ioresult.FromResult(r)), FromIOEither[delEnv](ioresult.FromResult(r)))
			assertSameRIOE(t, RIOE.FromIOEither[delEnv](ioresult.FromResult(r)), FromIOResult[delEnv](ioresult.FromResult(r)))
			re := F.Constant1[delEnv](r)
			assertSameRIOE(t, RIOE.FromReaderEither(re), FromReaderEither(re))
			assertSameRIOE(t, RIOE.FromReaderEither(re), FromReaderResult(re))
		}
	})

	t.Run("FromOption, FromPredicate, TryCatch", func(t *testing.T) {
		onNone := F.Constant(errDel)
		for _, o := range []Option[int]{O.Of(1), O.None[int]()} {
			assertSameRIOE(t, RIOE.FromOption[delEnv, int](onNone)(o), FromOption[delEnv, int](onNone)(o))
			ro := F.Constant1[delEnv](o)
			assertSameRIOE(t, RIOE.FromReaderOption[delEnv, int](onNone)(ro), FromReaderOption[delEnv, int](onNone)(ro))
		}
		pred := RIOE.FromPredicate[delEnv](N.MoreThan(0), F.Constant1[int](errDel))
		for _, i := range []int{-1, 1} {
			assertSameRIOE(t, pred(i), FromPredicate[delEnv](N.MoreThan(0), F.Constant1[int](errDel))(i))
		}
		ok := func(delEnv) func() (int, error) { return func() (int, error) { return 1, nil } }
		ko := func(delEnv) func() (int, error) { return func() (int, error) { return 0, errDel } }
		for _, f := range []func(delEnv) func() (int, error){ok, ko} {
			assertSameRIOE(t, RIOE.TryCatch(f, F.Identity[error]), TryCatch(f, F.Identity[error]))
		}
	})
}

func TestDelegation_Functor(t *testing.T) {
	for _, s := range delSamples() {
		assertSameRIOE(t, RIOE.MonadMap(s, utils.Double), MonadMap(s, utils.Double))
		assertSameRIOE(t, RIOE.Map[delEnv, error](utils.Double)(s), Map[delEnv](utils.Double)(s))
		assertSameRIOE(t, RIOE.MonadMapTo(s, "x"), MonadMapTo(s, "x"))
		assertSameRIOE(t, RIOE.MapTo[delEnv, error, int]("x")(s), MapTo[delEnv, int]("x")(s))
		assertSameRIOE(t, RIOE.MonadMapLeft(s, error.Error), MonadMapLeft(s, error.Error))
		assertSameRIOE(t, RIOE.MapLeft[delEnv, int](error.Error)(s), MapLeft[delEnv, int](error.Error)(s))
		assertSameRIOE(t, RIOE.MonadBiMap(s, error.Error, strconv.Itoa), MonadBiMap(s, error.Error, strconv.Itoa))
		assertSameRIOE(t, RIOE.BiMap[delEnv](error.Error, strconv.Itoa)(s), BiMap[delEnv](error.Error, strconv.Itoa)(s))
		assertSameRIOE(t, RIOE.Swap(s), Swap(s))
		fab := Of[delEnv](utils.Double)
		assertSameRIOE(t, RIOE.MonadFlap(fab, 3), MonadFlap(fab, 3))
		assertSameRIOE(t, RIOE.Flap[delEnv, error, int](3)(fab), Flap[delEnv, int](3)(fab))
	}
}

func TestDelegation_Chain(t *testing.T) {
	k := func(a int) ReaderIOResult[delEnv, int] { return Asks(func(e delEnv) int { return a + e.Base }) }
	ek := F.Flow2(N.Add(1), result.Of[int])
	iok := F.Flow2(N.Add(2), io.Of[int])
	ioek := F.Flow2(N.Add(3), ioresult.Of[int])
	rk := func(a int) reader.Reader[delEnv, int] { return func(e delEnv) int { return a * e.Base } }
	riok := F.Flow2(rk, readerio.FromReader[delEnv, int])
	rek := func(a int) ReaderResult[delEnv, int] {
		return func(e delEnv) Result[int] { return result.Of(a - e.Base) }
	}
	ok := F.Flow2(N.Add(4), O.Of[int])
	rok := F.Flow2(ok, reader.Of[delEnv, Option[int]])
	onNone := F.Constant(errDel)
	lk := F.Constant1[error](Of[delEnv](-1))
	for _, s := range delSamples() {
		assertSameRIOE(t, RIOE.MonadChain(s, k), MonadChain(s, k))
		assertSameRIOE(t, RIOE.Chain(k)(s), Chain(k)(s))
		assertSameRIOE(t, RIOE.MonadChainFirst(s, k), MonadChainFirst(s, k))
		assertSameRIOE(t, RIOE.ChainFirst(k)(s), ChainFirst(k)(s))
		assertSameRIOE(t, RIOE.MonadTap(s, k), MonadTap(s, k))
		assertSameRIOE(t, RIOE.Tap(k)(s), Tap(k)(s))
		assertSameRIOE(t, RIOE.Flatten(Of[delEnv](s)), Flatten(Of[delEnv](s)))

		assertSameRIOE(t, RIOE.MonadChainEitherK(s, ek), MonadChainEitherK(s, ek))
		assertSameRIOE(t, RIOE.MonadChainEitherK(s, ek), MonadChainResultK(s, ek))
		assertSameRIOE(t, RIOE.ChainEitherK[delEnv](ek)(s), ChainEitherK[delEnv](ek)(s))
		assertSameRIOE(t, RIOE.ChainEitherK[delEnv](ek)(s), ChainResultK[delEnv](ek)(s))
		assertSameRIOE(t, RIOE.ChainFirstEitherK[delEnv](ek)(s), ChainFirstEitherK[delEnv](ek)(s))
		assertSameRIOE(t, RIOE.ChainFirstEitherK[delEnv](ek)(s), ChainFirstResultK[delEnv](ek)(s))
		assertSameRIOE(t, RIOE.TapEitherK[delEnv](ek)(s), TapResultK[delEnv](ek)(s))

		assertSameRIOE(t, RIOE.MonadChainIOK(s, iok), MonadChainIOK(s, iok))
		assertSameRIOE(t, RIOE.ChainIOK[delEnv, error](iok)(s), ChainIOK[delEnv](iok)(s))
		assertSameRIOE(t, RIOE.ChainFirstIOK[delEnv, error](iok)(s), ChainFirstIOK[delEnv](iok)(s))
		assertSameRIOE(t, RIOE.TapIOK[delEnv, error](iok)(s), TapIOK[delEnv](iok)(s))

		assertSameRIOE(t, RIOE.MonadChainIOEitherK(s, ioek), MonadChainIOResultK(s, ioek))
		assertSameRIOE(t, RIOE.ChainIOEitherK[delEnv](ioek)(s), ChainIOResultK[delEnv](ioek)(s))
		assertSameRIOE(t, RIOE.ChainFirstIOEitherK[delEnv](ioek)(s), ChainFirstIOResultK[delEnv](ioek)(s))
		assertSameRIOE(t, RIOE.TapIOEitherK[delEnv](ioek)(s), TapIOResultK[delEnv](ioek)(s))

		assertSameRIOE(t, RIOE.MonadChainReaderK(s, rk), MonadChainReaderK(s, rk))
		assertSameRIOE(t, RIOE.ChainReaderK[error](rk)(s), ChainReaderK(rk)(s))
		assertSameRIOE(t, RIOE.ChainFirstReaderK[error](rk)(s), ChainFirstReaderK(rk)(s))
		assertSameRIOE(t, RIOE.ChainReaderIOK[error](riok)(s), ChainReaderIOK(riok)(s))
		assertSameRIOE(t, RIOE.ChainFirstReaderIOK[error](riok)(s), ChainFirstReaderIOK(riok)(s))
		assertSameRIOE(t, RIOE.ChainReaderEitherK(rek)(s), ChainReaderResultK(rek)(s))
		assertSameRIOE(t, RIOE.ChainFirstReaderEitherK(rek)(s), ChainFirstReaderResultK(rek)(s))

		assertSameRIOE(t, RIOE.ChainOptionK[delEnv, int, int](onNone)(ok)(s), ChainOptionK[delEnv, int, int](onNone)(ok)(s))
		assertSameRIOE(t, RIOE.ChainReaderOptionK[delEnv, int, int](onNone)(rok)(s), ChainReaderOptionK[delEnv, int, int](onNone)(rok)(s))
		assertSameRIOE(t, RIOE.ChainFirstReaderOptionK[delEnv, int, int](onNone)(rok)(s), ChainFirstReaderOptionK[delEnv, int, int](onNone)(rok)(s))

		assertSameRIOE(t, RIOE.MonadChainLeft(s, lk), MonadChainLeft(s, lk))
		assertSameRIOE(t, RIOE.ChainLeft(lk)(s), ChainLeft(lk)(s))
		assertSameRIOE(t, RIOE.ChainFirstLeft[int](lk)(s), ChainFirstLeft[int](lk)(s))
		assertSameRIOE(t, RIOE.OrElse(lk)(s), OrElse(lk)(s))
		assertSameRIOE(t, RIOE.MonadAlt(s, F.Constant(Of[delEnv](-2))), MonadAlt(s, F.Constant(Of[delEnv](-2))))
		assertSameRIOE(t, RIOE.Alt(F.Constant(Of[delEnv](-2)))(s), Alt(F.Constant(Of[delEnv](-2)))(s))
	}
}

func TestDelegation_Apply(t *testing.T) {
	fabs := []ReaderIOResult[delEnv, func(int) int]{Of[delEnv](utils.Double), Left[delEnv, func(int) int](errDel)}
	for _, fab := range fabs {
		for _, s := range delSamples() {
			assertSameRIOE(t, RIOE.MonadAp(fab, s), MonadAp(fab, s))
			assertSameRIOE(t, RIOE.MonadApSeq(fab, s), MonadApSeq(fab, s))
			assertSameRIOE(t, RIOE.MonadApPar(fab, s), MonadApPar(fab, s))
			assertSameRIOE(t, RIOE.Ap[int](s)(fab), Ap[int](s)(fab))
		}
	}
}

func TestDelegation_Fold(t *testing.T) {
	onLeft := F.Constant1[error](readerio.Of[delEnv]("left"))
	onRight := F.Flow2(strconv.Itoa, readerio.Of[delEnv, string])
	for _, s := range delSamples() {
		assert.Equal(t, RIOE.Fold(onLeft, onRight)(s)(envDel)(), Fold(onLeft, onRight)(s)(envDel)())
		def := F.Constant1[error](readerio.Of[delEnv](-1))
		assert.Equal(t, RIOE.GetOrElse(def)(s)(envDel)(), GetOrElse(def)(s)(envDel)())
	}
}

func TestDelegation_Array(t *testing.T) {
	k := func(a int) ReaderIOResult[delEnv, int] { return Asks(func(e delEnv) int { return a + e.Base }) }
	add := N.MonoidSum[int]().Concat
	for _, as := range [][]int{{}, {1, 2, 3}} {
		assertSameRIOE(t, RIOE.MonadTraverseReduceArray(as, k, add, 0), MonadTraverseReduceArray(as, k, add, 0))
		assertSameRIOE(t, RIOE.TraverseReduceArray(k, add, 0)(as), TraverseReduceArray(k, add, 0)(as))
		assertSameRIOE(t, RIOE.MonadTraverseReduceArrayM(as, k, N.MonoidSum[int]()), MonadTraverseReduceArrayM(as, k, N.MonoidSum[int]()))
		assertSameRIOE(t, RIOE.TraverseReduceArrayM(k, N.MonoidSum[int]())(as), TraverseReduceArrayM(k, N.MonoidSum[int]())(as))
		assertSameRIOE(t, RIOE.TraverseArray(k)(as), TraverseArray(k)(as))
	}
	for _, mas := range [][]ReaderIOResult[delEnv, int]{{}, delSamples()[:2], delSamples()} {
		assertSameRIOE(t, RIOE.MonadReduceArray(mas, add, 0), MonadReduceArray(mas, add, 0))
		assertSameRIOE(t, RIOE.ReduceArray[delEnv, error, int](add, 0)(mas), ReduceArray[delEnv, int](add, 0)(mas))
		assertSameRIOE(t, RIOE.MonadReduceArrayM(mas, N.MonoidSum[int]()), MonadReduceArrayM(mas, N.MonoidSum[int]()))
		assertSameRIOE(t, RIOE.ReduceArrayM[delEnv, error](N.MonoidSum[int]())(mas), ReduceArrayM[delEnv](N.MonoidSum[int]())(mas))
		assertSameRIOE(t, RIOE.SequenceArray(mas), SequenceArray(mas))
	}
}

func TestDelegation_FilterAndLock(t *testing.T) {
	onFalse := F.Constant1[int](errDel)
	for _, s := range delSamples() {
		assertSameRIOE(t, RIOE.FilterOrElse[delEnv](N.MoreThan(20), onFalse)(s), FilterOrElse[delEnv](N.MoreThan(20), onFalse)(s))
	}

	t.Run("WithLock acquires before and releases after the computation", func(t *testing.T) {
		var log []string
		lock := func() context.CancelFunc {
			recordEffect(&log, "lock")
			return func() { recordEffect(&log, "unlock") }
		}
		body := func(e delEnv) IOResult[int] {
			return func() Result[int] {
				recordEffect(&log, "body")
				return result.Of(e.Base)
			}
		}
		locked := WithLock[delEnv, int](lock)(body)
		assert.Empty(t, log)
		assert.Equal(t, result.Of(10), locked(envDel)())
		assert.Equal(t, []string{"lock", "body", "unlock"}, log)
	})
}

func TestDelegation_Profunctor(t *testing.T) {
	f := func(e delEnv) int { return e.Base }
	src := Asks(func(i int) int { return i * 2 })
	assertSameRIOE(t, RIOE.ProMap[int, error](f, strconv.Itoa)(src), ProMap[int](f, strconv.Itoa)(src))
	assertSameRIOE(t, RIOE.ProMap[int, error](f, strconv.Itoa)(src), Promap[int](f, strconv.Itoa)(src))
	assertSameRIOE(t, RIOE.ContraMap[error, int](f)(src), ContraMap[int](f)(src))
	assertSameRIOE(t, RIOE.Local[error, int](f)(src), Local[int](f)(src))
}

func TestDelegation_Bind(t *testing.T) {
	type state struct{ A, B int }
	setB := func(b int) func(state) state { return func(s state) state { s.B = b; return s } }
	lensB := L.MakeLens(func(s state) int { return s.B }, func(s state, b int) state { s.B = b; return s })
	start := Of[delEnv](state{A: 1, B: 2})
	ioek := F.Flow2(func(s state) int { return s.A + 1 }, ioresult.Of[int])
	iok := F.Flow2(func(s state) int { return s.A + 2 }, io.Of[int])
	rk := func(s state) reader.Reader[delEnv, int] { return func(e delEnv) int { return s.A + e.Base } }
	riok := F.Flow2(rk, readerio.FromReader[delEnv, int])
	ek := func(s state) Result[int] { return result.Of(s.A + 3) }
	tk := N.Add(5)
	tioek := F.Flow2(tk, ioresult.Of[int])
	tiok := F.Flow2(tk, io.Of[int])
	trk := func(b int) reader.Reader[delEnv, int] { return func(e delEnv) int { return b * e.Base } }
	triok := F.Flow2(trk, readerio.FromReader[delEnv, int])

	t.Run("Bind variants", func(t *testing.T) {
		assertSameRIOE(t, RIOE.BindIOEitherK[delEnv](setB, ioek)(start), BindIOEitherK[delEnv](setB, ioek)(start))
		assertSameRIOE(t, RIOE.BindIOEitherK[delEnv](setB, ioek)(start), BindIOResultK[delEnv](setB, ioek)(start))
		assertSameRIOE(t, RIOE.BindIOK[delEnv, error](setB, iok)(start), BindIOK[delEnv](setB, iok)(start))
		assertSameRIOE(t, RIOE.BindReaderK[error](setB, rk)(start), BindReaderK(setB, rk)(start))
		assertSameRIOE(t, RIOE.BindReaderIOK[error](setB, riok)(start), BindReaderIOK(setB, riok)(start))
		assertSameRIOE(t, RIOE.BindEitherK[delEnv](setB, ek)(start), BindEitherK[delEnv](setB, ek)(start))
		assertSameRIOE(t, RIOE.BindEitherK[delEnv](setB, ek)(start), BindResultK[delEnv](setB, ek)(start))
		failing := F.Constant1[state](ioresult.Left[int](errDel))
		assertSameRIOE(t, RIOE.BindIOEitherK[delEnv](setB, failing)(start), BindIOResultK[delEnv](setB, failing)(start))
	})

	t.Run("BindL variants", func(t *testing.T) {
		assertSameRIOE(t, RIOE.BindIOEitherKL[delEnv](lensB, tioek)(start), BindIOEitherKL[delEnv](lensB, tioek)(start))
		assertSameRIOE(t, RIOE.BindIOEitherKL[delEnv](lensB, tioek)(start), BindIOResultKL[delEnv](lensB, tioek)(start))
		assertSameRIOE(t, RIOE.BindIOKL[delEnv, error](lensB, tiok)(start), BindIOKL[delEnv](lensB, tiok)(start))
		assertSameRIOE(t, RIOE.BindReaderKL[error](lensB, trk)(start), BindReaderKL(lensB, trk)(start))
		assertSameRIOE(t, RIOE.BindReaderIOKL[error](lensB, triok)(start), BindReaderIOKL(lensB, triok)(start))
	})

	t.Run("ApS variants", func(t *testing.T) {
		base := reader.Reader[delEnv, int](func(e delEnv) int { return e.Base })
		for _, r := range []Result[int]{result.Of(7), result.Left[int](errDel)} {
			ior := ioresult.FromResult(r)
			assertSameRIOE(t, RIOE.ApIOEitherS[delEnv](setB, ior)(start), ApIOEitherS[delEnv](setB, ior)(start))
			assertSameRIOE(t, RIOE.ApIOEitherS[delEnv](setB, ior)(start), ApIOResultS[delEnv](setB, ior)(start))
			assertSameRIOE(t, RIOE.ApEitherS[delEnv](setB, r)(start), ApEitherS[delEnv](setB, r)(start))
			assertSameRIOE(t, RIOE.ApEitherS[delEnv](setB, r)(start), ApResultS[delEnv](setB, r)(start))
			assertSameRIOE(t, RIOE.ApIOEitherSL[delEnv](lensB, ior)(start), ApIOEitherSL[delEnv](lensB, ior)(start))
			assertSameRIOE(t, RIOE.ApIOEitherSL[delEnv](lensB, ior)(start), ApIOResultSL[delEnv](lensB, ior)(start))
			assertSameRIOE(t, RIOE.ApEitherSL[delEnv](lensB, r)(start), ApEitherSL[delEnv](lensB, r)(start))
			assertSameRIOE(t, RIOE.ApEitherSL[delEnv](lensB, r)(start), ApResultSL[delEnv](lensB, r)(start))
		}
		assertSameRIOE(t, RIOE.ApIOS[delEnv, error](setB, io.Of(7))(start), ApIOS[delEnv](setB, io.Of(7))(start))
		assertSameRIOE(t, RIOE.ApReaderS[delEnv, error](setB, base)(start), ApReaderS(setB, base)(start))
		assertSameRIOE(t, RIOE.ApReaderIOS[delEnv, error](setB, readerio.FromReader(base))(start), ApReaderIOS(setB, readerio.FromReader(base))(start))
		assertSameRIOE(t, RIOE.ApIOSL[delEnv, error](lensB, io.Of(7))(start), ApIOSL[delEnv](lensB, io.Of(7))(start))
		assertSameRIOE(t, RIOE.ApReaderSL[delEnv, error](lensB, base)(start), ApReaderSL(lensB, base)(start))
		assertSameRIOE(t, RIOE.ApReaderIOSL[delEnv, error](lensB, readerio.FromReader(base))(start), ApReaderIOSL(lensB, readerio.FromReader(base))(start))
	})

	t.Run("Do, Bind, Let, LetTo, BindTo, ApS", func(t *testing.T) {
		k := func(s state) ReaderIOResult[delEnv, int] { return Of[delEnv](s.A * 10) }
		assertSameRIOE(t, RIOE.Do[delEnv, error](state{}), Do[delEnv](state{}))
		assertSameRIOE(t, RIOE.Bind(setB, k)(start), Bind(setB, k)(start))
		assertSameRIOE(t, RIOE.Let[delEnv, error](setB, func(s state) int { return s.A })(start), Let[delEnv](setB, func(s state) int { return s.A })(start))
		assertSameRIOE(t, RIOE.LetTo[delEnv, error](setB, 9)(start), LetTo[delEnv](setB, 9)(start))
		assertSameRIOE(t, RIOE.ApS(setB, Of[delEnv](4))(start), ApS(setB, Of[delEnv](4))(start))
		assertSameRIOE(t, RIOE.ApSL(lensB, Of[delEnv](4))(start), ApSL(lensB, Of[delEnv](4))(start))
		assertSameRIOE(t, RIOE.LetL[delEnv, error](lensB, N.Add(1))(start), LetL[delEnv](lensB, N.Add(1))(start))
		assertSameRIOE(t, RIOE.LetToL[delEnv, error](lensB, 3)(start), LetToL[delEnv](lensB, 3)(start))
		toState := func(a int) state { return state{A: a} }
		assertSameRIOE(t, RIOE.BindTo[delEnv, error](toState)(Of[delEnv](1)), BindTo[delEnv](toState)(Of[delEnv](1)))
	})
}
