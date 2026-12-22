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

package builder

import (
	"fmt"

	F "github.com/IBM/fp-go/v2/function"
)

// MakeBuilder creates a Builder from a partial getter and a total setter.
//
// Parameters:
//   - get: Returns the focus if it is present
//   - set: Writes the focus, regardless of whether it was present before
//   - name: Name used for debugging and formatting
//
// Returns:
//   - Builder[S, A]: The builder
func MakeBuilder[S, A any](get func(S) Option[A], set func(A) Endomorphism[S], name string) Builder[S, A] {
	return Builder[S, A]{
		GetOption: get,
		Set:       set,
		name:      name,
	}
}

// ComposeLensPrism composes a Lens with a Prism into a Builder.
//
// GetOption reads through the lens and then the prism. Set always writes
// r.ReverseGet(b) through the lens, even if the prism does not currently match. This is
// the difference to lens.ComposePrism, which returns an Optional whose Set is a no-op
// when the prism does not match.
//
// Type Parameters:
//   - S: The source type
//   - A: The focus type of the lens
//   - B: The focus type of the prism
//
// Parameters:
//   - r: The prism applied to the focus of the lens
//
// Returns:
//   - func(Lens[S, A]) Builder[S, B]: Composes a lens with r
//
// See Also:
//   - lens.ComposePrism: Lawful Optional composition with a no-op setter on mismatch
func ComposeLensPrism[S, A, B any](r Prism[A, B]) func(Lens[S, A]) Builder[S, B] {
	return func(l Lens[S, A]) Builder[S, B] {
		return MakeBuilder(
			F.Flow2(
				l.Get,
				r.GetOption,
			),
			F.Flow2(
				r.ReverseGet,
				l.Set,
			),
			fmt.Sprintf("Compose[%s -> %s]", l, r),
		)
	}
}
