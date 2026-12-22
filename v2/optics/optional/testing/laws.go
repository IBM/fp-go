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

// Package testing provides law based test helpers for Optional optics.
package testing

import (
	"testing"

	E "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/common"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

// OptionalSetGet tests the law
//
// GetOption(s) = Some(_) implies GetOption(Set(a)(s)) = Some(a)
//
// If GetOption(s) returns None the law holds vacuously.
func OptionalSetGet[S, A any](
	t *testing.T,
	eqa E.Eq[A],
) func(o common.Optional[S, A]) func(s S, a A) bool {
	eqoa := O.Eq(eqa)
	return func(o common.Optional[S, A]) func(s S, a A) bool {
		return func(s S, a A) bool {
			return O.IsNone(o.GetOption(s)) ||
				assert.True(t, eqoa.Equals(o.GetOption(o.Set(a)(s)), O.Of(a)), "Optional getOption(set(a)(s)) = some(a)")
		}
	}
}

// OptionalGetSet tests the law
//
// GetOption(s) = Some(a) implies Set(a)(s) = s
//
// i.e. setting the value that is already present is the identity.
func OptionalGetSet[S, A any](
	t *testing.T,
	eqs E.Eq[S],
) func(o common.Optional[S, A]) func(s S) bool {
	return func(o common.Optional[S, A]) func(s S) bool {
		return func(s S) bool {
			return F.Pipe1(
				o.GetOption(s),
				O.Fold(
					F.Constant(true),
					func(a A) bool {
						return assert.True(t, eqs.Equals(o.Set(a)(s), s), "Optional set(getOption(s))(s) = s")
					},
				),
			)
		}
	}
}

// OptionalSetSet tests the law
//
// Set(b)(Set(a)(s)) = Set(b)(s)
func OptionalSetSet[S, A any](
	t *testing.T,
	eqs E.Eq[S],
) func(o common.Optional[S, A]) func(s S, a, b A) bool {
	return func(o common.Optional[S, A]) func(s S, a, b A) bool {
		return func(s S, a, b A) bool {
			return assert.True(t, eqs.Equals(o.Set(b)(o.Set(a)(s)), o.Set(b)(s)), "Optional set(b)(set(a)(s)) = set(b)(s)")
		}
	}
}

// OptionalNoOp tests the law
//
// GetOption(s) = None implies Set(a)(s) = s
//
// This law holds for optionals whose setter is a no-op when the focus is absent
// (e.g. array index optionals). It is not part of AssertLaws because some optionals
// (e.g. record key optionals) insert the value when it is absent.
func OptionalNoOp[S, A any](
	t *testing.T,
	eqs E.Eq[S],
) func(o common.Optional[S, A]) func(s S, a A) bool {
	return func(o common.Optional[S, A]) func(s S, a A) bool {
		return func(s S, a A) bool {
			return O.IsSome(o.GetOption(s)) ||
				assert.True(t, eqs.Equals(o.Set(a)(s), s), "Optional getOption(s) = none => set(a)(s) = s")
		}
	}
}

// AssertLaws tests the optional laws
//
// GetOption(s) = Some(_) implies GetOption(Set(a)(s)) = Some(a)
// GetOption(s) = Some(a) implies Set(a)(s) = s
// Set(b)(Set(a)(s)) = Set(b)(s)
func AssertLaws[S, A any](
	t *testing.T,
	eqa E.Eq[A],
	eqs E.Eq[S],
) func(o common.Optional[S, A]) func(s S, a, b A) bool {
	setGet := OptionalSetGet[S](t, eqa)
	getSet := OptionalGetSet[S, A](t, eqs)
	setSet := OptionalSetSet[S, A](t, eqs)
	return func(o common.Optional[S, A]) func(s S, a, b A) bool {
		sg := setGet(o)
		gs := getSet(o)
		ss := setSet(o)
		return func(s S, a, b A) bool {
			return sg(s, a) && gs(s) && ss(s, a, b)
		}
	}
}

// AssertStrictLaws tests the optional laws of AssertLaws plus the no-op law
//
// GetOption(s) = None implies Set(a)(s) = s
func AssertStrictLaws[S, A any](
	t *testing.T,
	eqa E.Eq[A],
	eqs E.Eq[S],
) func(o common.Optional[S, A]) func(s S, a, b A) bool {
	laws := AssertLaws(t, eqa, eqs)
	noOp := OptionalNoOp[S, A](t, eqs)
	return func(o common.Optional[S, A]) func(s S, a, b A) bool {
		l := laws(o)
		n := noOp(o)
		return func(s S, a, b A) bool {
			return l(s, a, b) && n(s, a)
		}
	}
}

// AssertComposeLaws tests the composition laws of optionals
//
// Compose(Id)(o) = o
// Compose(o)(Id) = o
// Compose(bd)(Compose(ab)(sa)) = Compose(Compose(bd)(ab))(sa)
//
// Equality of optionals is checked pointwise on the given source value s and
// focus value d, comparing GetOption and Set of both sides.
//
// Type Parameters:
//   - S: The source type of the outer optional
//   - A: The focus type of the outer optional
//   - B: The intermediate focus type
//   - D: The focus type of the innermost optional
//
// Parameters:
//   - t: The test context
//   - eqd: Equality for the innermost focus type
//   - eqs: Equality for the source type
//
// Returns:
//   - A function that takes three optionals and returns a predicate over a source and a focus value
func AssertComposeLaws[S, A, B, D any](
	t *testing.T,
	eqd E.Eq[D],
	eqs E.Eq[S],
) func(sa common.Optional[S, A], ab common.Optional[A, B], bd common.Optional[B, D]) func(s S, d D) bool {

	eqo := O.Eq(eqd)

	return func(sa common.Optional[S, A], ab common.Optional[A, B], bd common.Optional[B, D]) func(s S, d D) bool {

		left := common.OptionalComposeOptional[S](bd)(common.OptionalComposeOptional[S](ab)(sa))
		right := common.OptionalComposeOptional[S](common.OptionalComposeOptional[A](bd)(ab))(sa)
		leftID := common.OptionalComposeOptional[S](common.OptionalId[D]())(left)
		rightID := common.OptionalComposeOptional[S](left)(common.OptionalId[S]())

		same := func(msg string, o1, o2 common.Optional[S, D]) func(s S, d D) bool {
			return func(s S, d D) bool {
				return assert.True(t, eqo.Equals(o1.GetOption(s), o2.GetOption(s)), msg+" (GetOption)") &&
					assert.True(t, eqs.Equals(o1.Set(d)(s), o2.Set(d)(s)), msg+" (Set)")
			}
		}

		assoc := same("Optional composition is associative", left, right)
		lid := same("Optional Compose(Id)(o) = o", leftID, left)
		rid := same("Optional Compose(o)(Id) = o", rightID, left)

		return func(s S, d D) bool {
			return assoc(s, d) && lid(s, d) && rid(s, d)
		}
	}
}
