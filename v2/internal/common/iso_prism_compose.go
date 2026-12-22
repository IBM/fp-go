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

package common

import (
	"fmt"

	F "github.com/IBM/fp-go/v2/function"
)

// IsoComposePrism composes an Iso[S, A] with a Prism[A, B] to produce a Prism[S, B].
//
// Because an Iso is a total bidirectional transformation, the source type of the prism
// can be widened from A to S.  The resulting prism:
//   - GetOption: converts S → A via the iso's Get, then applies the prism's GetOption
//     to obtain Option[B].
//   - ReverseGet: constructs A from B via the prism's ReverseGet, then converts A → S
//     via the iso's ReverseGet.
//
// The resulting Prism satisfies both prism laws whenever the original prism
// and the isomorphism individually satisfy their respective laws:
//
//  1. GetOption(ReverseGet(b)) = Some(b)
//  2. If GetOption(s) = Some(b) then ReverseGet(b) round-trips correctly
//
// Type Parameters:
//   - S: The new source type (introduced by the Iso)
//   - A: The intermediate type (target of the Iso; source of the Prism)
//   - B: The focus type of the resulting Prism
//
// Parameters:
//   - ab: Prism[A, B] that optionally extracts B from A
//
// Returns:
//   - A function that takes an Iso[S, A] and returns a Prism[S, B]
//
// See Also:
//   - PrismComposeIso: the dual operation (transforms the focus type instead of the source type)
func IsoComposePrism[S, A, B any](ab Prism[A, B]) func(Iso[S, A]) Prism[S, B] {
	compose := PrismComposePrism[S](ab)
	return func(ia Iso[S, A]) Prism[S, B] {
		p := compose(IsoAsPrism(ia))
		return MakePrismWithName(p.GetOption, p.ReverseGet, fmt.Sprintf("IsoComposePrism[%s -> %s]", ia, ab))
	}
}

// IsoAsPrism converts an Iso[S, A] into a Prism[S, A] whose GetOption always succeeds.
//
// Every Iso is a Prism: GetOption is Some ∘ Get and ReverseGet is the ReverseGet of the iso.
// The prism laws follow from the iso laws.
//
// Type Parameters:
//   - S: The source type
//   - A: The focus type
//
// Parameters:
//   - sa: The isomorphism
//
// Returns:
//   - Prism[S, A]: A prism that always matches
//
// See Also:
//   - IsoAsLens: Every Iso is also a Lens
//   - IsoAsOptional: Every Iso is also an Optional
func IsoAsPrism[S, A any](sa Iso[S, A]) Prism[S, A] {
	return MakePrismWithName(
		F.Flow2(sa.Get, OptionSome[A]),
		sa.ReverseGet,
		fmt.Sprintf("FromIso[%s]", sa),
	)
}

// IsoAsOptional converts an Iso[S, A] into an Optional[S, A] whose GetOption always succeeds.
//
// Type Parameters:
//   - S: The source type
//   - A: The focus type
//
// Parameters:
//   - sa: The isomorphism
//
// Returns:
//   - Optional[S, A]: An optional that always matches
//
// See Also:
//   - IsoAsLens: The Optional is derived from the Lens view of the iso
func IsoAsOptional[S, A any](sa Iso[S, A]) Optional[S, A] {
	return LensAsOptional(IsoAsLens(sa))
}

// IsoComposeOptional composes an Iso[S, A] with an Optional[A, B] to produce an Optional[S, B].
//
// Type Parameters:
//   - S: The new source type (introduced by the Iso)
//   - A: The intermediate type
//   - B: The focus type of the resulting Optional
//
// Parameters:
//   - ab: Optional[A, B] applied after the iso
//
// Returns:
//   - A function that takes an Iso[S, A] and returns an Optional[S, B]
//
// See Also:
//   - OptionalComposeIso: Composes in the other direction
func IsoComposeOptional[S, A, B any](ab Optional[A, B]) func(Iso[S, A]) Optional[S, B] {
	return F.Flow2(
		IsoAsOptional[S, A],
		OptionalComposeOptional[S](ab),
	)
}

// OptionalComposeIso composes an Optional[S, A] with an Iso[A, B] to produce an Optional[S, B].
//
// Type Parameters:
//   - S: The source type
//   - A: The focus type of the Optional
//   - B: The focus type of the resulting Optional
//
// Parameters:
//   - ab: Iso[A, B] applied to the focus of the optional
//
// Returns:
//   - An OptionalOperator that transforms an Optional[S, A] into an Optional[S, B]
//
// See Also:
//   - IsoComposeOptional: Composes in the other direction
func OptionalComposeIso[S, A, B any](ab Iso[A, B]) OptionalOperator[S, A, B] {
	return OptionalComposeOptional[S](IsoAsOptional(ab))
}
