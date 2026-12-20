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

package ioeither_test

import (
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	E "github.com/IBM/fp-go/v2/either"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/utils"
	"github.com/IBM/fp-go/v2/io"
	. "github.com/IBM/fp-go/v2/ioeither"
	IOET "github.com/IBM/fp-go/v2/ioeither/testing"
	"github.com/IBM/fp-go/v2/lazy"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

var (
	errA = errors.New("a")
	errB = errors.New("b")
)

// recorder records the order in which effects are executed.
type recorder struct {
	mu  sync.Mutex
	log []string
}

func (r *recorder) add(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.log = append(r.log, name)
}

func (r *recorder) entries() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.log...)
}

// right returns an IOEither that records name and succeeds with a.
func right[A any](r *recorder, name string, a A) IOEither[error, A] {
	return func() Either[error, A] {
		r.add(name)
		return E.Right[error](a)
	}
}

// left returns an IOEither that records name and fails with e.
func left[A any](r *recorder, name string, e error) IOEither[error, A] {
	return func() Either[error, A] {
		r.add(name)
		return E.Left[A](e)
	}
}

// effect returns an IO that records name and returns a.
func effect[A any](r *recorder, name string, a A) IO[A] {
	return func() A {
		r.add(name)
		return a
	}
}

func eqIOE[A comparable]() EQ.Eq[IOEither[error, A]] {
	return Eq(E.FromStrictEquals[error, A]())
}

func TestMonadLaws_Success(t *testing.T) {
	t.Run("monad laws hold via ioeither/testing", func(t *testing.T) {
		laws := IOET.AssertLaws(t,
			EQ.FromStrictEquals[error](),
			EQ.FromStrictEquals[int](),
			EQ.FromStrictEquals[string](),
			EQ.FromStrictEquals[bool](),
			strconv.Itoa,
			func(s string) bool { return len(s) > 1 },
		)
		for i := range 20 {
			assert.True(t, laws(i*7))
		}
	})

	t.Run("Map equals Chain composed with Of", func(t *testing.T) {
		eq := eqIOE[int]()
		for _, fa := range []IOEither[error, int]{Of[error](3), Left[int](errA)} {
			assert.True(t, eq.Equals(
				Map[error](utils.Double)(fa),
				Chain(F.Flow2(utils.Double, Of[error, int]))(fa),
			))
		}
	})

	t.Run("Ap consistent with Chain", func(t *testing.T) {
		eq := eqIOE[int]()
		fabs := []IOEither[error, func(int) int]{Of[error](utils.Double), Left[func(int) int](errA)}
		fas := []IOEither[error, int]{Of[error](5), Left[int](errB)}
		for _, fab := range fabs {
			for _, fa := range fas {
				viaChain := Chain(func(f func(int) int) IOEither[error, int] {
					return Map[error](f)(fa)
				})(fab)
				assert.True(t, eq.Equals(Ap[int](fa)(fab), viaChain))
				assert.True(t, eq.Equals(ApSeq[int](fa)(fab), viaChain))
				assert.True(t, eq.Equals(ApPar[int](fa)(fab), viaChain))
			}
		}
	})

	t.Run("left identity and right identity with Left values", func(t *testing.T) {
		eq := eqIOE[int]()
		f := func(n int) IOEither[error, int] {
			return F.Ternary(func(n int) bool { return n > 0 }, Of[error, int], F.Constant1[int](Left[int](errA)))(n)
		}
		assert.True(t, eq.Equals(Chain(f)(Of[error](1)), f(1)))
		assert.True(t, eq.Equals(Chain(f)(Of[error](-1)), f(-1)))
		assert.True(t, eq.Equals(Chain(Of[error, int])(Left[int](errB)), Left[int](errB)))
	})
}

