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
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/common"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/reader"
	RES "github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

type cEnv struct{ Base int }

type cState struct {
	X int
	Y int
}

var (
	errC1 = errors.New("c1")
	errC2 = errors.New("c2")

	lensX = L.MakeLens(
		func(s cState) int { return s.X },
		func(s cState, x int) cState { s.X = x; return s },
	)
	lensY = L.MakeLens(
		func(s cState) int { return s.Y },
		func(s cState, y int) cState { s.Y = y; return s },
	)
)

// recorder returns a ReaderResult that records its name when executed.
func recorder[A any](log *[]string, name string, a A, err error) ReaderResult[cEnv, A] {
	return func(_ cEnv) (A, error) {
		*log = append(*log, name)
		return a, err
	}
}

func TestBracket_Success(t *testing.T) {
	t.Run("acquire, use, release in order", func(t *testing.T) {
		var log []string
		var released []any
		res := Bracket(
			func() ReaderResult[cEnv, int] { return recorder(&log, "acquire", 1, nil) },
			func(a int) ReaderResult[cEnv, string] {
				return recorder(&log, "use", strconv.Itoa(a+1), nil)
			},
			func(a int, b string, err error) ReaderResult[cEnv, int] {
				released = append(released, a, b, err)
				return recorder(&log, "release", 0, nil)
			},
		)
		assert.Empty(t, log)
		v, err := res(cEnv{})
		assert.NoError(t, err)
		assert.Equal(t, "2", v)
		assert.Equal(t, []string{"acquire", "use", "release"}, log)
		assert.Equal(t, []any{1, "2", nil}, released)
	})
}

func TestBracket_Failure(t *testing.T) {
	t.Run("acquire failure skips use and release", func(t *testing.T) {
		var log []string
		res := Bracket(
			func() ReaderResult[cEnv, int] { return recorder(&log, "acquire", 0, errC1) },
			func(a int) ReaderResult[cEnv, int] { return recorder(&log, "use", a, nil) },
			func(a int, b int, err error) ReaderResult[cEnv, int] { return recorder(&log, "release", 0, nil) },
		)
		_, err := res(cEnv{})
		assert.Equal(t, errC1, err)
		assert.Equal(t, []string{"acquire"}, log)
	})
	t.Run("use failure still releases and wins over release error", func(t *testing.T) {
		var log []string
		var seen error
		res := Bracket(
			func() ReaderResult[cEnv, int] { return recorder(&log, "acquire", 1, nil) },
			func(a int) ReaderResult[cEnv, int] { return recorder(&log, "use", 7, errC1) },
			func(a int, b int, err error) ReaderResult[cEnv, int] {
				seen = err
				return recorder(&log, "release", 0, errC2)
			},
		)
		v, err := res(cEnv{})
		assert.Equal(t, errC1, err)
		assert.Equal(t, 0, v)
		assert.Equal(t, errC1, seen)
		assert.Equal(t, []string{"acquire", "use", "release"}, log)
	})
	t.Run("release failure is reported", func(t *testing.T) {
		var log []string
		res := Bracket(
			func() ReaderResult[cEnv, int] { return recorder(&log, "acquire", 1, nil) },
			func(a int) ReaderResult[cEnv, int] { return recorder(&log, "use", 7, nil) },
			func(a int, b int, err error) ReaderResult[cEnv, int] { return recorder(&log, "release", 0, errC2) },
		)
		v, err := res(cEnv{})
		assert.Equal(t, errC2, err)
		assert.Equal(t, 0, v)
	})
}

func TestWithResource_Success(t *testing.T) {
	var log []string
	withRes := WithResource[string](
		func() ReaderResult[cEnv, int] { return recorder(&log, "create", 3, nil) },
		func(a int) ReaderResult[cEnv, int] { return recorder(&log, "release", a, nil) },
	)
	res := withRes(func(a int) ReaderResult[cEnv, string] {
		return recorder(&log, "use", strconv.Itoa(a), nil)
	})
	assert.Empty(t, log)
	v, err := res(cEnv{})
	assert.NoError(t, err)
	assert.Equal(t, "3", v)
	assert.Equal(t, []string{"create", "use", "release"}, log)
}

