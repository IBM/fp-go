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

package iso

import (
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/IBM/fp-go/v2/array/nonempty"
	E "github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	C "github.com/IBM/fp-go/v2/internal/common"
	"github.com/IBM/fp-go/v2/lazy"
	N "github.com/IBM/fp-go/v2/number"
	IT "github.com/IBM/fp-go/v2/optics/iso/testing"
	O "github.com/IBM/fp-go/v2/option"
	P "github.com/IBM/fp-go/v2/pair"
	"github.com/stretchr/testify/assert"
)

func deepEq[T any]() Eq[T] {
	return eq.FromEquals(func(x, y T) bool { return reflect.DeepEqual(x, y) })
}

func strictEq[T comparable]() Eq[T] {
	return eq.FromStrictEquals[T]()
}

// TestIsoLaws_Success checks Get(ReverseGet(a)) = a and ReverseGet(Get(s)) = s for the predefined isos.
func TestIsoLaws_Success(t *testing.T) {
	t.Run("UTF8String", func(t *testing.T) {
		laws := IT.AssertLaws(t, strictEq[string](), deepEq[[]byte]())(UTF8String())
		assert.True(t, laws([]byte("héllo"), "wörld"))
	})

	t.Run("Lines", func(t *testing.T) {
		laws := IT.AssertLaws(t, strictEq[string](), deepEq[[]string]())(Lines())
		assert.True(t, laws([]string{"a", "b", ""}, "x\ny"))
	})

	t.Run("UnixMilli", func(t *testing.T) {
		laws := IT.AssertLaws(t, eq.FromEquals(time.Time.Equal), strictEq[int64]())(UnixMilli())
		assert.True(t, laws(1700000000123, time.UnixMilli(42)))
	})

	t.Run("NanoDuration and SecondsDuration", func(t *testing.T) {
		nano := IT.AssertLaws(t, strictEq[time.Duration](), strictEq[int64]())(NanoDuration())
		secs := IT.AssertLaws(t, strictEq[time.Duration](), strictEq[int]())(SecondsDuration())
		for i := range 5 {
			assert.True(t, nano(int64(i*7), time.Duration(i)*time.Millisecond))
			assert.True(t, secs(i-2, time.Duration(i)*time.Minute))
		}
	})

	t.Run("Add and Sub", func(t *testing.T) {
		add := IT.AssertLaws(t, strictEq[int](), strictEq[int]())(Add(3))
		sub := IT.AssertLaws(t, strictEq[float64](), strictEq[float64]())(Sub(1.5))
		for i := range 5 {
			assert.True(t, add(i, i*2))
			assert.True(t, sub(float64(i), float64(i)/2))
		}
	})

	t.Run("SwapPair and SwapEither", func(t *testing.T) {
		pairs := IT.AssertLaws(t, deepEq[Pair[string, int]](), deepEq[Pair[int, string]]())(SwapPair[int, string]())
		assert.True(t, pairs(P.MakePair(1, "a"), P.MakePair("b", 2)))
		eithers := IT.AssertLaws(t, deepEq[Either[int, string]](), deepEq[Either[string, int]]())(SwapEither[string, int]())
		assert.True(t, eithers(E.Left[int]("e"), E.Right[int]("r")))
		assert.True(t, eithers(E.Right[string](1), E.Left[string](2)))
	})

	t.Run("ReverseArray and EmptyToNil", func(t *testing.T) {
		rev := IT.AssertLaws(t, deepEq[[]int](), deepEq[[]int]())(ReverseArray[int]())
		assert.True(t, rev([]int{1, 2, 3}, []int{4, 5}))
		e2n := IT.AssertLaws(t, deepEq[[]int](), deepEq[[]int]())(EmptyToNil[int]())
		assert.True(t, e2n([]int{1}, []int{2}))
		assert.True(t, e2n(nil, nil))
	})

	t.Run("Head", func(t *testing.T) {
		laws := IT.AssertLaws(t, deepEq[NonEmptyArray[int]](), strictEq[int]())(Head[int]())
		assert.True(t, laws(5, nonempty.Of(6)))
	})

	t.Run("FromStrictEquals", func(t *testing.T) {
		laws := IT.AssertLaws(t, strictEq[bool](), strictEq[string]())(FromStrictEquals(lazy.Of("off"), lazy.Of("on")))
		assert.True(t, laws("on", true))
		assert.True(t, laws("off", false))
	})

	t.Run("Negate", func(t *testing.T) {
		laws := IT.AssertLaws(t, strictEq[bool](), strictEq[bool]())(Negate())
		assert.True(t, laws(true, false))
		assert.True(t, laws(false, true))
	})

	t.Run("Ref and Deref", func(t *testing.T) {
		ptrEq := eq.FromEquals(func(x, y *int) bool { return *x == *y })
		ref := IT.AssertLaws(t, ptrEq, strictEq[int]())(Ref(lazy.Of(0)))
		deref := IT.AssertLaws(t, strictEq[int](), ptrEq)(Deref(lazy.Of(0)))
		assert.True(t, ref(1, F.Ref(2)))
		assert.True(t, deref(F.Ref(3), 4))
	})

	t.Run("ToNillable and FromNillable", func(t *testing.T) {
		ptrEq := eq.FromEquals(func(x, y *int) bool { return (x == nil && y == nil) || (x != nil && y != nil && *x == *y) })
		to := IT.AssertLaws(t, ptrEq, O.FromStrictEquals[int]())(ToNillable[int]())
		from := IT.AssertLaws(t, O.FromStrictEquals[int](), ptrEq)(FromNillable[int]())
		assert.True(t, to(O.Some(1), F.Ref(2)))
		assert.True(t, to(O.None[int](), nil))
		assert.True(t, from(F.Ref(3), O.Some(4)))
		assert.True(t, from(nil, O.None[int]()))
	})

	t.Run("Id, Reverse and IMap", func(t *testing.T) {
		id := IT.AssertLaws(t, strictEq[int](), strictEq[int]())(Id[int]())
		rev := IT.AssertLaws(t, strictEq[int](), strictEq[int]())(Reverse(Add(2)))
		imap := IT.AssertLaws(t, strictEq[int](), strictEq[int]())(IMap[int](N.Mul(2), N.Div(2))(Add(1)))
		for i := range 5 {
			assert.True(t, id(i, i+1))
			assert.True(t, rev(i, i+1))
			assert.True(t, imap(i, i*2))
		}
	})
}

