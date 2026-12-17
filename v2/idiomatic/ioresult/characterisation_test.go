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
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/common"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/lazy"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/stretchr/testify/assert"
)

var (
	errChar  = errors.New("char")
	errChar2 = errors.New("char2")
)

// counted returns an IOResult that counts its executions and appends name to the log.
func counted[A any](log *[]string, name string, a A, err error) IOResult[A] {
	return func() (A, error) {
		recordEffect(log, name)
		return a, err
	}
}

type charState struct {
	X int
	Y int
}

var charLensX = L.MakeLens(
	func(s charState) int { return s.X },
	func(s charState, x int) charState { s.X = x; return s },
)

func TestConstructors_Success(t *testing.T) {
	t.Run("Left yields zero value and error", func(t *testing.T) {
		v, err := Left[int](errChar)()
		assert.Equal(t, 0, v)
		assert.Equal(t, errChar, err)
	})
	t.Run("Right/Of/MonadOf yield the value", func(t *testing.T) {
		for _, m := range []IOResult[int]{Right(1), Of(1), MonadOf(1)} {
			v, err := m()
			assert.NoError(t, err)
			assert.Equal(t, 1, v)
		}
	})
	t.Run("LeftIO runs the IO lazily", func(t *testing.T) {
		calls := 0
		m := LeftIO[int](func() error { countEffect(&calls); return errChar })
		assert.Equal(t, 0, calls)
		v, err := m()
		assert.Equal(t, 0, v)
		assert.Equal(t, errChar, err)
		assert.Equal(t, 1, calls)
	})
	t.Run("RightIO/FromIO/FromLazy run lazily", func(t *testing.T) {
		calls := 0
		gen := func() int { countEffect(&calls); return 7 }
		for _, m := range []IOResult[int]{RightIO(gen), FromIO(gen), FromLazy(gen)} {
			v, err := m()
			assert.NoError(t, err)
			assert.Equal(t, 7, v)
		}
		assert.Equal(t, 3, calls)
	})
	t.Run("FromEither", func(t *testing.T) {
		v, err := FromEither(either.Right[error](3))()
		assert.NoError(t, err)
		assert.Equal(t, 3, v)
		v, err = FromEither(either.Left[int](errChar))()
		assert.Equal(t, errChar, err)
		assert.Equal(t, 0, v)
	})
	t.Run("FromResult keeps value even with error", func(t *testing.T) {
		v, err := FromResult(5, errChar)()
		assert.Equal(t, 5, v)
		assert.Equal(t, errChar, err)
	})
	t.Run("FromImpure runs the side effect when executed", func(t *testing.T) {
		calls := 0
		m := FromImpure(func() { countEffect(&calls) })
		assert.Equal(t, 0, calls)
		v, err := m()
		assert.NoError(t, err)
		assert.Equal(t, F.VOID, v)
		assert.Equal(t, 1, calls)
	})
}

func TestFromOption_EdgeCases(t *testing.T) {
	t.Run("onNone is evaluated lazily", func(t *testing.T) {
		calls := 0
		m := FromOption[int](func() error { countEffect(&calls); return errChar })(0, false)
		assert.Equal(t, 0, calls)
		_, err := m()
		assert.Equal(t, errChar, err)
		assert.Equal(t, 1, calls)
	})
	t.Run("ChainOptionK onNone lazily and short-circuit", func(t *testing.T) {
		calls := 0
		op := ChainOptionK[int, int](func() error { countEffect(&calls); return errChar })(func(n int) (int, bool) { return n, n > 0 })
		_, err := op(Left[int](errChar2))()
		assert.Equal(t, errChar2, err)
		assert.Equal(t, 0, calls)
		v, err := op(Of(0))()
		assert.Equal(t, errChar, err)
		assert.Equal(t, 0, v)
		assert.Equal(t, 1, calls)
	})
}

func TestDefer_Laziness(t *testing.T) {
	calls := 0
	m := Defer(func() IOResult[int] { countEffect(&calls); return Of(calls) })
	assert.Equal(t, 0, calls)
	v1, _ := m()
	v2, _ := m()
	assert.Equal(t, 1, v1)
	assert.Equal(t, 2, v2)
}

