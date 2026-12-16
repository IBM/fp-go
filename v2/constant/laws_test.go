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

package constant

import (
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	AT "github.com/IBM/fp-go/v2/internal/applicative/testing"
	FT "github.com/IBM/fp-go/v2/internal/functor/testing"
	MT "github.com/IBM/fp-go/v2/monoid/testing"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

func constEq[A any]() EQ.Eq[Const[string, A]] {
	return EQ.ContraMap(Unwrap[string, A])(EQ.FromStrictEquals[string]())
}

func monadAp[A, B any](fab Const[string, func(A) B], fa Const[string, A]) Const[string, B] {
	return MonadAp[string, A, B](S.Monoid)(fab, fa)
}

func panicking[A, B any](A) B {
	panic("Map must not call its function")
}

func TestConstLaws_Success(t *testing.T) {
	t.Run("functor laws", func(t *testing.T) {
		laws := FT.AssertLaws(t,
			constEq[int](),
			constEq[bool](),
			MonadMap[string, int, int],
			MonadMap[string, int, string],
			MonadMap[string, int, bool],
			MonadMap[string, string, bool],
			strconv.Itoa,
			S.IsNonEmpty,
		)
		for _, s := range []string{"", "a", "hello"} {
			assert.True(t, laws(Make[string, int](s)))
		}
	})

	t.Run("applicative laws", func(t *testing.T) {
		laws := AT.AssertLaws(t,
			constEq[int](),
			constEq[string](),
			constEq[bool](),

			Of[string, int](S.Monoid),
			Of[string, string](S.Monoid),

			Of[string, func(int) int](S.Monoid),
			Of[string, func(int) string](S.Monoid),
			Of[string, func(string) bool](S.Monoid),
			Of[string, func(func(int) string) string](S.Monoid),

			MonadMap[string, int, int],
			MonadMap[string, int, string],
			MonadMap[string, int, bool],
			MonadMap[string, string, bool],

			MonadMap[string, func(string) bool, func(func(int) string) func(int) bool],

			monadAp[int, int],
			monadAp[int, string],
			monadAp[string, bool],
			monadAp[int, bool],

			monadAp[func(int) string, string],
			monadAp[func(int) string, func(int) bool],

			strconv.Itoa,
			S.IsNonEmpty,
		)
		for i := range 3 {
			assert.True(t, laws(i))
		}
	})
}

func TestConstMap_EdgeCases(t *testing.T) {
	t.Run("Map ignores the function", func(t *testing.T) {
		fa := Make[string, int]("data")
		assert.Equal(t, "data", Unwrap(Map[string](panicking[int, string])(fa)))
		assert.Equal(t, "data", Unwrap(MonadMap(fa, panicking[int, bool])))
	})
}

func TestConstAp_Success(t *testing.T) {
	t.Run("Ap concatenates function value first", func(t *testing.T) {
		fab := Make[string, func(int) int]("f")
		fa := Make[string, int]("a")
		assert.Equal(t, "fa", Unwrap(monadAp(fab, fa)))
		assert.Equal(t, "fa", Unwrap(Ap[string, int, int](S.Monoid)(fa)(fab)))
	})

	t.Run("Ap is associative via the monoid", func(t *testing.T) {
		// Const[E, _] is isomorphic to E, so Ap must be the semigroup operation
		data := []string{"", "a", "b", "c"}
		for _, x := range data {
			for _, y := range data {
				for _, z := range data {
					fx := Make[string, func(int) func(int) int](x)
					fy := Make[string, int](y)
					fz := Make[string, int](z)
					left := monadAp(monadAp(fx, fy), fz)
					right := monadAp(MonadMap(fx, F.Identity[func(int) func(int) int]), Make[string, int](S.Monoid.Concat(y, z)))
					assert.Equal(t, Unwrap(left), Unwrap(right))
					assert.Equal(t, S.Monoid.Concat(S.Monoid.Concat(x, y), z), Unwrap(left))
				}
			}
		}
	})
}

func TestConstMonoid_Success(t *testing.T) {
	t.Run("constant monoid laws", func(t *testing.T) {
		assert.True(t, MT.AssertLaws(t, Monoid(42))([]int{42}))
	})
}