func TestWithResource_Failure(t *testing.T) {
	t.Run("create failure", func(t *testing.T) {
		var log []string
		res := WithResource[string](
			func() ReaderResult[cEnv, int] { return recorder(&log, "create", 0, errC1) },
			func(a int) ReaderResult[cEnv, int] { return recorder(&log, "release", a, nil) },
		)(func(a int) ReaderResult[cEnv, string] { return recorder(&log, "use", "", nil) })
		_, err := res(cEnv{})
		assert.Equal(t, errC1, err)
		assert.Equal(t, []string{"create"}, log)
	})
	t.Run("use failure wins over release failure", func(t *testing.T) {
		var log []string
		res := WithResource[string](
			func() ReaderResult[cEnv, int] { return recorder(&log, "create", 1, nil) },
			func(a int) ReaderResult[cEnv, int] { return recorder(&log, "release", a, errC2) },
		)(func(a int) ReaderResult[cEnv, string] { return recorder(&log, "use", "x", errC1) })
		v, err := res(cEnv{})
		assert.Equal(t, errC1, err)
		assert.Equal(t, "", v)
		assert.Equal(t, []string{"create", "use", "release"}, log)
	})
	t.Run("release failure", func(t *testing.T) {
		var log []string
		res := WithResource[string](
			func() ReaderResult[cEnv, int] { return recorder(&log, "create", 1, nil) },
			func(a int) ReaderResult[cEnv, int] { return recorder(&log, "release", a, errC2) },
		)(func(a int) ReaderResult[cEnv, string] { return recorder(&log, "use", "x", nil) })
		v, err := res(cEnv{})
		assert.Equal(t, errC2, err)
		assert.Equal(t, "", v)
	})
}

func TestTraverseArray_Success(t *testing.T) {
	f := func(a int) ReaderResult[cEnv, string] {
		return func(e cEnv) (string, error) { return strconv.Itoa(a + e.Base), nil }
	}
	v, err := TraverseArray(f)([]int{1, 2, 3})(cEnv{Base: 10})
	assert.NoError(t, err)
	assert.Equal(t, []string{"11", "12", "13"}, v)

	vi, err := TraverseArrayWithIndex(func(i int, a int) ReaderResult[cEnv, int] {
		return Of[cEnv](i * a)
	})([]int{1, 2, 3})(cEnv{})
	assert.NoError(t, err)
	assert.Equal(t, []int{0, 2, 6}, vi)
}

func TestTraverseArray_Failure(t *testing.T) {
	var log []string
	f := func(a int) ReaderResult[cEnv, int] {
		if a == 2 {
			return recorder(&log, "2", 0, errC1)
		}
		return recorder(&log, strconv.Itoa(a), a, nil)
	}
	_, err := TraverseArray(f)([]int{1, 2, 3})(cEnv{})
	assert.Equal(t, errC1, err)
	assert.Equal(t, []string{"1", "2"}, log)

	_, err = TraverseArrayWithIndex(func(i int, a int) ReaderResult[cEnv, int] {
		return Left[cEnv, int](errC2)
	})([]int{1})(cEnv{})
	assert.Equal(t, errC2, err)
}

func TestTraverseArray_EdgeCases(t *testing.T) {
	v, err := TraverseArray(Of[cEnv, int])([]int{})(cEnv{})
	assert.NoError(t, err)
	assert.Empty(t, v)
}

func TestLensOps_Success(t *testing.T) {
	v, err := F.Pipe5(
		Do[cEnv](cState{}),
		LetToL[cEnv](lensX, 1),
		LetL[cEnv](lensX, N.Add(1)),
		BindL(lensY, func(y int) ReaderResult[cEnv, int] { return Asks(func(e cEnv) int { return e.Base + y }) }),
		ApSL(lensX, Of[cEnv](5)),
		Let[cEnv](func(y int) func(cState) cState { return lensY.Set(y) }, func(s cState) int { return s.X + s.Y }),
	)(cEnv{Base: 4})
	assert.NoError(t, err)
	assert.Equal(t, cState{X: 5, Y: 9}, v)

	v2, err := F.Pipe1(
		Do[cEnv](cState{}),
		LetTo[cEnv](lensY.Set, 3),
	)(cEnv{})
	assert.NoError(t, err)
	assert.Equal(t, cState{Y: 3}, v2)
}

