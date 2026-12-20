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
	"bytes"
	"errors"
	"log"
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/common"
	N "github.com/IBM/fp-go/v2/number"
	S "github.com/IBM/fp-go/v2/semigroup"
	"github.com/stretchr/testify/assert"
)

var (
	errA = errors.New("a")
	errB = errors.New("b")
)

func pairOf[A any](a A, err error) struct {
	V A
	E error
} {
	return struct {
		V A
		E error
	}{a, err}
}

func TestAp_EdgeCases(t *testing.T) {
	// function error takes precedence over value error
	v, err := Ap[int](1, errA)(N.Add(1), errB)
	assert.Equal(t, 0, v)
	assert.Equal(t, errB, err)
	v, err = Ap[int](1, errA)(N.Add(1), nil)
	assert.Equal(t, 0, v)
	assert.Equal(t, errA, err)
	v, err = Ap[int](1, nil)(N.Add(1), nil)
	assert.Equal(t, 2, v)
	assert.NoError(t, err)
}

func TestChainTo_EdgeCases(t *testing.T) {
	// the error of the constant takes precedence over the input error
	assert.Equal(t, pairOf(0, errB), pairOf(ChainTo[int](5, errB)(1, errA)))
	assert.Equal(t, pairOf(0, errB), pairOf(ChainTo[int](5, errB)(1, nil)))
	assert.Equal(t, pairOf(0, errA), pairOf(ChainTo[int](5, nil)(1, errA)))
	assert.Equal(t, pairOf(5, nil), pairOf(ChainTo[int](5, nil)(1, nil)))
}

func TestMapTo_EdgeCases(t *testing.T) {
	// MapTo keeps the constant value next to the error
	assert.Equal(t, pairOf(5, errA), pairOf(MapTo[int](5)(1, errA)))
	assert.Equal(t, pairOf(5, nil), pairOf(MapTo[int](5)(1, nil)))
}

func TestChainFirst_EdgeCases(t *testing.T) {
	calls := 0
	f := func(a int) (string, error) {
		calls++
		return Left[string](errB)
	}
	// value is kept next to the error of f
	assert.Equal(t, pairOf(1, errB), pairOf(ChainFirst(f)(1, nil)))
	assert.Equal(t, 1, calls)
	assert.Equal(t, pairOf(0, errA), pairOf(ChainFirst(f)(1, errA)))
	assert.Equal(t, 1, calls)
}

func TestBiMap_Failure(t *testing.T) {
	v, err := BiMap(F.Constant1[error](errB), strconv.Itoa)(1, errA)
	assert.Equal(t, "", v)
	assert.Equal(t, errB, err)
}

func TestChainOptionK_EdgeCases(t *testing.T) {
	calls := 0
	onNone := func() error {
		calls++
		return errB
	}
	half := func(n int) (int, bool) { return n / 2, n%2 == 0 }
	assert.Equal(t, pairOf(2, nil), pairOf(ChainOptionK[int, int](onNone)(half)(4, nil)))
	assert.Equal(t, 0, calls)
	assert.Equal(t, pairOf(0, errB), pairOf(ChainOptionK[int, int](onNone)(half)(3, nil)))
	assert.Equal(t, 1, calls)
	assert.Equal(t, pairOf(0, errA), pairOf(ChainOptionK[int, int](onNone)(half)(4, errA)))
	assert.Equal(t, 1, calls)
}

func TestFromOption_EdgeCases(t *testing.T) {
	calls := 0
	onNone := func() error {
		calls++
		return errA
	}
	assert.Equal(t, pairOf(1, nil), pairOf(FromOption[int](onNone)(1, true)))
	assert.Equal(t, 0, calls)
	assert.Equal(t, pairOf(0, errA), pairOf(FromOption[int](onNone)(1, false)))
	assert.Equal(t, 1, calls)
}

func TestFromPredicate_EdgeCases(t *testing.T) {
	p := FromPredicate(N.MoreThan(0), F.Constant1[int](errA))
	assert.Equal(t, pairOf(1, nil), pairOf(p(1)))
	assert.Equal(t, pairOf(0, errA), pairOf(p(-1)))
}

func TestFromNillable_EdgeCases(t *testing.T) {
	x := 1
	assert.Equal(t, pairOf(&x, nil), pairOf(FromNillable[int](errA)(&x)))
	assert.Equal(t, pairOf[*int](nil, errA), pairOf(FromNillable[int](errA)(nil)))
}

