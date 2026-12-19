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

package number

import (
	M "github.com/IBM/fp-go/v2/monoid"
)

// MonoidSum is the [Monoid] that adds elements with a zero empty element
func MonoidSum[A Number]() M.Monoid[A] {
	// direct: one method call per Concat instead of a method value over SemigroupSum
	return sumMonoid[A]{}
}

// MonoidProduct is the [Monoid] that multiplies elements with a one empty element
func MonoidProduct[A Number]() M.Monoid[A] {
	// direct: one method call per Concat instead of a method value over SemigroupProduct
	return prodMonoid[A]{}
}

// sumMonoid is the stateless addition monoid behind MonoidSum.
type sumMonoid[A Number] struct{}

// Concat adds x and y, as Sum.
func (sumMonoid[A]) Concat(x, y A) A { return x + y }

// Empty returns 0, the identity of addition.
func (sumMonoid[A]) Empty() A { return 0 }

// prodMonoid is the stateless multiplication monoid behind MonoidProduct.
type prodMonoid[A Number] struct{}

// Concat multiplies x and y, as Prod.
func (prodMonoid[A]) Concat(x, y A) A { return x * y }

// Empty returns 1, the identity of multiplication.
func (prodMonoid[A]) Empty() A { return 1 }