func TestMonadMorphisms_Success(t *testing.T) {
	eq := eqIOE[int]()
	f := func(n int) IO[int] { return io.Of(n * 3) }

	t.Run("FromIO preserves Of", func(t *testing.T) {
		assert.True(t, eq.Equals(FromIO[error](io.Of(4)), Of[error](4)))
		assert.True(t, eq.Equals(RightIO[error](io.Of(4)), Of[error](4)))
		assert.True(t, eq.Equals(FromLazy[error](lazy.Of(4)), Of[error](4)))
	})

	t.Run("FromIO preserves Chain", func(t *testing.T) {
		m := io.Of(2)
		assert.True(t, eq.Equals(
			FromIO[error](io.Chain(f)(m)),
			Chain(F.Flow2(f, FromIO[error, int]))(FromIO[error](m)),
		))
		assert.True(t, eq.Equals(
			RightIO[error](io.Chain(f)(m)),
			Chain(F.Flow2(f, RightIO[error, int]))(RightIO[error](m)),
		))
	})

	t.Run("LeftIO lifts the error", func(t *testing.T) {
		assert.Equal(t, E.Left[int](errA), LeftIO[int](io.Of(errA))())
	})

	t.Run("FromEither and FromOption", func(t *testing.T) {
		assert.Equal(t, E.Right[error](1), FromEither(E.Right[error](1))())
		assert.Equal(t, E.Right[error](1), FromOption[int](lazy.Of(errA))(O.Some(1))())
		assert.Equal(t, E.Left[int](errA), FromOption[int](lazy.Of(errA))(O.None[int]())())
		assert.Equal(t, E.Left[int](errA), FromIOOption[int](lazy.Of(errA))(io.Of(O.None[int]()))())
		assert.Equal(t, O.Some(2), ToIOOption(Of[error](2))())
		assert.Equal(t, O.None[int](), ToIOOption(Left[int](errA))())
	})
}

func TestLaziness_Success(t *testing.T) {
	t.Run("no IO is executed at construction", func(t *testing.T) {
		var r recorder
		fa := right(&r, "fa", 1)
		fb := right(&r, "fb", 2)
		la := left[int](&r, "la", errA)
		k := func(n int) IOEither[error, int] { r.add("k"); return right(&r, "k-io", n) }
		kl := func(e error) IOEither[error, int] { r.add("kl"); return right(&r, "kl-io", 0) }

		ops := []IOEither[error, int]{
			Map[error](utils.Double)(fa),
			MonadMap(fa, utils.Double),
			Chain(k)(fa),
			MonadChain(fa, k),
			ChainFirst(k)(fa),
			MonadChainFirst(fa, k),
			ChainTo[int](fb)(fa),
			ChainIOK[error](F.Flow2(utils.Double, io.Of[int]))(fa),
			ChainFirstIOK[error](func(n int) IO[int] { return effect(&r, "fio", n) })(fa),
			Ap[int](fb)(Map[error](F.Curry2(utils.Sum))(fa)),
			ApSeq[int](fb)(Map[error](F.Curry2(utils.Sum))(fa)),
			ApPar[int](fb)(Map[error](F.Curry2(utils.Sum))(fa)),
			ApFirst[int](fb)(fa),
			ApSecond[int](fb)(fa),
			Alt(func() IOEither[error, int] { r.add("alt"); return fb })(la),
			OrElse(kl)(la),
			ChainLeft(kl)(la),
			ChainFirstLeft[int](kl)(la),
			TapLeft[int](kl)(la),
			Flatten(Map[error](F.Constant1[int](fb))(fa)),
			Defer(func() IOEither[error, int] { r.add("defer"); return fa }),
			Memoize(fa),
			Swap(Swap(fa)),
			Bracket(fa, k, func(int, Either[error, int]) IOEither[error, int] { r.add("release"); return fb }),
			WithResource[int](fa, F.Constant1[int](fb))(k),
			TryCatch(func() (int, error) { r.add("try"); return 1, nil }, F.Identity[error]),
			TryCatchError(func() (int, error) { r.add("try"); return 1, nil }),
		}
		folds := []IO[int]{
			Fold(F.Constant1[error](io.Of(0)), io.Of[int])(fa),
			GetOrElse(F.Constant1[error](io.Of(0)))(la),
			GetOrElseOf(F.Constant1[error](0))(la),
		}
		assert.Empty(t, r.entries())
		assert.Len(t, ops, 27)
		assert.Len(t, folds, 3)
	})
}