func TestToType_EdgeCases(t *testing.T) {
	calls := 0
	onError := func(x any) error {
		calls++
		return errA
	}
	assert.Equal(t, pairOf(1, nil), pairOf(ToType[int](onError)(1)))
	assert.Equal(t, 0, calls)
	assert.Equal(t, pairOf(0, errA), pairOf(ToType[int](onError)("x")))
	assert.Equal(t, 1, calls)
}

func TestReduce_EdgeCases(t *testing.T) {
	assert.Equal(t, 10, Reduce(func(b, a int) int { return b + a }, 10)(1, errA))
	assert.Equal(t, 11, Reduce(func(b, a int) int { return b + a }, 10)(1, nil))
}

func TestAlt_EdgeCases(t *testing.T) {
	calls := 0
	that := func() (int, error) {
		calls++
		return Of(2)
	}
	assert.Equal(t, pairOf(1, nil), pairOf(Alt(that)(1, nil)))
	assert.Equal(t, 0, calls)
	assert.Equal(t, pairOf(2, nil), pairOf(Alt(that)(1, errA)))
	assert.Equal(t, 1, calls)
}

func TestChainFirstLeft_EdgeCases(t *testing.T) {
	calls := 0
	f := func(e error) (string, error) {
		calls++
		return Of("ignored")
	}
	assert.Equal(t, pairOf(1, nil), pairOf(ChainFirstLeft[int](f)(1, nil)))
	assert.Equal(t, 0, calls)
	assert.Equal(t, pairOf(0, errA), pairOf(ChainFirstLeft[int](f)(1, errA)))
	assert.Equal(t, 1, calls)
	assert.Equal(t, pairOf(0, errA), pairOf(TapLeft[int](f)(1, errA)))
	assert.Equal(t, 2, calls)
}

func TestApS_EdgeCases(t *testing.T) {
	setter := func(t int) func(int) int { return N.Add(t) }
	// error of the value takes precedence over error of the context
	assert.Equal(t, pairOf(0, errA), pairOf(ApS(setter)(1, errA)(2, errB)))
	assert.Equal(t, pairOf(0, errB), pairOf(ApS(setter)(1, nil)(2, errB)))
	assert.Equal(t, pairOf(3, nil), pairOf(ApS(setter)(1, nil)(2, nil)))
}

func TestBind_EdgeCases(t *testing.T) {
	calls := 0
	setter := func(t int) func(int) int { return N.Add(t) }
	f := func(s int) (int, error) {
		calls++
		if s < 0 {
			return Left[int](errB)
		}
		return Of(s * 10)
	}
	assert.Equal(t, pairOf(22, nil), pairOf(Bind(setter, f)(2, nil)))
	assert.Equal(t, pairOf(0, errB), pairOf(Bind(setter, f)(-1, nil)))
	assert.Equal(t, 2, calls)
	assert.Equal(t, pairOf(0, errA), pairOf(Bind(setter, f)(2, errA)))
	assert.Equal(t, 2, calls)
}

func TestBindL_EdgeCases(t *testing.T) {
	type S struct{ X int }
	lens := L.MakeLens(func(s S) int { return s.X }, func(s S, x int) S { s.X = x; return s })
	calls := 0
	f := func(x int) (int, error) {
		calls++
		if x < 0 {
			return Left[int](errB)
		}
		return Of(x + 1)
	}
	// f is evaluated even for a failed context and its error takes precedence
	assert.Equal(t, pairOf(S{}, errB), pairOf(BindL(lens, f)(S{X: -1}, errA)))
	assert.Equal(t, 1, calls)
	assert.Equal(t, pairOf(S{}, errA), pairOf(BindL(lens, f)(S{X: 1}, errA)))
	assert.Equal(t, 2, calls)
	assert.Equal(t, pairOf(S{X: 2}, nil), pairOf(BindL(lens, f)(S{X: 1}, nil)))
}

func TestLetL_Failure(t *testing.T) {
	type S struct{ X int }
	lens := L.MakeLens(func(s S) int { return s.X }, func(s S, x int) S { s.X = x; return s })
	assert.Equal(t, pairOf(S{}, errA), pairOf(LetL(lens, N.Add(1))(S{X: 1}, errA)))
	assert.Equal(t, pairOf(S{X: 2}, nil), pairOf(LetL(lens, N.Add(1))(S{X: 1}, nil)))
	assert.Equal(t, pairOf(S{}, errA), pairOf(LetToL(lens, 5)(S{X: 1}, errA)))
}

