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

// Package testing provides law helpers for prisms.
package testing

import (
	"testing"

	E "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	C "github.com/IBM/fp-go/v2/internal/common"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

// PrismReviewPreview tests the law:
// GetOption(ReverseGet(a)) = Some(a)
//
// Type Parameters:
//   - S: The source type of the prism
//   - A: The focus type of the prism
//
// Parameters:
//   - t: The test context
//   - eqa: Equality for the focus type
//
// Returns:
//   - A function that takes a prism and returns a predicate over a focus value
func PrismReviewPreview[S, A any](
	t *testing.T,
	eqa E.Eq[A],
) func(p C.Prism[S, A]) func(a A) bool {

	eqo := O.Eq(eqa)

	return func(p C.Prism[S, A]) func(a A) bool {

		return func(a A) bool {
			return assert.True(t, eqo.Equals(p.GetOption(p.ReverseGet(a)), O.Some(a)), "Prism GetOption(ReverseGet(a)) = Some(a)")
		}
	}
}

// PrismPreviewReview tests the law:
// GetOption(s) = Some(a) implies ReverseGet(a) = s
//
// The law holds trivially if GetOption(s) is None.
//
// Type Parameters:
//   - S: The source type of the prism
//   - A: The focus type of the prism
//
// Parameters:
//   - t: The test context
//   - eqs: Equality for the source type
//
// Returns:
//   - A function that takes a prism and returns a predicate over a source value
func PrismPreviewReview[S, A any](
	t *testing.T,
	eqs E.Eq[S],
) func(p C.Prism[S, A]) func(s S) bool {

	return func(p C.Prism[S, A]) func(s S) bool {

		return func(s S) bool {
			return F.Pipe2(
				s,
				p.GetOption,
				O.Fold(
					F.Constant(true),
					func(a A) bool {
						return assert.True(t, eqs.Equals(p.ReverseGet(a), s), "Prism GetOption(s) = Some(a) => ReverseGet(a) = s")
					},
				),
			)
		}
	}
}

// AssertLaws tests the prism laws
//
// GetOption(ReverseGet(a)) = Some(a)
// GetOption(s) = Some(a) implies ReverseGet(a) = s
//
// Type Parameters:
//   - S: The source type of the prism
//   - A: The focus type of the prism
//
// Parameters:
//   - t: The test context
//   - eqa: Equality for the focus type
//   - eqs: Equality for the source type
//
// Returns:
//   - A function that takes a prism and returns a predicate over a source and a focus value
func AssertLaws[S, A any](
	t *testing.T,
	eqa E.Eq[A],
	eqs E.Eq[S],
) func(p C.Prism[S, A]) func(s S, a A) bool {

	reviewPreview := PrismReviewPreview[S](t, eqa)
	previewReview := PrismPreviewReview[S, A](t, eqs)

	return func(p C.Prism[S, A]) func(s S, a A) bool {

		rp := reviewPreview(p)
		pr := previewReview(p)

		return func(s S, a A) bool {
			return rp(a) && pr(s)
		}
	}
}

// AssertComposeLaws tests the composition laws of prisms
//
// Compose(Id)(p) = p
// Compose(p)(Id) = p
// Compose(bd)(Compose(ab)(sa)) = Compose(Compose(bd)(ab))(sa)
//
// Equality of prisms is checked pointwise on the given source value s and
// focus value d, comparing GetOption and ReverseGet of both sides.
//
// Type Parameters:
//   - S: The source type of the outer prism
//   - A: The focus type of the outer prism
//   - B: The intermediate focus type
//   - D: The focus type of the innermost prism
//
// Parameters:
//   - t: The test context
//   - eqd: Equality for the innermost focus type
//   - eqs: Equality for the source type
//
// Returns:
//   - A function that takes three prisms and returns a predicate over a source and a focus value
func AssertComposeLaws[S, A, B, D any](
	t *testing.T,
	eqd E.Eq[D],
	eqs E.Eq[S],
) func(sa C.Prism[S, A], ab C.Prism[A, B], bd C.Prism[B, D]) func(s S, d D) bool {

	eqo := O.Eq(eqd)

	return func(sa C.Prism[S, A], ab C.Prism[A, B], bd C.Prism[B, D]) func(s S, d D) bool {

		left := C.PrismComposePrism[S](bd)(C.PrismComposePrism[S](ab)(sa))
		right := C.PrismComposePrism[S](C.PrismComposePrism[A](bd)(ab))(sa)
		leftID := C.PrismComposePrism[S](C.PrismId[D]())(left)
		rightID := C.PrismComposePrism[S](left)(C.PrismId[S]())

		same := func(msg string, p1, p2 C.Prism[S, D]) func(s S, d D) bool {
			return func(s S, d D) bool {
				return assert.True(t, eqo.Equals(p1.GetOption(s), p2.GetOption(s)), msg+" (GetOption)") &&
					assert.True(t, eqs.Equals(p1.ReverseGet(d), p2.ReverseGet(d)), msg+" (ReverseGet)")
			}
		}

		assoc := same("Prism composition is associative", left, right)
		lid := same("Prism Compose(Id)(p) = p", leftID, left)
		rid := same("Prism Compose(p)(Id) = p", rightID, left)

		return func(s S, d D) bool {
			return assoc(s, d) && lid(s, d) && rid(s, d)
		}
	}
}
