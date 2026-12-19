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

// Package testing provides law checks for Ord instances.
package testing

import (
	"testing"

	EQT "github.com/IBM/fp-go/v2/eq/testing"
	O "github.com/IBM/fp-go/v2/ord"
	"github.com/stretchr/testify/assert"
)

// AssertLaws asserts the total order laws of an Ord instance.
//
// The returned function checks, for the given triple of values:
//   - the Eq laws of the instance (reflexivity, symmetry, transitivity)
//   - Reflexivity: Compare(x, x) == 0
//   - Consistency: Compare(x, y) == 0 if and only if Equals(x, y)
//   - Totality: Compare(x, y) <= 0 or Compare(y, x) <= 0
//   - Antisymmetry: Compare(x, y) <= 0 and Compare(y, x) <= 0 imply Equals(x, y)
//   - Transitivity: Compare(x, y) <= 0 and Compare(y, z) <= 0 imply Compare(x, z) <= 0
//
// Type Parameters:
//   - A: The type ordered by the Ord instance
//
// Parameters:
//   - t: The test context used to report failures
//   - o: The Ord instance under test
//
// Returns:
//   - func(x, y, z A) bool: A function returning true if all laws hold for the triple
func AssertLaws[A any](t *testing.T, o O.Ord[A]) func(x, y, z A) bool {
	eqLaws := EQT.AssertLaws(t, O.ToEq(o))
	return func(x, y, z A) bool {
		leq := func(a, b A) bool { return o.Compare(a, b) <= 0 }
		return eqLaws(x, y, z) &&
			assert.Equal(t, 0, o.Compare(x, x), "Ord reflexivity") &&
			assert.Equal(t, o.Compare(x, y) == 0, o.Equals(x, y), "Ord consistency with Eq") &&
			assert.True(t, leq(x, y) || leq(y, x), "Ord totality") &&
			assert.True(t, !(leq(x, y) && leq(y, x)) || o.Equals(x, y), "Ord antisymmetry") &&
			assert.True(t, !(leq(x, y) && leq(y, z)) || leq(x, z), "Ord transitivity")
	}
}