func TestApV_EdgeCases(t *testing.T) {
	sg := S.MakeSemigroup(func(l, r error) error { return errors.Join(l, r) })
	v, err := ApV[int, int](sg)(1, errA)(N.Add(1), errB)
	assert.Equal(t, 0, v)
	assert.Equal(t, errors.Join(errB, errA).Error(), err.Error())
	assert.Equal(t, pairOf(0, errA), pairOf(ApV[int, int](sg)(1, errA)(N.Add(1), nil)))
	assert.Equal(t, pairOf(0, errB), pairOf(ApV[int, int](sg)(1, nil)(N.Add(1), errB)))
	assert.Equal(t, pairOf(2, nil), pairOf(ApV[int, int](sg)(1, nil)(N.Add(1), nil)))
}

func TestEq_EdgeCases(t *testing.T) {
	eq := FromStrictEquals[int]()
	assert.True(t, eq(1, nil)(1, nil))
	assert.False(t, eq(1, nil)(2, nil))
	assert.False(t, eq(1, nil)(1, errA))
	assert.False(t, eq(1, errA)(1, nil))
	assert.True(t, eq(1, errA)(2, errA))
	assert.False(t, eq(1, errA)(1, errB))
}

func TestWithResource_EdgeCases(t *testing.T) {
	var events []string
	create := func(err error) func() (int, error) {
		return func() (int, error) {
			events = append(events, "create")
			return 1, err
		}
	}
	release := func(err error) Kleisli[int, any] {
		return func(int) (any, error) {
			events = append(events, "release")
			return nil, err
		}
	}
	use := func(err error) Kleisli[int, string] {
		return func(r int) (string, error) {
			events = append(events, "use")
			return strconv.Itoa(r), err
		}
	}

	events = nil
	assert.Equal(t, pairOf("1", nil), pairOf(WithResource[int, string](create(nil), release(nil))(use(nil))))
	assert.Equal(t, []string{"create", "use", "release"}, events)

	events = nil
	assert.Equal(t, pairOf("", errA), pairOf(WithResource[int, string](create(errA), release(nil))(use(nil))))
	assert.Equal(t, []string{"create"}, events)

	events = nil
	assert.Equal(t, pairOf("", errA), pairOf(WithResource[int, string](create(nil), release(errB))(use(errA))))
	assert.Equal(t, []string{"create", "use", "release"}, events)

	events = nil
	assert.Equal(t, pairOf("", errB), pairOf(WithResource[int, string](create(nil), release(errB))(use(nil))))
	assert.Equal(t, []string{"create", "use", "release"}, events)
}

func TestTraverse_Success(t *testing.T) {
	// traverse into a slice as the outer applicative
	type pr = struct {
		V int
		E error
	}
	mof := func(a int, err error) []pr { return []pr{{a, err}} }
	mmap := func(f Kleisli[int, int]) func([]int) []pr {
		return func(as []int) []pr {
			res := make([]pr, len(as))
			for i, a := range as {
				res[i] = pairOf(f(a))
			}
			return res
		}
	}
	dup := func(a int) []int { return []int{a, a + 1} }
	assert.Equal(t, []pr{{1, nil}, {2, nil}}, Traverse[int, int, []int](mof, mmap)(dup)(1, nil))
	assert.Equal(t, []pr{{0, errA}}, Traverse[int, int, []int](mof, mmap)(dup)(1, errA))
	assert.Equal(t, []pr{{1, nil}, {2, nil}}, Sequence[int, []int](mof, mmap)([]int{1, 2}, nil))
	assert.Equal(t, []pr{{0, errA}}, Sequence[int, []int](mof, mmap)(nil, errA))
}

