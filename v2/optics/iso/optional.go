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

import "github.com/IBM/fp-go/v2/internal/common"

// AsOptional converts an Iso[S, A] into an Optional[S, A] whose GetOption always succeeds.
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
//   - AsLens: Converts an Iso into a Lens
//   - AsPrism: Converts an Iso into a Prism
func AsOptional[S, A any](sa Iso[S, A]) common.Optional[S, A] {
	return common.IsoAsOptional(sa)
}

// ComposeOptional composes an Iso[S, A] with an Optional[A, B] to produce an Optional[S, B].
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
//   - ComposePrism: Composes an Iso with a Prism
func ComposeOptional[S, A, B any](ab common.Optional[A, B]) func(Iso[S, A]) common.Optional[S, B] {
	return common.IsoComposeOptional[S](ab)
}