func TestBindEither_Success(t *testing.T) {
	v, err := F.Pipe2(
		BindToEither[cEnv](lensX.Set(0))(RES.Of(cState{X: 1})),
		BindEitherK[cEnv](lensY.Set, func(s cState) RES.Result[int] { return RES.Of(s.X + 1) }),
		ApEitherS[cEnv](lensX.Set, RES.Of(7)),
	)(cEnv{})
	assert.NoError(t, err)
	assert.Equal(t, cState{X: 7, Y: 1}, v)
}

func TestBindEither_Failure(t *testing.T) {
	_, err := F.Pipe1(
		Do[cEnv](cState{}),
		BindEitherK[cEnv](lensY.Set, func(s cState) RES.Result[int] { return RES.Left[int](errC1) }),
	)(cEnv{})
	assert.Equal(t, errC1, err)

	_, err = F.Pipe1(
		Do[cEnv](cState{}),
		ApEitherS[cEnv](lensX.Set, RES.Left[int](errC2)),
	)(cEnv{})
	assert.Equal(t, errC2, err)

	_, err = BindToEither[cEnv](F.Identity[cState])(RES.Left[cState](errC1))(cEnv{})
	assert.Equal(t, errC1, err)
}

func TestFilterOrElse_Success(t *testing.T) {
	filter := FilterOrElse[cEnv](N.MoreThan(0), func(a int) error { return errC1 })
	v, err := filter(Of[cEnv](3))(cEnv{})
	assert.NoError(t, err)
	assert.Equal(t, 3, v)
}

func TestFilterOrElse_Failure(t *testing.T) {
	filter := FilterOrElse[cEnv](N.MoreThan(0), func(a int) error { return errC1 })
	v, err := filter(Of[cEnv](-3))(cEnv{})
	assert.Equal(t, errC1, err)
	assert.Equal(t, 0, v)

	_, err = filter(Left[cEnv, int](errC2))(cEnv{})
	assert.Equal(t, errC2, err)
}

func TestPromap_Success(t *testing.T) {
	rr := Asks(func(e cEnv) int { return e.Base })
	v, err := Promap(func(s string) cEnv { n, _ := strconv.Atoi(s); return cEnv{Base: n} }, strconv.Itoa)(rr)("41")
	assert.NoError(t, err)
	assert.Equal(t, "41", v)
	_, err = Promap(func(s string) cEnv { return cEnv{} }, strconv.Itoa)(Left[cEnv, int](errC1))("x")
	assert.Equal(t, errC1, err)
}

func TestFlap_Success(t *testing.T) {
	v, err := Flap[cEnv, int](3)(Of[cEnv](N.Mul(2)))(cEnv{})
	assert.NoError(t, err)
	assert.Equal(t, 6, v)
	_, err = Flap[cEnv, int](3)(Left[cEnv, func(int) int](errC1))(cEnv{})
	assert.Equal(t, errC1, err)
}

func TestChainOptionK_Failure(t *testing.T) {
	onNone := func() error { return errC1 }
	some := func(a int) (int, bool) { return a, a > 0 }
	_, err := ChainOptionK[cEnv, int, int](onNone)(some)(Left[cEnv, int](errC2))(cEnv{})
	assert.Equal(t, errC2, err)
	v, err := ChainOptionK[cEnv, int, int](onNone)(some)(Of[cEnv](-1))(cEnv{})
	assert.Equal(t, errC1, err)
	assert.Equal(t, 0, v)
	v, err = ChainOptionK[cEnv, int, int](onNone)(some)(Of[cEnv](2))(cEnv{})
	assert.NoError(t, err)
	assert.Equal(t, 2, v)
}

func TestChainReaderK_Failure(t *testing.T) {
	called := false
	f := func(a int) (int, error) { called = true; return a, nil }
	_, err := MonadChainReaderK(Left[cEnv, int](errC1), f)(cEnv{})
	assert.Equal(t, errC1, err)
	assert.False(t, called)
}