func TestMemoize_EdgeCases(t *testing.T) {
	calls := 0
	m := Memoize(func() (int, error) { countEffect(&calls); return calls, errChar })
	assert.Equal(t, 0, calls)
	for range 3 {
		v, err := m()
		assert.Equal(t, 1, v)
		assert.Equal(t, errChar, err)
	}
	assert.Equal(t, 1, calls)
}

func TestMapVariants_Success(t *testing.T) {
	t.Run("MapTo/MonadMapTo", func(t *testing.T) {
		v, err := MapTo[int](3)(Of(1))()
		assert.NoError(t, err)
		assert.Equal(t, 3, v)
		v, err = MonadMapTo(Of(1), 4)()
		assert.NoError(t, err)
		assert.Equal(t, 4, v)
	})
	t.Run("BiMap/MonadBiMap success", func(t *testing.T) {
		v, err := BiMap(F.Identity[error], strconv.Itoa)(Of(1))()
		assert.NoError(t, err)
		assert.Equal(t, "1", v)
		v, err = MonadBiMap(Of(2), F.Identity[error], strconv.Itoa)()
		assert.NoError(t, err)
		assert.Equal(t, "2", v)
	})
	t.Run("MapLeft success passes through", func(t *testing.T) {
		v, err := MapLeft[int](F.Constant1[error](errChar2))(Of(1))()
		assert.NoError(t, err)
		assert.Equal(t, 1, v)
	})
	t.Run("Flap/MonadFlap", func(t *testing.T) {
		v, err := Flap[int](3)(Of(N.Mul(2)))()
		assert.NoError(t, err)
		assert.Equal(t, 6, v)
		v, err = MonadFlap(Of(N.Mul(3)), 3)()
		assert.NoError(t, err)
		assert.Equal(t, 9, v)
	})
}

func TestMapVariants_Failure(t *testing.T) {
	t.Run("MapTo on error yields zero value", func(t *testing.T) {
		v, err := MapTo[string](3)(FromResult("x", errChar))()
		assert.Equal(t, errChar, err)
		assert.Equal(t, 0, v)
	})
	t.Run("Map on error yields zero value and does not call f", func(t *testing.T) {
		v, err := Map(func(int) int { t.Fatal("must not be called"); return 1 })(FromResult(5, errChar))()
		assert.Equal(t, errChar, err)
		assert.Equal(t, 0, v)
	})
	t.Run("BiMap transforms error", func(t *testing.T) {
		v, err := BiMap(F.Constant1[error](errChar2), strconv.Itoa)(FromResult(5, errChar))()
		assert.Equal(t, errChar2, err)
		assert.Equal(t, "", v)
	})
	t.Run("MapLeft transforms error and zeroes value", func(t *testing.T) {
		v, err := MapLeft[int](F.Constant1[error](errChar2))(FromResult(5, errChar))()
		assert.Equal(t, errChar2, err)
		assert.Equal(t, 0, v)
	})
	t.Run("Flap on error", func(t *testing.T) {
		v, err := Flap[int](3)(Left[func(int) int](errChar))()
		assert.Equal(t, errChar, err)
		assert.Equal(t, 0, v)
	})
}

