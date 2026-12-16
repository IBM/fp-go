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

package generic

import (
	M "github.com/IBM/fp-go/v2/monoid"
	S "github.com/IBM/fp-go/v2/semigroup"
)

// fromSemigroup turns a semigroup on maps into a monoid with the empty map as identity.
func fromSemigroup[N ~map[K]V, K comparable, V any](s S.Semigroup[N]) M.Monoid[N] {
	return M.MakeMonoid(s.Concat, Empty[N]())
}

func UnionMonoid[N ~map[K]V, K comparable, V any](s S.Semigroup[V]) M.Monoid[N] {
	return fromSemigroup(UnionSemigroup[N](s))
}

func UnionLastMonoid[N ~map[K]V, K comparable, V any]() M.Monoid[N] {
	return fromSemigroup(UnionLastSemigroup[N]())
}

func UnionFirstMonoid[N ~map[K]V, K comparable, V any]() M.Monoid[N] {
	return fromSemigroup(UnionFirstSemigroup[N]())
}

func IntersectionMonoid[N ~map[K]V, K comparable, V any](s S.Semigroup[V]) M.Monoid[N] {
	return fromSemigroup(IntersectionSemigroup[N](s))
}

func IntersectionLastMonoid[N ~map[K]V, K comparable, V any]() M.Monoid[N] {
	return fromSemigroup(IntersectionLastSemigroup[N]())
}

func IntersectionFirstMonoid[N ~map[K]V, K comparable, V any]() M.Monoid[N] {
	return fromSemigroup(IntersectionFirstSemigroup[N]())
}