func TestEffectOrder_Success(t *testing.T) {
	t.Run("Chain runs the first IO then the continuation exactly once", func(t *testing.T) {
		var r recorder
		res := Chain(func(n int) IOEither[error, int] { return right(&r, "second", n+1) })(right(&r, "first", 1))()
		assert.Equal(t, E.Right[error](2), res)
		assert.Equal(t, []string{"first", "second"}, r.entries())
	})

	t.Run("ChainFirst runs both and keeps the original value", func(t *testing.T) {
		var r recorder
		res := ChainFirst(func(n int) IOEither[error, string] { return right(&r, "side", "x") })(right(&r, "main", 1))()
		assert.Equal(t, E.Right[error](1), res)
		assert.Equal(t, []string{"main", "side"}, r.entries())
		assert.Equal(t, res, Tap(func(n int) IOEither[error, string] { return Of[error]("x") })(Of[error](1))())
	})

	t.Run("ChainFirstIOK and ChainFirstEitherK keep the original value", func(t *testing.T) {
		var r recorder
		res := ChainFirstIOK[error](func(n int) IO[string] { return effect(&r, "io", "x") })(right(&r, "main", 1))()
		assert.Equal(t, E.Right[error](1), res)
		assert.Equal(t, []string{"main", "io"}, r.entries())
		assert.Equal(t, E.Right[error](1), ChainFirstEitherK(F.Constant1[int](E.Right[error]("x")))(Of[error](1))())
		assert.Equal(t, E.Left[int](errA), ChainFirstEitherK(F.Constant1[int](E.Left[string](errA)))(Of[error](1))())
	})

	t.Run("ApSeq runs the function IO before the value IO", func(t *testing.T) {
		var r recorder
		res := ApSeq[int](right(&r, "value", 2))(right(&r, "func", utils.Double))()
		assert.Equal(t, E.Right[error](4), res)
		assert.Equal(t, []string{"func", "value"}, r.entries())
	})

	t.Run("ApPar runs the value IO concurrently with the function IO", func(t *testing.T) {
		started := make(chan F.Void)
		value := func() Either[error, int] {
			close(started)
			return E.Right[error](2)
		}
		fn := func() Either[error, func(int) int] {
			select {
			case <-started:
				return E.Right[error](utils.Double)
			case <-time.After(5 * time.Second):
				return E.Left[func(int) int](errA)
			}
		}
		assert.Equal(t, E.Right[error](4), ApPar[int](value)(fn)())
	})

	t.Run("Ap runs both effects exactly once", func(t *testing.T) {
		var r recorder
		res := Ap[int](right(&r, "value", 2))(right(&r, "func", utils.Double))()
		assert.Equal(t, E.Right[error](4), res)
		assert.ElementsMatch(t, []string{"func", "value"}, r.entries())
	})

	t.Run("ApFirst and ApSecond select the right value", func(t *testing.T) {
		var r recorder
		assert.Equal(t, E.Right[error](1), ApFirst[int](right(&r, "b", 2))(right(&r, "a", 1))())
		assert.Equal(t, E.Right[error](2), ApSecond[int](right(&r, "b", 2))(right(&r, "a", 1))())
		assert.Equal(t, E.Right[error](1), MonadApFirst(Of[error](1), Of[error](2))())
		assert.Equal(t, E.Right[error](2), MonadApSecond(Of[error](1), Of[error](2))())
		assert.ElementsMatch(t, []string{"a", "b", "a", "b"}, r.entries())
	})

	t.Run("each run re-executes the effects", func(t *testing.T) {
		var r recorder
		m := Map[error](utils.Double)(right(&r, "fa", 1))
		m()
		m()
		assert.Equal(t, []string{"fa", "fa"}, r.entries())
	})

	t.Run("Memoize executes once", func(t *testing.T) {
		var r recorder
		m := Memoize(right(&r, "fa", 1))
		assert.Equal(t, m(), m())
		assert.Equal(t, []string{"fa"}, r.entries())
	})
}