func TestChainVariants_Success(t *testing.T) {
	t.Run("ChainEitherK/MonadChainEitherK", func(t *testing.T) {
		f := func(n int) either.Either[error, string] { return either.Right[error](strconv.Itoa(n)) }
		v, err := ChainEitherK(f)(Of(1))()
		assert.NoError(t, err)
		assert.Equal(t, "1", v)
		v, err = MonadChainEitherK(Of(2), f)()
		assert.NoError(t, err)
		assert.Equal(t, "2", v)
	})
	t.Run("MonadChainResultK", func(t *testing.T) {
		v, err := MonadChainResultK(Of("12"), strconv.Atoi)()
		assert.NoError(t, err)
		assert.Equal(t, 12, v)
	})
	t.Run("ChainResultK returns the value of f even with error", func(t *testing.T) {
		v, err := ChainResultK(func(int) (int, error) { return 9, errChar })(Of(1))()
		assert.Equal(t, errChar, err)
		assert.Equal(t, 9, v)
	})
	t.Run("MonadChainIOK/ChainLazyK", func(t *testing.T) {
		v, err := MonadChainIOK(Of(1), F.Flow2(strconv.Itoa, io.Of[string]))()
		assert.NoError(t, err)
		assert.Equal(t, "1", v)
		v, err = ChainLazyK(F.Flow2(strconv.Itoa, lazy.Of[string]))(Of(2))()
		assert.NoError(t, err)
		assert.Equal(t, "2", v)
	})
	t.Run("ChainTo/MonadChainTo", func(t *testing.T) {
		v, err := ChainTo[int](Of("b"))(Of(1))()
		assert.NoError(t, err)
		assert.Equal(t, "b", v)
		v, err = MonadChainTo(Of(1), Of("c"))()
		assert.NoError(t, err)
		assert.Equal(t, "c", v)
	})
	t.Run("Flatten", func(t *testing.T) {
		v, err := Flatten(Of(Of(3)))()
		assert.NoError(t, err)
		assert.Equal(t, 3, v)
		_, err = Flatten(Of(Left[int](errChar)))()
		assert.Equal(t, errChar, err)
		_, err = Flatten(Left[IOResult[int]](errChar2))()
		assert.Equal(t, errChar2, err)
	})
}

func TestChainVariants_Failure(t *testing.T) {
	t.Run("Chain short-circuits and yields zero", func(t *testing.T) {
		var log []string
		v, err := Chain(func(int) IOResult[int] { return counted(&log, "f", 1, nil) })(FromResult(5, errChar))()
		assert.Equal(t, errChar, err)
		assert.Equal(t, 0, v)
		assert.Empty(t, log)
	})
	t.Run("ChainResultK short-circuits", func(t *testing.T) {
		v, err := ChainResultK(func(int) (int, error) { t.Fatal("must not be called"); return 0, nil })(FromResult(5, errChar))()
		assert.Equal(t, errChar, err)
		assert.Equal(t, 0, v)
	})
	t.Run("ChainEitherK left", func(t *testing.T) {
		v, err := ChainEitherK(func(int) either.Either[error, int] { return either.Left[int](errChar2) })(Of(1))()
		assert.Equal(t, errChar2, err)
		assert.Equal(t, 0, v)
	})
	t.Run("ChainTo on error does not run second", func(t *testing.T) {
		var log []string
		_, err := ChainTo[int](counted(&log, "b", "b", nil))(Left[int](errChar))()
		assert.Equal(t, errChar, err)
		assert.Empty(t, log)
	})
	t.Run("ChainIOK on error", func(t *testing.T) {
		v, err := MonadChainIOK(Left[int](errChar), F.Flow2(strconv.Itoa, io.Of[string]))()
		assert.Equal(t, errChar, err)
		assert.Equal(t, "", v)
	})
}