// TestIsoComposeLaws_Success checks identity, associativity and double reverse.
func TestIsoComposeLaws_Success(t *testing.T) {
	laws := IT.AssertComposeLaws[int64, time.Duration, time.Duration, time.Duration](t, strictEq[time.Duration](), strictEq[int64]())(
		NanoDuration(),
		Add(time.Second),
		Sub(time.Millisecond),
	)
	for i := range 5 {
		assert.True(t, laws(int64(i*1000), time.Duration(i)*time.Hour))
	}
}

// TestIsoDerived_Success characterises the derived isos against their primitive definitions.
func TestIsoDerived_Success(t *testing.T) {
	t.Run("Sub is Reverse of Add", func(t *testing.T) {
		for i := range 5 {
			assert.Equal(t, Reverse(Add(4)).Get(i), Sub(4).Get(i))
			assert.Equal(t, Reverse(Add(4)).ReverseGet(i), Sub(4).ReverseGet(i))
		}
	})

	t.Run("Deref falls back to zero for nil", func(t *testing.T) {
		assert.Equal(t, 9, Deref(lazy.Of(9)).Get(nil))
		assert.Equal(t, 9, Ref(lazy.Of(9)).ReverseGet(nil))
		assert.Equal(t, 1, *Deref(lazy.Of(9)).ReverseGet(1))
	})

	t.Run("EmptyToNil keeps non empty slices", func(t *testing.T) {
		as := []int{1}
		assert.Equal(t, as, EmptyToNil[int]().Get(as))
		assert.Nil(t, EmptyToNil[int]().Get([]int{}))
		assert.Nil(t, EmptyToNil[int]().ReverseGet([]int{}))
	})

	t.Run("FromEquals evaluates onTrue for comparison", func(t *testing.T) {
		i := FromEquals(lazy.Of(0), lazy.Of(1))(strictEq[int]())
		assert.True(t, i.Get(1))
		assert.False(t, i.Get(2))
		assert.Equal(t, 1, i.ReverseGet(true))
		assert.Equal(t, 0, i.ReverseGet(false))
	})
}

// TestIsoHelpers_Success characterises Unwrap, Wrap, To, From, Modify, IMap and AsLens.
func TestIsoHelpers_Success(t *testing.T) {
	i := MakeIso(strconv.Itoa, func(s string) int { n, _ := strconv.Atoi(s); return n })

	assert.Equal(t, "42", Unwrap[string](42)(i))
	assert.Equal(t, "42", To[string](42)(i))
	assert.Equal(t, 7, Wrap[int]("7")(i))
	assert.Equal(t, 7, From[int]("7")(i))
	assert.Equal(t, 10, Modify[int](func(s string) string { return s + "0" })(i)(1))

	m := IMap[int](func(s string) []byte { return []byte(s) }, func(b []byte) string { return string(b) })(i)
	assert.Equal(t, []byte("5"), m.Get(5))
	assert.Equal(t, 6, m.ReverseGet([]byte("6")))

	l := AsLens(i)
	assert.Equal(t, "3", l.Get(3))
	assert.Equal(t, 8, l.Set("8")(3))
}

// TestIsoComposePrism_Success characterises ComposePrism with the identity prism.
func TestIsoComposePrism_Success(t *testing.T) {
	p := ComposePrism[int](C.PrismId[int]())(Add(1))
	assert.Equal(t, O.Some(3), p.GetOption(2))
	assert.Equal(t, 1, p.ReverseGet(2))
}