func TestShortCircuit_Failure(t *testing.T) {
	t.Run("Chain does not run the continuation on Left", func(t *testing.T) {
		var r recorder
		res := Chain(func(n int) IOEither[error, int] { r.add("k"); return right(&r, "k-io", n) })(left[int](&r, "la", errA))()
		assert.Equal(t, E.Left[int](errA), res)
		assert.Equal(t, []string{"la"}, r.entries())
	})

	t.Run("ChainTo, ChainIOK and ChainEitherK do not run later IO on Left", func(t *testing.T) {
		var r recorder
		assert.Equal(t, E.Left[int](errA), ChainTo[int](right(&r, "fb", 2))(Left[int](errA))())
		assert.Equal(t, E.Left[int](errA), ChainToIO[error, int](effect(&r, "io", 2))(Left[int](errA))())
		assert.Equal(t, E.Left[int](errA), ChainIOK[error](func(n int) IO[int] { return effect(&r, "io", n) })(Left[int](errA))())
		assert.Equal(t, E.Left[int](errA), ChainFirstIOK[error](func(n int) IO[int] { return effect(&r, "io", n) })(Left[int](errA))())
		assert.Equal(t, E.Left[int](errA), ChainEitherK(func(n int) Either[error, int] { r.add("e"); return E.Right[error](n) })(Left[int](errA))())
		assert.Empty(t, r.entries())
	})

	t.Run("ChainFirst propagates the error of the side computation", func(t *testing.T) {
		assert.Equal(t, E.Left[int](errB), ChainFirst(F.Constant1[int](Left[string](errB)))(Of[error](1))())
	})

	t.Run("Ap evaluates both effects even if the function is Left", func(t *testing.T) {
		var r recorder
		res := ApSeq[int](right(&r, "value", 2))(left[func(int) int](&r, "func", errA))()
		assert.Equal(t, E.Left[int](errA), res)
		assert.Equal(t, []string{"func", "value"}, r.entries())
	})

	t.Run("Ap with both Left reports the error of the function", func(t *testing.T) {
		assert.Equal(t, E.Left[int](errA), ApSeq[int](Left[int](errB))(Left[func(int) int](errA))())
		assert.Equal(t, E.Left[int](errA), ApPar[int](Left[int](errB))(Left[func(int) int](errA))())
	})
}

func TestLeftOperations_Success(t *testing.T) {
	t.Run("ChainFirstLeft runs side effect and keeps the original error", func(t *testing.T) {
		var r recorder
		side := func(e error) IOEither[string, int] {
			r.add("side:" + e.Error())
			return Of[string](0)
		}
		assert.Equal(t, E.Left[int](errA), ChainFirstLeft[int](side)(Left[int](errA))())
		assert.Equal(t, E.Left[int](errA), MonadChainFirstLeft(Left[int](errA), side)())
		assert.Equal(t, E.Left[int](errA), TapLeft[int](side)(Left[int](errA))())
		assert.Equal(t, E.Left[int](errA), MonadTapLeft(Left[int](errA), side)())
		assert.Equal(t, []string{"side:a", "side:a", "side:a", "side:a"}, r.entries())
	})

	t.Run("ChainFirstLeft keeps the original error even if side effect fails", func(t *testing.T) {
		assert.Equal(t, E.Left[int](errA), ChainFirstLeft[int](F.Constant1[error](Left[int]("x")))(Left[int](errA))())
	})

	t.Run("ChainFirstLeft does not run on Right", func(t *testing.T) {
		var r recorder
		side := func(e error) IOEither[error, int] { r.add("side"); return Of[error](0) }
		assert.Equal(t, E.Right[error](1), ChainFirstLeft[int](side)(Of[error](1))())
		assert.Equal(t, E.Right[error](1), TapLeft[int](side)(Of[error](1))())
		assert.Empty(t, r.entries())
	})

	t.Run("OrElse and ChainLeft recover from Left and are lazy on Right", func(t *testing.T) {
		var r recorder
		rec := func(e error) IOEither[string, int] { r.add("rec"); return Of[string](42) }
		assert.Equal(t, E.Right[string](42), OrElse(rec)(Left[int](errA))())
		assert.Equal(t, E.Right[string](42), ChainLeft(rec)(Left[int](errA))())
		assert.Equal(t, E.Right[string](42), MonadChainLeft(Left[int](errA), rec)())
		assert.Equal(t, []string{"rec", "rec", "rec"}, r.entries())
		assert.Equal(t, E.Right[string](1), OrElse(rec)(Of[error](1))())
		assert.Equal(t, E.Right[string](1), ChainLeft(rec)(Of[error](1))())
		assert.Len(t, r.entries(), 3)
	})

	t.Run("Alt evaluates the alternative only on Left", func(t *testing.T) {
		var r recorder
		second := func() IOEither[error, int] { r.add("second"); return right(&r, "second-io", 2) }
		assert.Equal(t, E.Right[error](1), Alt(second)(Of[error](1))())
		assert.Empty(t, r.entries())
		assert.Equal(t, E.Right[error](2), Alt(second)(Left[int](errA))())
		assert.Equal(t, E.Right[error](2), MonadAlt(Left[int](errA), second)())
		assert.Equal(t, []string{"second", "second-io", "second", "second-io"}, r.entries())
		assert.Equal(t, E.Left[int](errB), Alt(lazy.Of(Left[int](errB)))(Left[int](errA))())
	})

	t.Run("MapLeft and BiMap transform the right side", func(t *testing.T) {
		assert.Equal(t, E.Left[int]("a"), MapLeft[int](error.Error)(Left[int](errA))())
		assert.Equal(t, E.Right[string](1), MapLeft[int](error.Error)(Of[error](1))())
		assert.Equal(t, E.Left[int]("a"), MonadMapLeft(Left[int](errA), error.Error)())
		assert.Equal(t, E.Right[string]("1"), BiMap(error.Error, strconv.Itoa)(Of[error](1))())
		assert.Equal(t, E.Left[string]("a"), MonadBiMap(Left[int](errA), error.Error, strconv.Itoa)())
	})
}