func TestChainFirstVariants_Success(t *testing.T) {
	t.Run("MonadChainFirst/MonadTap/Tap keep the value", func(t *testing.T) {
		var log []string
		f := func(n int) IOResult[string] { return counted(&log, "f", strconv.Itoa(n), nil) }
		for _, m := range []IOResult[int]{MonadChainFirst(Of(1), f), MonadTap(Of(1), f), Tap(f)(Of(1))} {
			v, err := m()
			assert.NoError(t, err)
			assert.Equal(t, 1, v)
		}
		assert.Equal(t, []string{"f", "f", "f"}, log)
	})
	t.Run("ChainFirstEitherK/TapEitherK", func(t *testing.T) {
		f := func(n int) either.Either[error, string] { return either.Right[error](strconv.Itoa(n)) }
		for _, m := range []IOResult[int]{ChainFirstEitherK(f)(Of(1)), MonadChainFirstEitherK(Of(1), f), TapEitherK(f)(Of(1)), MonadTapEitherK(Of(1), f)} {
			v, err := m()
			assert.NoError(t, err)
			assert.Equal(t, 1, v)
		}
	})
	t.Run("ChainFirstResultK/TapResultK", func(t *testing.T) {
		f := func(n int) (string, error) { return strconv.Itoa(n), nil }
		for _, m := range []IOResult[int]{ChainFirstResultK(f)(Of(1)), MonadChainFirstResultK(Of(1), f), TapResultK(f)(Of(1)), MonadTapResultK(Of(1), f)} {
			v, err := m()
			assert.NoError(t, err)
			assert.Equal(t, 1, v)
		}
	})
	t.Run("ChainFirstIOK/TapIOK", func(t *testing.T) {
		calls := 0
		f := func(n int) IO[string] { return func() string { countEffect(&calls); return strconv.Itoa(n) } }
		for _, m := range []IOResult[int]{ChainFirstIOK(f)(Of(1)), MonadChainFirstIOK(Of(1), f), TapIOK(f)(Of(1)), MonadTapIOK(Of(1), f)} {
			v, err := m()
			assert.NoError(t, err)
			assert.Equal(t, 1, v)
		}
		assert.Equal(t, 4, calls)
	})
}

func TestChainFirstVariants_Failure(t *testing.T) {
	t.Run("ChainFirst with failing f yields zero and error of f", func(t *testing.T) {
		v, err := ChainFirst(func(int) IOResult[string] { return FromResult("x", errChar2) })(Of(1))()
		assert.Equal(t, errChar2, err)
		assert.Equal(t, 0, v)
	})
	t.Run("ChainFirstResultK with failing f yields zero", func(t *testing.T) {
		v, err := ChainFirstResultK(func(int) (string, error) { return "x", errChar2 })(Of(1))()
		assert.Equal(t, errChar2, err)
		assert.Equal(t, 0, v)
	})
	t.Run("ChainFirstResultK short-circuits", func(t *testing.T) {
		v, err := ChainFirstResultK(func(int) (string, error) { t.Fatal("must not be called"); return "", nil })(FromResult(3, errChar))()
		assert.Equal(t, errChar, err)
		assert.Equal(t, 0, v)
	})
	t.Run("ChainFirstEitherK with Left", func(t *testing.T) {
		v, err := ChainFirstEitherK(func(int) either.Either[error, string] { return either.Left[string](errChar2) })(Of(1))()
		assert.Equal(t, errChar2, err)
		assert.Equal(t, 0, v)
	})
	t.Run("ChainFirstIOK short-circuits", func(t *testing.T) {
		calls := 0
		v, err := ChainFirstIOK(func(int) IO[int] { return func() int { countEffect(&calls); return 0 } })(FromResult(3, errChar))()
		assert.Equal(t, errChar, err)
		assert.Equal(t, 0, v)
		assert.Equal(t, 0, calls)
	})
}

func TestChainLeftVariants_EdgeCases(t *testing.T) {
	t.Run("ChainLeft success yields value", func(t *testing.T) {
		v, err := ChainLeft(func(error) IOResult[int] { t.Fatal("must not be called"); return Of(0) })(Of(3))()
		assert.NoError(t, err)
		assert.Equal(t, 3, v)
	})
	t.Run("ChainLeft passes the handler result through as is", func(t *testing.T) {
		v, err := ChainLeft(func(error) IOResult[int] { return FromResult(4, errChar2) })(FromResult(3, errChar))()
		assert.Equal(t, errChar2, err)
		assert.Equal(t, 4, v)
	})
	t.Run("MonadTapLeft/TapLeft run handler once, keep error, zero value", func(t *testing.T) {
		var log []string
		h := func(e error) IOResult[string] { return counted(&log, e.Error(), "x", errChar2) }
		for _, m := range []IOResult[int]{MonadTapLeft(FromResult(3, errChar), h), TapLeft[int](h)(FromResult(3, errChar))} {
			v, err := m()
			assert.Equal(t, errChar, err)
			assert.Equal(t, 0, v)
		}
		assert.Equal(t, []string{"char", "char"}, log)
	})
	t.Run("ChainFirstLeft does not run on success", func(t *testing.T) {
		var log []string
		v, err := ChainFirstLeft[int](func(e error) IOResult[string] { return counted(&log, "h", "x", nil) })(Of(3))()
		assert.NoError(t, err)
		assert.Equal(t, 3, v)
		assert.Empty(t, log)
	})
	t.Run("Alt laziness and order", func(t *testing.T) {
		var log []string
		second := func() IOResult[int] { recordEffect(&log, "gen"); return counted(&log, "second", 2, nil) }
		m := Alt(second)(counted(&log, "first", 0, errChar))
		assert.Empty(t, log)
		v, err := m()
		assert.NoError(t, err)
		assert.Equal(t, 2, v)
		assert.Equal(t, []string{"first", "gen", "second"}, log)

		log = nil
		v, err = MonadAlt(counted(&log, "first", 1, nil), second)()
		assert.NoError(t, err)
		assert.Equal(t, 1, v)
		assert.Equal(t, []string{"first"}, log)
	})
}

