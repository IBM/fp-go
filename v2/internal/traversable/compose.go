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

package traversable

import F "github.com/IBM/fp-go/v2/function"

// ComposeTraversables combines two [Traversable] instances into a single [Traversable] for their
// composition T[G[_]], where T is the outer traversable and G is the inner traversable.
//
// This implements the standard result that the composition of two traversable functors is
// itself traversable: given a way to traverse T and a way to traverse G, we can traverse T[G[_]]
// by first using G's traverse to lift the mapping function inside the inner container, then
// using T's traverse to sequence those effects across the outer container.
//
// Type parameters (using Array as T and Option as G for concreteness):
//
//   - A          — the item type inside the inner container, e.g. string
//   - HKT_F_B   — the applicative effect applied to B, e.g. IO[int]
//   - HKT_T_A   — the inner container G applied to A, e.g. Option[string]
//   - HKT_F_T_B — the applicative effect applied to G[B], e.g. IO[Option[int]]
//   - HKT_T_G_A — the outer container T applied to G[A], e.g. []Option[string]
//   - HKT_F_T_G_B — the applicative effect applied to T[G[B]], e.g. IO[[]Option[int]]
//
// Parameters:
//
//   - outer — traverse for T with G[A] as element type:
//     (Option[A] → IO[Option[B]]) → []Option[A] → IO[[]Option[B]]
//   - inner — traverse for G over items of type A:
//     (A → IO[B]) → Option[A] → IO[Option[B]]
//
// Returns a [Traversable] for the composed structure T[G[_]]:
//
//	(A → IO[B]) → []Option[A] → IO[[]Option[B]]
func ComposeTraversables[A, HKT_F_B, HKT_T_A, HKT_F_T_B, HKT_T_G_A, HKT_F_T_G_B any](
	outer Traversable[HKT_T_A, HKT_F_T_B, HKT_T_G_A, HKT_F_T_G_B],
	inner Traversable[A, HKT_F_B, HKT_T_A, HKT_F_T_B],
) Traversable[A, HKT_F_B, HKT_T_G_A, HKT_F_T_G_B] {
	return F.Flow2(inner, outer)
}