func TestFold_Success(t *testing.T) {
	onLeft := func(e error) IO[string] { return io.Of("left:" + e.Error()) }
	onRight := F.Flow2(strconv.Itoa, io.Of[string])

	t.Run("Fold hits the right branch", func(t *testing.T) {
		assert.Equal(t, "1", Fold(onLeft, onRight)(Of[error](1))())
		assert.Equal(t, "left:a", Fold(onLeft, onRight)(Left[int](errA))())
		assert.Equal(t, "1", MonadFold(Of[error](1), onLeft, onRight)())
		assert.Equal(t, "left:a", MonadFold(Left[int](errA), onLeft, onRight)())
	})

	t.Run("GetOrElse and GetOrElseOf", func(t *testing.T) {
		assert.Equal(t, 1, GetOrElse(F.Constant1[error](io.Of(0)))(Of[error](1))())
		assert.Equal(t, 0, GetOrElse(F.Constant1[error](io.Of(0)))(Left[int](errA))())
		assert.Equal(t, 1, GetOrElseOf(F.Constant1[error](0))(Of[error](1))())
		assert.Equal(t, 0, GetOrElseOf(F.Constant1[error](0))(Left[int](errA))())
	})

	t.Run("Swap exchanges the sides", func(t *testing.T) {
		assert.Equal(t, E.Left[error](1), Swap(Of[error](1))())
		assert.Equal(t, E.Right[int](errA), Swap(Left[int](errA))())
	})
}

func TestTryCatch_Success(t *testing.T) {
	t.Run("TryCatch success and failure", func(t *testing.T) {
		calls := 0
		ok := TryCatch(func() (int, error) { countEffect(&calls); return 1, nil }, error.Error)
		ko := TryCatch(func() (int, error) { countEffect(&calls); return 0, errA }, error.Error)
		assert.Equal(t, 0, calls)
		assert.Equal(t, E.Right[string](1), ok())
		assert.Equal(t, E.Left[int]("a"), ko())
		assert.Equal(t, E.Right[string](1), ok())
		assert.Equal(t, 3, calls)
	})

	t.Run("TryCatchError success and failure", func(t *testing.T) {
		assert.Equal(t, E.Right[error](1), TryCatchError(func() (int, error) { return 1, nil })())
		assert.Equal(t, E.Left[int](errA), TryCatchError(func() (int, error) { return 0, errA })())
	})
}