func TestCurry_Success(t *testing.T) {
	f2 := func(a, b int) (int, error) { return a - b, nil }
	f3 := func(a, b, c int) (int, error) { return a - b - c, nil }
	f4 := func(a, b, c, d int) (int, error) { return a - b - c - d, nil }
	assert.Equal(t, pairOf(1, nil), pairOf(Curry0(func() (int, error) { return Of(1) })()))
	assert.Equal(t, pairOf(0, errA), pairOf(Curry1(func(int) (int, error) { return Left[int](errA) })(1)))
	assert.Equal(t, pairOf(1, nil), pairOf(Curry2(f2)(3)(2)))
	assert.Equal(t, pairOf(0, nil), pairOf(Curry3(f3)(3)(2)(1)))
	assert.Equal(t, pairOf(-1, nil), pairOf(Curry4(f4)(3)(2)(1)(1)))
	assert.Equal(t, pairOf(1, nil), pairOf(Uncurry0(Curry0(func() (int, error) { return Of(1) }))()))
	assert.Equal(t, pairOf(4, nil), pairOf(Uncurry1(Right[int])(4)))
	assert.Equal(t, pairOf(1, nil), pairOf(Uncurry2(Curry2(f2))(3, 2)))
	assert.Equal(t, pairOf(0, nil), pairOf(Uncurry3(Curry3(f3))(3, 2, 1)))
	assert.Equal(t, pairOf(-1, nil), pairOf(Uncurry4(Curry4(f4))(3, 2, 1, 1)))
}

func TestPipeFlow_Success(t *testing.T) {
	inc := Map(N.Add(1))
	assert.Equal(t, pairOf(1, nil), pairOf(Pipe1(1, Right[int])))
	assert.Equal(t, pairOf(2, nil), pairOf(Pipe2(1, Right[int], inc)))
	assert.Equal(t, pairOf(3, nil), pairOf(Pipe3(1, Right[int], inc, inc)))
	assert.Equal(t, pairOf(4, nil), pairOf(Pipe4(1, Right[int], inc, inc, inc)))
	assert.Equal(t, pairOf(5, nil), pairOf(Pipe5(1, Right[int], inc, inc, inc, inc)))
	assert.Equal(t, pairOf(2, nil), pairOf(Flow1(inc)(1, nil)))
	assert.Equal(t, pairOf(3, nil), pairOf(Flow2(inc, inc)(1, nil)))
	assert.Equal(t, pairOf(4, nil), pairOf(Flow3(inc, inc, inc)(1, nil)))
	assert.Equal(t, pairOf(5, nil), pairOf(Flow4(inc, inc, inc, inc)(1, nil)))
	assert.Equal(t, pairOf(6, nil), pairOf(Flow5(inc, inc, inc, inc, inc)(1, nil)))
	assert.Equal(t, pairOf(0, errA), pairOf(Flow5(inc, inc, inc, inc, inc)(1, errA)))
}

func TestTypeClasses_Success(t *testing.T) {
	assert.Equal(t, pairOf(1, nil), pairOf(MakePointed[int]().Of(1)))
	assert.Equal(t, pairOf("1", nil), pairOf(MakeFunctor[int, string]().Map(strconv.Itoa)(1, nil)))
	m := MakeMonad[int, string]()
	assert.Equal(t, pairOf(1, nil), pairOf(m.Of(1)))
	assert.Equal(t, pairOf("1", nil), pairOf(m.Map(strconv.Itoa)(1, nil)))
	assert.Equal(t, pairOf("1", nil), pairOf(m.Chain(func(n int) (string, error) { return Of(strconv.Itoa(n)) })(1, nil)))
	assert.Equal(t, pairOf("1", nil), pairOf(m.Ap(1, nil)(strconv.Itoa, nil)))
	assert.Equal(t, pairOf("", errA), pairOf(m.Ap(1, errA)(strconv.Itoa, nil)))
}

func TestLogger_EdgeCases(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)
	assert.Equal(t, pairOf(1, nil), pairOf(Logger[int](logger)("ok")(1, nil)))
	assert.Equal(t, pairOf(1, errA), pairOf(Logger[int](logger)("ko")(1, errA)))
	assert.Equal(t, "ok: 1\nko: a\n", buf.String())
}

func TestToString_EdgeCases(t *testing.T) {
	assert.Equal(t, "Right[int](1)", ToString(1, nil))
	assert.Equal(t, "Left(a)", ToString(1, errA))
}

func TestGetOrElse_EdgeCases(t *testing.T) {
	assert.Equal(t, 1, GetOrElse(F.Constant1[error](0))(1, nil))
	assert.Equal(t, 0, GetOrElse(F.Constant1[error](0))(1, errA))
}
