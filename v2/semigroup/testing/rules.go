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

// Package testing provides law assertions for Semigroup instances.
package testing

import (
	"testing"

	S "github.com/IBM/fp-go/v2/semigroup"
	"github.com/stretchr/testify/assert"
)

// AssertAssociativity asserts Concat(Concat(a, b), c) == Concat(a, Concat(b, c)) for all
// triples a, b, c drawn from the dataset. It stops at the first violation.
//
// Parameters:
//   - t: The test context
//   - s: The semigroup under test
//
// Returns:
//   - func(data []A) bool: Checks the law on the dataset and reports whether it holds
func AssertAssociativity[A any](t *testing.T, s S.Semigroup[A]) func(data []A) bool {
	return func(data []A) bool {
		for _, a := range data {
			for _, b := range data {
				for _, c := range data {
					if !assert.Equal(t, s.Concat(s.Concat(a, b), c), s.Concat(a, s.Concat(b, c)), "Semigroup associativity") {
						return false
					}
				}
			}
		}
		return true
	}
}

// AssertLaws asserts the semigroup laws (associativity) for a dataset.
//
// Parameters:
//   - t: The test context
//   - s: The semigroup under test
//
// Returns:
//   - func(data []A) bool: Checks the laws on the dataset and reports whether they hold
func AssertLaws[A any](t *testing.T, s S.Semigroup[A]) func(data []A) bool {
	return AssertAssociativity(t, s)
}