func TestBracketLaws_Success(t *testing.T) {
	release := func(r *recorder, res IOEither[error, F.Void]) func(int, Either[error, int]) IOEither[error, F.Void] {
		return func(n int, e Either[error, int]) IOEither[error, F.Void] {
			r.add("release:" + strconv.Itoa(n) + ":" + strconv.FormatBool(E.IsRight(e)))
			return res
		}
	}

	t.Run("Bracket runs acquire, use and release in order", func(t *testing.T) {
		var r recorder
		res := Bracket(right(&r, "acquire", 1), func(n int) IOEither[error, int] { return right(&r, "use", n+1) }, release(&r, Of[error](F.VOID)))()
		assert.Equal(t, E.Right[error](2), res)
		assert.Equal(t, []string{"acquire", "use", "release:1:true"}, r.entries())
	})

	t.Run("Bracket releases on Left of use", func(t *testing.T) {
		var r recorder
		res := Bracket(right(&r, "acquire", 1), func(n int) IOEither[error, int] { return left[int](&r, "use", errA) }, release(&r, Of[error](F.VOID)))()
		assert.Equal(t, E.Left[int](errA), res)
		assert.Equal(t, []string{"acquire", "use", "release:1:false"}, r.entries())
	})

	t.Run("Bracket does not use or release if acquire fails", func(t *testing.T) {
		var r recorder
		res := Bracket(left[int](&r, "acquire", errA), func(n int) IOEither[error, int] { return right(&r, "use", n) }, release(&r, Of[error](F.VOID)))()
		assert.Equal(t, E.Left[int](errA), res)
		assert.Equal(t, []string{"acquire"}, r.entries())
	})

	t.Run("Bracket error precedence: release error wins", func(t *testing.T) {
		assert.Equal(t, E.Left[int](errB), Bracket(Of[error](1), F.Constant1[int](Left[int](errA)), release(&recorder{}, Left[F.Void](errB)))())
		assert.Equal(t, E.Left[int](errB), Bracket(Of[error](1), Of[error, int], release(&recorder{}, Left[F.Void](errB)))())
	})
}

func TestWithResource_Success(t *testing.T) {
	t.Run("WithResource runs create, use and release in order", func(t *testing.T) {
		var r recorder
		onRelease := func(n int) IOEither[error, F.Void] { return right(&r, "release:"+strconv.Itoa(n), F.VOID) }
		with := WithResource[int](right(&r, "create", 1), onRelease)
		res := with(func(n int) IOEither[error, int] { return right(&r, "use", n+1) })
		assert.Empty(t, r.entries())
		assert.Equal(t, E.Right[error](2), res())
		assert.Equal(t, []string{"create", "use", "release:1"}, r.entries())
	})
}

func TestWithResource_Failure(t *testing.T) {
	t.Run("release runs on Left of use and use error wins", func(t *testing.T) {
		var r recorder
		onRelease := func(n int) IOEither[error, F.Void] { return left[F.Void](&r, "release", errB) }
		res := WithResource[int](right(&r, "create", 1), onRelease)(F.Constant1[int](left[int](&r, "use", errA)))()
		assert.Equal(t, E.Left[int](errA), res)
		assert.Equal(t, []string{"create", "use", "release"}, r.entries())
	})

	t.Run("release runs on Left of use with successful release", func(t *testing.T) {
		var r recorder
		onRelease := func(n int) IOEither[error, F.Void] { return right(&r, "release", F.VOID) }
		res := WithResource[int](right(&r, "create", 1), onRelease)(F.Constant1[int](left[int](&r, "use", errA)))()
		assert.Equal(t, E.Left[int](errA), res)
		assert.Equal(t, []string{"create", "use", "release"}, r.entries())
	})

	t.Run("release error is reported when use succeeds", func(t *testing.T) {
		res := WithResource[int](Of[error](1), F.Constant1[int](Left[F.Void](errB)))(Of[error, int])()
		assert.Equal(t, E.Left[int](errB), res)
	})

	t.Run("nothing is used or released if create fails", func(t *testing.T) {
		var r recorder
		onRelease := func(n int) IOEither[error, F.Void] { return right(&r, "release", F.VOID) }
		res := WithResource[int](left[int](&r, "create", errA), onRelease)(func(n int) IOEither[error, int] { return right(&r, "use", n) })()
		assert.Equal(t, E.Left[int](errA), res)
		assert.Equal(t, []string{"create"}, r.entries())
	})
}

