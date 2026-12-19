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

// Package testing provides law helpers for isomorphisms.
package testing

import (
	"testing"

	E "github.com/IBM/fp-go/v2/eq"
	C "github.com/IBM/fp-go/v2/internal/common"
	"github.com/stretchr/testify/assert"
)

// IsoGetReverseGet tests the law:
// Get(ReverseGet(a)) = a
//
// Type Parameters:
//   - S: The source type of the iso
//   - A: The target type of the iso
//
// Parameters:
//   - t: The test context
//   - eqa: Equality for the target type
//
// Returns:
//   - A function that takes an iso and returns a predicate over a target value
func IsoGetReverseGet[S, A any](
	t *testing.T,
	eqa E.Eq[A],
) func(i C.Iso[S, A]) func(a A) bool {

	return func(i C.Iso[S, A]) func(a A) bool {

		return func(a A) bool {
			return assert.True(t, eqa.Equals(i.Get(i.ReverseGet(a)), a), "Iso Get(ReverseGet(a)) = a")
		}
	}
}

// IsoReverseGetGet tests the law:
// ReverseGet(Get(s)) = s
//
// Type Parameters:
//   - S: The source type of the iso
//   - A: The target type of the iso
//
// Parameters:
//   - t: The test context
//   - eqs: Equality for the source type
//
// Returns:
//   - A function that takes an iso and returns a predicate over a source value
func IsoReverseGetGet[S, A any](
	t *testing.T,
	eqs E.Eq[S],
) func(i C.Iso[S, A]) func(s S) bool {

	return func(i C.Iso[S, A]) func(s S) bool {

		return func(s S) bool {
			return assert.True(t, eqs.Equals(i.ReverseGet(i.Get(s)), s), "Iso ReverseGet(Get(s)) = s")
		}
	}
}

// AssertLaws tests the iso laws
//
// Get(ReverseGet(a)) = a
// ReverseGet(Get(s)) = s
//
// Type Parameters:
//   - S: The source type of the iso
//   - A: The target type of the iso
//
// Parameters:
//   - t: The test context
//   - eqa: Equality for the target type
//   - eqs: Equality for the source type
//
// Returns:
//   - A function that takes an iso and returns a predicate over a source and a target value
func AssertLaws[S, A any](
	t *testing.T,
	eqa E.Eq[A],
	eqs E.Eq[S],
) func(i C.Iso[S, A]) func(s S, a A) bool {

	getReverseGet := IsoGetReverseGet[S](t, eqa)
	reverseGetGet := IsoReverseGetGet[S, A](t, eqs)

	return func(i C.Iso[S, A]) func(s S, a A) bool {

		gr := getReverseGet(i)
		rg := reverseGetGet(i)

		return func(s S, a A) bool {
			return gr(a) && rg(s)
		}
	}
}

// AssertComposeLaws tests the composition laws of isos
//
// Compose(Id)(i) = i
// Compose(i)(Id) = i
// Compose(bd)(Compose(ab)(sa)) = Compose(Compose(bd)(ab))(sa)
// Reverse(Reverse(i)) = i
//
// Equality of isos is checked pointwise on the given source value s and
// target value d, comparing Get and ReverseGet of both sides.
//
// Type Parameters:
//   - S: The source type of the outer iso
//   - A: The target type of the outer iso
//   - B: The intermediate target type
//   - D: The target type of the innermost iso
//
// Parameters:
//   - t: The test context
//   - eqd: Equality for the innermost target type
//   - eqs: Equality for the source type
//
// Returns:
//   - A function that takes three isos and returns a predicate over a source and a target value
func AssertComposeLaws[S, A, B, D any](
	t *testing.T,
	eqd E.Eq[D],
	eqs E.Eq[S],
) func(sa C.Iso[S, A], ab C.Iso[A, B], bd C.Iso[B, D]) func(s S, d D) bool {

	return func(sa C.Iso[S, A], ab C.Iso[A, B], bd C.Iso[B, D]) func(s S, d D) bool {

		left := C.IsoComposeIso[S](bd)(C.IsoComposeIso[S](ab)(sa))
		right := C.IsoComposeIso[S](C.IsoComposeIso[A](bd)(ab))(sa)
		leftID := C.IsoComposeIso[S](C.IsoId[D]())(left)
		rightID := C.IsoComposeIso[S](left)(C.IsoId[S]())
		reversed := C.IsoReverse(C.IsoReverse(left))

		same := func(msg string, i1, i2 C.Iso[S, D]) func(s S, d D) bool {
			return func(s S, d D) bool {
				return assert.True(t, eqd.Equals(i1.Get(s), i2.Get(s)), msg+" (Get)") &&
					assert.True(t, eqs.Equals(i1.ReverseGet(d), i2.ReverseGet(d)), msg+" (ReverseGet)")
			}
		}

		assoc := same("Iso composition is associative", left, right)
		lid := same("Iso Compose(Id)(i) = i", leftID, left)
		rid := same("Iso Compose(i)(Id) = i", rightID, left)
		rev := same("Iso Reverse(Reverse(i)) = i", reversed, left)

		return func(s S, d D) bool {
			return assoc(s, d) && lid(s, d) && rid(s, d) && rev(s, d)
		}
	}
}