func TestAp_EdgeCases(t *testing.T) {
	t.Run("function evaluated before value; value skipped on function error", func(t *testing.T) {
		var log []string
		_, err := MonadAp(recorder[func(int) int](&log, "fab", nil, errC1), recorder(&log, "fa", 1, nil))(cEnv{})
		assert.Equal(t, errC1, err)
		assert.Equal(t, []string{"fab"}, log)

		log = nil
		v, err := MonadAp(recorder(&log, "fab", N.Add(1), nil), recorder(&log, "fa", 1, nil))(cEnv{})
		assert.NoError(t, err)
		assert.Equal(t, 2, v)
		assert.Equal(t, []string{"fab", "fa"}, log)

		log = nil
		_, err = MonadAp(recorder(&log, "fab", N.Add(1), nil), recorder(&log, "fa", 0, errC2))(cEnv{})
		assert.Equal(t, errC2, err)
	})
}

func TestLaziness_EdgeCases(t *testing.T) {
	t.Run("no effect at construction, one effect per run", func(t *testing.T) {
		var log []string
		rr := F.Pipe4(
			recorder(&log, "a", 1, nil),
			Map[cEnv](N.Add(1)),
			Chain(func(a int) ReaderResult[cEnv, int] { return recorder(&log, "b", a*10, nil) }),
			ChainFirstLeft[int](func(err error) ReaderResult[cEnv, int] { return recorder(&log, "never", 0, nil) }),
			OrElse(func(err error) ReaderResult[cEnv, int] { return recorder(&log, "never", 0, nil) }),
		)
		assert.Empty(t, log)
		v, err := rr(cEnv{})
		assert.NoError(t, err)
		assert.Equal(t, 20, v)
		assert.Equal(t, []string{"a", "b"}, log)
	})
	t.Run("short-circuits on error", func(t *testing.T) {
		var log []string
		v, err := F.Pipe2(
			recorder(&log, "a", 1, errC1),
			Chain(func(a int) ReaderResult[cEnv, int] { return recorder(&log, "b", a, nil) }),
			Map[cEnv](N.Add(1)),
		)(cEnv{})
		assert.Equal(t, errC1, err)
		assert.Equal(t, 0, v)
		assert.Equal(t, []string{"a"}, log)
	})
	t.Run("alt evaluates second lazily", func(t *testing.T) {
		calls := 0
		second := func() ReaderResult[cEnv, int] { calls++; return Of[cEnv](2) }
		alt := Alt(second)
		v, _ := alt(Of[cEnv](1))(cEnv{})
		assert.Equal(t, 1, v)
		assert.Equal(t, 0, calls)
		v, _ = alt(Left[cEnv, int](errC1))(cEnv{})
		assert.Equal(t, 2, v)
		assert.Equal(t, 1, calls)
	})
}

func TestErrorChannel_Success(t *testing.T) {
	wrap := func(err error) error { return errors.Join(errC2, err) }
	v, err := BiMap[cEnv](wrap, N.Add(1))(Of[cEnv](1))(cEnv{})
	assert.NoError(t, err)
	assert.Equal(t, 2, v)
	v, err = BiMap[cEnv](wrap, N.Add(1))(Left[cEnv, int](errC1))(cEnv{})
	assert.ErrorIs(t, err, errC1)
	assert.ErrorIs(t, err, errC2)
	assert.Equal(t, 0, v)

	_, err = MapLeft[cEnv, int](wrap)(Left[cEnv, int](errC1))(cEnv{})
	assert.ErrorIs(t, err, errC2)

	var seen error
	v, err = ChainFirstLeft[int](func(e error) ReaderResult[cEnv, string] {
		seen = e
		return Left[cEnv, string](errC2)
	})(Left[cEnv, int](errC1))(cEnv{})
	assert.Equal(t, errC1, err)
	assert.Equal(t, errC1, seen)
	assert.Equal(t, 0, v)

	v, err = OrLeft[int](func(e error) reader.Reader[cEnv, error] {
		return func(c cEnv) error { return errors.New(strconv.Itoa(c.Base)) }
	})(Left[cEnv, int](errC1))(cEnv{Base: 5})
	assert.EqualError(t, err, "5")
	assert.Equal(t, 0, v)

	v, err = OrElse(func(e error) ReaderResult[cEnv, int] {
		return Asks(func(c cEnv) int { return c.Base })
	})(Left[cEnv, int](errC1))(cEnv{Base: 6})
	assert.NoError(t, err)
	assert.Equal(t, 6, v)
}

