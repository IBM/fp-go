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

package bytes

import (
	"testing"

	A "github.com/IBM/fp-go/v2/array"
	M "github.com/IBM/fp-go/v2/monoid"
	OT "github.com/IBM/fp-go/v2/ord/testing"
	ST "github.com/IBM/fp-go/v2/semigroup/testing"
	"github.com/stretchr/testify/assert"
)

var lawSamples = [][]byte{nil, {}, []byte("a"), []byte("ab"), []byte("b"), {0x00, 0xff}}

func TestOrd_Laws(t *testing.T) {
	laws := OT.AssertLaws(t, Ord)
	for _, x := range lawSamples {
		for _, y := range lawSamples {
			for _, z := range lawSamples {
				assert.True(t, laws(x, y, z))
			}
		}
	}
}

func TestMonoid_Laws(t *testing.T) {
	assert.True(t, ST.AssertLaws(t, Monoid)(lawSamples))
	for _, x := range lawSamples {
		// identity laws (up to Ord equality, nil and empty are equal)
		assert.Equal(t, 0, Ord.Compare(x, Monoid.Concat(Empty(), x)))
		assert.Equal(t, 0, Ord.Compare(x, Monoid.Concat(x, Empty())))
	}
}

func TestConcatAll_Invariants(t *testing.T) {
	t.Run("agrees with folding the monoid", func(t *testing.T) {
		assert.Equal(t,
			ToString(M.ConcatAll(Monoid)(lawSamples)),
			ToString(ConcatAll(lawSamples...)),
		)
	})

	t.Run("size is additive", func(t *testing.T) {
		assert.Equal(t,
			A.Reduce(func(acc int, b []byte) int { return acc + Size(b) }, 0)(lawSamples),
			Size(ConcatAll(lawSamples...)),
		)
	})
}