func TestMonadVariants_Integration(t *testing.T) {
	eq := eqIOE[int]()
	eqS := eqIOE[string]()
	k := func(n int) IOEither[error, int] { return Of[error](n + 1) }
	for _, fa := range []IOEither[error, int]{Of[error](3), Left[int](errA)} {
		assert.True(t, eq.Equals(MonadMap(fa, utils.Double), Map[error](utils.Double)(fa)))
		assert.True(t, eqS.Equals(MonadMapTo(fa, "x"), MapTo[error, int]("x")(fa)))
		assert.True(t, eq.Equals(MonadChain(fa, k), Chain(k)(fa)))
		assert.True(t, eq.Equals(MonadChainFirst(fa, k), ChainFirst(k)(fa)))
		assert.True(t, eq.Equals(MonadTap(fa, k), Tap(k)(fa)))
		assert.True(t, eqS.Equals(MonadChainTo(fa, Of[error]("x")), ChainTo[int](Of[error]("x"))(fa)))
		assert.True(t, eqS.Equals(MonadChainToIO[error](fa, io.Of("x")), ChainToIO[error, int](io.Of("x"))(fa)))
		assert.True(t, eq.Equals(MonadChainIOK(fa, F.Flow2(utils.Double, io.Of[int])), ChainIOK[error](F.Flow2(utils.Double, io.Of[int]))(fa)))
		assert.True(t, eq.Equals(ChainLazyK[error](F.Flow2(utils.Double, lazy.Of[int]))(fa), ChainIOK[error](F.Flow2(utils.Double, io.Of[int]))(fa)))
		assert.True(t, eq.Equals(MonadChainFirstIOK(fa, io.Of[int]), ChainFirstIOK[error](io.Of[int])(fa)))
		assert.True(t, eq.Equals(MonadTapIOK(fa, io.Of[int]), TapIOK[error](io.Of[int])(fa)))
		assert.True(t, eq.Equals(MonadChainEitherK(fa, E.Right[error, int]), ChainEitherK(E.Right[error, int])(fa)))
		assert.True(t, eq.Equals(MonadChainFirstEitherK(fa, E.Right[error, int]), ChainFirstEitherK(E.Right[error, int])(fa)))
		assert.True(t, eq.Equals(MonadTapEitherK(fa, E.Right[error, int]), TapEitherK(E.Right[error, int])(fa)))
		fab := Map[error](F.Curry2(utils.Sum))(fa)
		assert.True(t, eq.Equals(MonadAp(fab, fa), Ap[int](fa)(fab)))
		assert.True(t, eq.Equals(MonadApSeq(fab, fa), ApSeq[int](fa)(fab)))
		assert.True(t, eq.Equals(MonadApPar(fab, fa), ApPar[int](fa)(fab)))
		assert.True(t, eq.Equals(MonadFlap[error, int](Of[error](utils.Double), 2), Flap[error, int](2)(Of[error](utils.Double))))
		assert.True(t, eq.Equals(MonadOf[error](1), Of[error](1)))
		assert.True(t, eq.Equals(ChainOptionK[int, int](lazy.Of(errB))(O.Some[int])(fa), Chain(F.Flow2(O.Some[int], FromOption[int](lazy.Of(errB))))(fa)))
	}
	assert.Equal(t, E.Right[error](F.VOID), FromImpure[error](func() {})())
	assert.Equal(t, E.Right[error](1), Delay[error, int](time.Millisecond)(Of[error](1))())
	assert.Equal(t, E.Right[error](1), After[error, int](time.Now())(Of[error](1))())
}

// effectMu guards the effect logs and counters of the test fixtures, which may run
// concurrently under the parallel Ap, the parallel traversals or the parallel Eq.
var effectMu sync.Mutex

// recordEffect appends values to log, safe for concurrent use.
func recordEffect[T any](log *[]T, values ...T) {
	effectMu.Lock()
	defer effectMu.Unlock()
	*log = append(*log, values...)
}

// countEffect increments counter, safe for concurrent use.
func countEffect[N ~int | ~int32 | ~int64 | ~uint32 | ~uint64](counter *N) {
	effectMu.Lock()
	defer effectMu.Unlock()
	*counter++
}
