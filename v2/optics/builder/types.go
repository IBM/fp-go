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
	"github.com/IBM/fp-go/v2/endomorphism"
	"github.com/IBM/fp-go/v2/internal/common"
)

type (
	// Option is an alias for the internal Option type.
	Option[A any] = common.Option[A]
	// Lens is an alias for common.Lens.
	Lens[S, A any] = common.Lens[S, A]
	// Prism is an alias for common.Prism.
	Prism[S, A any] = common.Prism[S, A]

	// Endomorphism is a function from a type to itself.
	Endomorphism[A any] = endomorphism.Endomorphism[A]

	// Builder is an optic with a partial getter and a total setter.
	//
	// It looks like an Optional, but Set always writes, even if GetOption returns None.
	// This makes it suitable for building up a structure, e.g. writing a value through a
	// lens and a prism into a field that does not match the prism yet.
	//
	// Laws: SetGet, GetSet and SetSet hold, the strict Optional no-op law
	// (GetOption(s) = None implies Set(a)(s) = s) intentionally does not.
	Builder[S, A any] struct {
		// GetOption returns the focus if it is present.
		GetOption func(S) Option[A]

		// Set writes the focus.
		Set func(A) Endomorphism[S]

		name string
	}

	// Kleisli is a function that returns a Builder.
	Kleisli[S, A, B any] = func(A) Builder[S, B]
	// Operator transforms a Builder[S, A] into a Builder[S, B].
	Operator[S, A, B any] = Kleisli[S, Builder[S, A], B]
)
