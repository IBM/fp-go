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

package testing

import (
	"testing"

	E "github.com/IBM/fp-go/v2/eq"
	L "github.com/IBM/fp-go/v2/internal/common"
	"github.com/stretchr/testify/assert"
)

// LensGet tests the law:
// get(set(a)(s)) = a
func LensGet[S, A any](
	t *testing.T,
	eqa E.Eq[A],
) func(l L.Lens[S, A]) func(s S, a A) bool {

	return func(l L.Lens[S, A]) func(s S, a A) bool {

		return func(s S, a A) bool {
			return assert.True(t, eqa.Equals(l.Get(l.Set(a)(s)), a), "Lens get(set(a)(s)) = a")
		}
	}
}

// LensSet tests the laws:
// set(get(s))(s) = s
// set(a)(set(a)(s)) = set(a)(s)
func LensSet[S, A any](
	t *testing.T,
	eqs E.Eq[S],
) func(l L.Lens[S, A]) func(s S, a A) bool {

	return func(l L.Lens[S, A]) func(s S, a A) bool {

		return func(s S, a A) bool {
			return assert.True(t, eqs.Equals(l.Set(l.Get(s))(s), s), "Lens set(get(s))(s) = s") && assert.True(t, eqs.Equals(l.Set(a)(l.Set(a)(s)), l.Set(a)(s)), "Lens set(a)(set(a)(s)) = set(a)(s)")
		}
	}
}

// AssertLaws tests the lens laws
//
// get(set(a)(s)) = a
// set(get(s))(s) = s
// set(a)(set(a)(s)) = set(a)(s)
func AssertLaws[S, A any](
	t *testing.T,
	eqa E.Eq[A],
	eqs E.Eq[S],
) func(l L.Lens[S, A]) func(s S, a A) bool {

	lenGet := LensGet[S](t, eqa)
	lenSet := LensSet[S, A](t, eqs)

	return func(l L.Lens[S, A]) func(s S, a A) bool {

		get := lenGet(l)
		set := lenSet(l)

		return func(s S, a A) bool {
			return get(s, a) && set(s, a)
		}
	}
}

// LensSetSet tests the law:
// set(a2)(set(a1)(s)) = set(a2)(s)
func LensSetSet[S, A any](
	t *testing.T,
	eqs E.Eq[S],
) func(l L.Lens[S, A]) func(s S, a1, a2 A) bool {

	return func(l L.Lens[S, A]) func(s S, a1, a2 A) bool {

		return func(s S, a1, a2 A) bool {
			return assert.True(t, eqs.Equals(l.Set(a2)(l.Set(a1)(s)), l.Set(a2)(s)), "Lens set(a2)(set(a1)(s)) = set(a2)(s)")
		}
	}
}

// AssertComposeLaws tests the laws of lens composition for an outer lens sa and an inner lens ab:
//
// the composition satisfies the lens laws (get-set, set-get, set-set)
// get(compose(ab)(sa)) = ab.get . sa.get
// set(b)(s) on the composition = sa.set(ab.set(b)(sa.get(s)))(s)
// compose(id)(sa) = sa (left identity)
// compose(ab)(id) = ab (right identity)
func AssertComposeLaws[S, A, B any](
	t *testing.T,
	eqa E.Eq[A],
	eqb E.Eq[B],
	eqs E.Eq[S],
) func(sa L.Lens[S, A], ab L.Lens[A, B]) func(s S, a A, b B) bool {

	lensLaws := AssertLaws[S, B](t, eqb, eqs)
	setSet := LensSetSet[S, B](t, eqs)

	return func(sa L.Lens[S, A], ab L.Lens[A, B]) func(s S, a A, b B) bool {

		sb := L.LensComposeLens[S](ab)(sa)
		leftID := L.LensComposeLens[S](L.LensId[A]())(sa)
		rightID := L.LensComposeLens[A](ab)(L.LensId[A]())

		return func(s S, a A, b B) bool {
			return lensLaws(sb)(s, b) &&
				setSet(sb)(s, b, ab.Get(sa.Get(s))) &&
				assert.True(t, eqb.Equals(sb.Get(s), ab.Get(sa.Get(s))), "Lens get(compose(ab)(sa)) = ab.get . sa.get") &&
				assert.True(t, eqs.Equals(sb.Set(b)(s), sa.Set(ab.Set(b)(sa.Get(s)))(s)), "Lens set(compose(ab)(sa)) = sa.set(ab.set(b)(sa.get(s)))(s)") &&
				assert.True(t, eqa.Equals(leftID.Get(s), sa.Get(s)), "Lens get(compose(id)(sa)) = sa.get") &&
				assert.True(t, eqs.Equals(leftID.Set(a)(s), sa.Set(a)(s)), "Lens set(compose(id)(sa)) = sa.set") &&
				assert.True(t, eqb.Equals(rightID.Get(a), ab.Get(a)), "Lens get(compose(ab)(id)) = ab.get") &&
				assert.True(t, eqa.Equals(rightID.Set(b)(a), ab.Set(b)(a)), "Lens set(compose(ab)(id)) = ab.set")
		}
	}
}
