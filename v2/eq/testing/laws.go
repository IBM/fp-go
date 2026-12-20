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

package testing

import (
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	"github.com/stretchr/testify/assert"
)

// AssertLaws asserts the equivalence relation laws of an Eq instance.
//
// The returned function checks, for the given triple of values:
//   - Reflexivity: Equals(x, x)
//   - Symmetry: Equals(x, y) == Equals(y, x)
//   - Transitivity: Equals(x, y) and Equals(y, z) imply Equals(x, z)
//
// Type Parameters:
//   - A: The type compared by the Eq instance
//
// Parameters:
//   - t: The test context used to report failures
//   - e: The Eq instance under test
//
// Returns:
//   - func(x, y, z A) bool: A function returning true if all laws hold for the triple
func AssertLaws[A any](t *testing.T, e EQ.Eq[A]) func(x, y, z A) bool {
	return func(x, y, z A) bool {
		return assert.True(t, e.Equals(x, x), "Eq reflexivity") &&
			assert.Equal(t, e.Equals(x, y), e.Equals(y, x), "Eq symmetry") &&
			assert.True(t, !(e.Equals(x, y) && e.Equals(y, z)) || e.Equals(x, z), "Eq transitivity")
	}
}