func TestApVariants_EffectOrder(t *testing.T) {
	t.Run("ApSeq runs function first and short-circuits", func(t *testing.T) {
		var log []string
		v, err := MonadApSeq(counted(&log, "fab", N.Mul(2), nil), counted(&log, "fa", 3, nil))()
		assert.NoError(t, err)
		assert.Equal(t, 6, v)
		assert.Equal(t, []string{"fab", "fa"}, log)

		log = nil
		v, err = ApSeq[int](counted(&log, "fa", 3, nil))(counted(&log, "fab", N.Mul(2), errChar))()
		assert.Equal(t, errChar, err)
		assert.Equal(t, 0, v)
		assert.Equal(t, []string{"fab"}, log)

		log = nil
		_, err = ApSeq[int](counted(&log, "fa", 3, errChar2))(counted(&log, "fab", N.Mul(2), nil))()
		assert.Equal(t, errChar2, err)
		assert.Equal(t, []string{"fab", "fa"}, log)
	})
	t.Run("ApPar runs both and prefers the function error", func(t *testing.T) {
		var mu sync.Mutex
		calls := 0
		mk := func(e error) IOResult[int] {
			return func() (int, error) { mu.Lock(); countEffect(&calls); mu.Unlock(); return 3, e }
		}
		fab := func(e error) IOResult[func(int) int] {
			return func() (func(int) int, error) { mu.Lock(); countEffect(&calls); mu.Unlock(); return N.Mul(2), e }
		}
		v, err := MonadAp(fab(nil), mk(nil))()
		assert.NoError(t, err)
		assert.Equal(t, 6, v)
		v, err = Ap[int](mk(errChar2))(fab(errChar))()
		assert.Equal(t, errChar, err)
		assert.Equal(t, 0, v)
		_, err = MonadApPar(fab(nil), mk(errChar2))()
		assert.Equal(t, errChar2, err)
		assert.Equal(t, 6, calls)
	})
	t.Run("ApFirst/ApSecond keep the right value", func(t *testing.T) {
		v, err := ApFirst[int](Of("x"))(Of(1))()
		assert.NoError(t, err)
		assert.Equal(t, 1, v)
		s, err := ApSecond[int](Of("x"))(Of(1))()
		assert.NoError(t, err)
		assert.Equal(t, "x", s)
		_, err = MonadApFirst(Of(1), Left[string](errChar))()
		assert.Equal(t, errChar, err)
		_, err = MonadApSecond(Left[int](errChar2), Of("x"))()
		assert.Equal(t, errChar2, err)
	})
}

func TestFold_Success(t *testing.T) {
	onLeft := F.Flow2(error.Error, io.Of[string])
	onRight := F.Flow2(strconv.Itoa, io.Of[string])
	assert.Equal(t, "1", MonadFold(Of(1), onLeft, onRight)())
	assert.Equal(t, "char", MonadFold(Left[int](errChar), onLeft, onRight)())
	assert.Equal(t, "2", Fold(onLeft, onRight)(Of(2))())
	assert.Equal(t, 3, GetOrElse(F.Constant1[error](io.Of(9)))(Of(3))())
	assert.Equal(t, 9, GetOrElse(F.Constant1[error](io.Of(9)))(Left[int](errChar))())
}

