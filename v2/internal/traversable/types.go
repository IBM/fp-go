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

import (
	"github.com/IBM/fp-go/v2/internal/apply"
	"github.com/IBM/fp-go/v2/internal/functor"
	"github.com/IBM/fp-go/v2/internal/pointed"
)

type (

	// Traversable is a type class that represents data structures that can be traversed from left to right.
	// Example:
	// A - item type
	// HKT_F_B = F[B]
	// HKT_T_A = []A
	// HKT_F_T_B = F[[]B]
	Traversable[A, HKT_F_B, HKT_T_A, HKT_F_T_B any] = func(func(A) HKT_F_B) func(HKT_T_A) HKT_F_T_B

	// TraverseType builds a Traversable from the operations of the applicative F.
	TraverseType[A, B, HKT_T_A, HKT_T_B, HKT_F_B, HKT_F_T_B, HKT_F_T_A_B any] = func(
		// applicative F
		f_of pointed.OfType[HKT_T_B, HKT_F_T_B],
		f_map functor.MapType[HKT_T_B, func(B) HKT_T_B, HKT_F_T_B, HKT_F_T_A_B],
		f_ap apply.ApType[HKT_F_B, HKT_F_T_B, HKT_F_T_A_B],

	) func(func(A) HKT_F_B) func(HKT_T_A) HKT_F_T_B
)