func TestFold_Success(t *testing.T) {
	fold := Fold(
		func(e error) reader.Reader[cEnv, string] {
			return func(c cEnv) string { return e.Error() + strconv.Itoa(c.Base) }
		},
		func(a int) reader.Reader[cEnv, string] {
			return func(c cEnv) string { return strconv.Itoa(a + c.Base) }
		},
	)
	assert.Equal(t, "11", fold(Of[cEnv](1))(cEnv{Base: 10}))
	assert.Equal(t, "c110", fold(Left[cEnv, int](errC1))(cEnv{Base: 10}))
	assert.Equal(t, 10, GetOrElse(func(e error) reader.Reader[cEnv, int] { return func(c cEnv) int { return c.Base } })(Left[cEnv, int](errC1))(cEnv{Base: 10}))
}

func TestFlip_Success(t *testing.T) {
	type r1 = string
	f := func(a int) ReaderResult[r1, string] {
		return func(s r1) (string, error) { return s + strconv.Itoa(a), nil }
	}
	rr := Asks(func(c cEnv) int { return c.Base })
	v, err := Traverse[cEnv](f)(rr)("x")(cEnv{Base: 3})
	assert.NoError(t, err)
	assert.Equal(t, "x3", v)

	_, err = Traverse[cEnv](f)(Left[cEnv, int](errC1))("x")(cEnv{})
	assert.Equal(t, errC1, err)

	v, err = TraverseReader[cEnv](func(a int) reader.Reader[r1, string] {
		return func(s r1) string { return s + strconv.Itoa(a) }
	})(rr)("y")(cEnv{Base: 4})
	assert.NoError(t, err)
	assert.Equal(t, "y4", v)
}

func TestFromPredicate_Success(t *testing.T) {
	calls := 0
	pred := func(a int) bool { calls++; return a > 0 }
	k := FromPredicate[cEnv](pred, func(a int) error { return errC1 })
	pos := k(1)
	assert.Equal(t, 1, calls)
	v, err := pos(cEnv{})
	assert.NoError(t, err)
	assert.Equal(t, 1, v)
	v, err = k(-1)(cEnv{})
	assert.Equal(t, errC1, err)
	assert.Equal(t, 0, v)
}

func TestCurryFrom_Success(t *testing.T) {
	f2 := func(c cEnv, a int, b int) (int, error) { return c.Base + a + b, nil }
	f3 := func(c cEnv, a int, b int, d int) (int, error) { return c.Base + a + b + d, nil }
	v, _ := Curry2(f2)(1)(2)(cEnv{Base: 10})
	assert.Equal(t, 13, v)
	v, _ = Curry3(f3)(1)(2)(3)(cEnv{Base: 10})
	assert.Equal(t, 16, v)
	v, _ = From2(f2)(1, 2)(cEnv{Base: 10})
	assert.Equal(t, 13, v)
	v, _ = From3(f3)(1, 2, 3)(cEnv{Base: 10})
	assert.Equal(t, 16, v)
	v, _ = Uncurry2(Curry2(f2))(cEnv{Base: 10}, 1, 2)
	assert.Equal(t, 13, v)
	v, _ = Uncurry3(Curry3(f3))(cEnv{Base: 10}, 1, 2, 3)
	assert.Equal(t, 16, v)
}

func TestMonadVariants_Success(t *testing.T) {
	wrap := func(err error) error { return errors.Join(errC2, err) }
	v, err := MonadChainEitherK(Of[cEnv](1), func(a int) RES.Result[string] { return RES.Of(strconv.Itoa(a)) })(cEnv{})
	assert.NoError(t, err)
	assert.Equal(t, "1", v)
	_, err = MonadChainEitherK(Of[cEnv](1), func(a int) RES.Result[string] { return RES.Left[string](errC1) })(cEnv{})
	assert.Equal(t, errC1, err)

	n, err := MonadBiMap(Of[cEnv](1), wrap, N.Add(1))(cEnv{})
	assert.NoError(t, err)
	assert.Equal(t, 2, n)
	_, err = MonadBiMap(Left[cEnv, int](errC1), wrap, N.Add(1))(cEnv{})
	assert.ErrorIs(t, err, errC2)

	n, err = MonadMapLeft(Of[cEnv](1), wrap)(cEnv{})
	assert.NoError(t, err)
	assert.Equal(t, 1, n)
	_, err = MonadMapLeft(Left[cEnv, int](errC1), wrap)(cEnv{})
	assert.ErrorIs(t, err, errC1)
	assert.ErrorIs(t, err, errC2)
}