func TestWithResource_Success(t *testing.T) {
	var log []string
	m := WithResource[string](
		counted(&log, "create", 1, nil),
		func(r int) IOResult[int] { return counted(&log, "release", r, nil) },
	)(func(r int) IOResult[string] { return counted(&log, "use", strconv.Itoa(r), nil) })
	assert.Empty(t, log)
	v, err := m()
	assert.NoError(t, err)
	assert.Equal(t, "1", v)
	assert.Equal(t, []string{"create", "use", "release"}, log)
}

func TestWithResource_Failure(t *testing.T) {
	release := func(log *[]string, e error) Kleisli[int, int] {
		return func(r int) IOResult[int] { return counted(log, "release", r, e) }
	}
	use := func(log *[]string, e error) Kleisli[int, string] {
		return func(r int) IOResult[string] { return counted(log, "use", "u", e) }
	}
	t.Run("create fails", func(t *testing.T) {
		var log []string
		v, err := WithResource[string](counted(&log, "create", 1, errChar), release(&log, nil))(use(&log, nil))()
		assert.Equal(t, errChar, err)
		assert.Equal(t, "", v)
		assert.Equal(t, []string{"create"}, log)
	})
	t.Run("use fails, release still runs, use error wins", func(t *testing.T) {
		var log []string
		v, err := WithResource[string](counted(&log, "create", 1, nil), release(&log, errChar2))(use(&log, errChar))()
		assert.Equal(t, errChar, err)
		assert.Equal(t, "", v)
		assert.Equal(t, []string{"create", "use", "release"}, log)
	})
	t.Run("release fails", func(t *testing.T) {
		var log []string
		v, err := WithResource[string](counted(&log, "create", 1, nil), release(&log, errChar2))(use(&log, nil))()
		assert.Equal(t, errChar2, err)
		assert.Equal(t, "", v)
	})
}

func TestBracket_EdgeCases(t *testing.T) {
	t.Run("release receives the use result including value on error", func(t *testing.T) {
		var gotB int
		var gotErr error
		v, err := Bracket(
			Of("r"),
			func(string) IOResult[int] { return FromResult(5, errChar) },
			func(b int, e error) func(string) IOResult[any] {
				gotB, gotErr = b, e
				return F.Constant1[string](FromResult[any](nil, errChar2))
			},
		)()
		assert.Equal(t, 5, gotB)
		assert.Equal(t, errChar, gotErr)
		assert.Equal(t, errChar, err)
		assert.Equal(t, 0, v)
	})
	t.Run("lazy", func(t *testing.T) {
		var log []string
		m := Bracket(
			counted(&log, "acquire", "r", nil),
			func(string) IOResult[int] { return counted(&log, "use", 1, nil) },
			func(int, error) func(string) IOResult[any] {
				return F.Constant1[string](counted[any](&log, "release", nil, nil))
			},
		)
		assert.Empty(t, log)
		v, err := m()
		assert.NoError(t, err)
		assert.Equal(t, 1, v)
		assert.Equal(t, []string{"acquire", "use", "release"}, log)
	})
}

func TestDelayAfter_Success(t *testing.T) {
	t.Run("Delay waits before running", func(t *testing.T) {
		var log []string
		m := Delay[int](10 * time.Millisecond)(counted(&log, "run", 1, nil))
		assert.Empty(t, log)
		start := time.Now()
		v, err := m()
		assert.GreaterOrEqual(t, time.Since(start), 10*time.Millisecond)
		assert.NoError(t, err)
		assert.Equal(t, 1, v)
		assert.Equal(t, []string{"run"}, log)
	})
	t.Run("After in the future waits", func(t *testing.T) {
		ts := time.Now().Add(10 * time.Millisecond)
		v, err := After[int](ts)(Of(1))()
		assert.False(t, time.Now().Before(ts))
		assert.NoError(t, err)
		assert.Equal(t, 1, v)
	})
	t.Run("After in the past runs immediately", func(t *testing.T) {
		start := time.Now()
		_, err := After[int](start.Add(-time.Hour))(Left[int](errChar))()
		assert.Less(t, time.Since(start), time.Second)
		assert.Equal(t, errChar, err)
	})
}

func TestWithLock_Success(t *testing.T) {
	var log []string
	lock := func() context.CancelFunc {
		recordEffect(&log, "lock")
		return func() { recordEffect(&log, "unlock") }
	}
	m := WithLock[int](lock)(counted(&log, "run", 1, errChar))
	assert.Empty(t, log)
	v, err := m()
	assert.Equal(t, 1, v)
	assert.Equal(t, errChar, err)
	assert.Equal(t, []string{"lock", "run", "unlock"}, log)
}

func TestLogJSON_Failure(t *testing.T) {
	v, err := LogJSON[chan int]("%s")(make(chan int))()
	assert.Error(t, err)
	assert.Nil(t, v)
	v, err = LogJSON[int]("value: %s")(1)()
	assert.NoError(t, err)
	assert.Equal(t, []byte("1"), v)
}

func TestDoNotation_Success(t *testing.T) {
	setY := func(y int) func(charState) charState { return func(s charState) charState { s.Y = y; return s } }
	t.Run("Let/LetTo", func(t *testing.T) {
		v, err := F.Pipe2(
			Do(charState{X: 2}),
			Let(setY, func(s charState) int { return s.X * 10 }),
			LetTo(func(x int) func(charState) charState { return func(s charState) charState { s.X = x; return s } }, 5),
		)()
		assert.NoError(t, err)
		assert.Equal(t, charState{X: 5, Y: 20}, v)
	})
	t.Run("lens variants", func(t *testing.T) {
		v, err := F.Pipe4(
			Do(charState{X: 1}),
			ApSL(charLensX, Of(2)),
			BindL(charLensX, F.Flow2(N.Add(3), Of[int])),
			LetL(charLensX, N.Mul(2)),
			Let(setY, func(s charState) int { return s.X }),
		)()
		assert.NoError(t, err)
		assert.Equal(t, charState{X: 10, Y: 10}, v)
		v, err = LetToL(charLensX, 7)(Of(charState{}))()
		assert.NoError(t, err)
		assert.Equal(t, charState{X: 7}, v)
	})
	t.Run("Bind/Let equal manual Chain/Map", func(t *testing.T) {
		f := func(s charState) IOResult[int] { return Of(s.X + 1) }
		v1, _ := Bind(setY, f)(Of(charState{X: 1}))()
		v2, _ := Chain(func(s charState) IOResult[charState] { return Map(F.Flip(setY)(s))(f(s)) })(Of(charState{X: 1}))()
		assert.Equal(t, v2, v1)
	})
	t.Run("errors short-circuit", func(t *testing.T) {
		_, err := F.Pipe2(
			Do(charState{}),
			ApSL(charLensX, Left[int](errChar)),
			BindL(charLensX, func(int) IOResult[int] { t.Fatal("must not be called"); return Of(0) }),
		)()
		assert.Equal(t, errChar, err)
	})
}

func TestTraverseVariants_Success(t *testing.T) {
	f := F.Flow2(strconv.Itoa, Of[string])
	fi := func(i, n int) IOResult[string] { return Of(strconv.Itoa(i + n)) }
	fk := func(k string, n int) IOResult[string] { return Of(k + strconv.Itoa(n)) }
	arrays := []func(Kleisli[int, string]) Kleisli[[]int, []string]{TraverseArray[int, string], TraverseArraySeq[int, string], TraverseArrayPar[int, string]}
	for _, tr := range arrays {
		v, err := tr(f)([]int{1, 2, 3})()
		assert.NoError(t, err)
		assert.Equal(t, []string{"1", "2", "3"}, v)
		v, err = tr(f)([]int{})()
		assert.NoError(t, err)
		assert.Nil(t, v)
	}
	for _, tr := range []func(func(int, int) IOResult[string]) Kleisli[[]int, []string]{TraverseArrayWithIndex[int, string], TraverseArrayWithIndexSeq[int, string], TraverseArrayWithIndexPar[int, string]} {
		v, err := tr(fi)([]int{1, 2, 3})()
		assert.NoError(t, err)
		assert.Equal(t, []string{"1", "3", "5"}, v)
	}
	for _, sq := range []func([]IOResult[int]) IOResult[[]int]{SequenceArray[int], SequenceArraySeq[int], SequenceArrayPar[int]} {
		v, err := sq([]IOResult[int]{Of(1), Of(2)})()
		assert.NoError(t, err)
		assert.Equal(t, []int{1, 2}, v)
		v, err = sq(nil)()
		assert.NoError(t, err)
		assert.Nil(t, v)
	}
	rec := map[string]int{"a": 1, "b": 2}
	for _, tr := range []func(Kleisli[int, string]) Kleisli[map[string]int, map[string]string]{TraverseRecord[string, int, string], TraverseRecordSeq[string, int, string], TraverseRecordPar[string, int, string]} {
		v, err := tr(f)(rec)()
		assert.NoError(t, err)
		assert.Equal(t, map[string]string{"a": "1", "b": "2"}, v)
	}
	for _, tr := range []func(func(string, int) IOResult[string]) Kleisli[map[string]int, map[string]string]{TraverseRecordWithIndex[string, int, string], TraverseRecordWithIndexSeq[string, int, string], TraverseRecordWithIndexPar[string, int, string]} {
		v, err := tr(fk)(rec)()
		assert.NoError(t, err)
		assert.Equal(t, map[string]string{"a": "a1", "b": "b2"}, v)
	}
	for _, sq := range []func(map[string]IOResult[int]) IOResult[map[string]int]{SequenceRecord[string, int], SequenceRecordSeq[string, int], SequenceRecordPar[string, int]} {
		v, err := sq(map[string]IOResult[int]{"a": Of(1)})()
		assert.NoError(t, err)
		assert.Equal(t, map[string]int{"a": 1}, v)
	}
}

func TestTraverseVariants_Failure(t *testing.T) {
	t.Run("Seq traversals stop at the first error in order", func(t *testing.T) {
		var log []string
		f := func(n int) IOResult[int] {
			var e error
			if n == 2 {
				e = errChar
			}
			return counted(&log, strconv.Itoa(n), n, e)
		}
		v, err := TraverseArraySeq(f)([]int{1, 2, 3})()
		assert.Equal(t, errChar, err)
		assert.Nil(t, v)
		assert.Equal(t, []string{"1", "2"}, log)
		_, err = TraverseArrayWithIndexSeq(func(_, n int) IOResult[int] { return f(n) })([]int{2})()
		assert.Equal(t, errChar, err)
	})
	t.Run("Par traversals report errors", func(t *testing.T) {
		f := func(n int) IOResult[int] {
			if n == 2 {
				return Left[int](errChar)
			}
			return Of(n)
		}
		_, err := TraverseArrayPar(f)([]int{1, 2, 3})()
		assert.Equal(t, errChar, err)
		_, err = TraverseRecordPar[string](f)(map[string]int{"a": 2})()
		assert.Equal(t, errChar, err)
		_, err = SequenceRecordSeq(map[string]IOResult[int]{"a": Left[int](errChar)})()
		assert.Equal(t, errChar, err)
		_, err = TraverseRecordWithIndexPar(func(_ string, n int) IOResult[int] { return f(n) })(map[string]int{"a": 2})()
		assert.Equal(t, errChar, err)
	})
}

func TestEitherize_Success(t *testing.T) {
	calls := 0
	g := func() (int, error) { countEffect(&calls); return 1, nil }
	v, err := Eitherize0(g)()()
	assert.NoError(t, err)
	assert.Equal(t, 1, v)
	n, err := Eitherize1(strconv.Atoi)("12")()
	assert.NoError(t, err)
	assert.Equal(t, 12, n)
	_, err = Eitherize1(strconv.Atoi)("x")()
	assert.Error(t, err)
	assert.Equal(t, 1, calls)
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
