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

package bounded

import (
	"testing"

	"github.com/IBM/fp-go/v2/ord"
	OT "github.com/IBM/fp-go/v2/ord/testing"
	"github.com/stretchr/testify/assert"
)

func TestBounded_OrdLaws(t *testing.T) {
	values := []int{-5, 0, 3, 7, 10, 15}

	check := func(t *testing.T, b Bounded[int]) {
		laws := OT.AssertLaws(t, b)
		for _, x := range values {
			for _, y := range values {
				for _, z := range values {
					assert.True(t, laws(x, y, z))
				}
			}
		}
	}

	t.Run("MakeBounded", func(t *testing.T) {
		check(t, MakeBounded(ord.FromStrictCompare[int](), 10, 0))
	})

	t.Run("Reverse", func(t *testing.T) {
		check(t, Reverse(MakeBounded(ord.FromStrictCompare[int](), 10, 0)))
	})
}

func TestBounded_Invariants(t *testing.T) {
	b := MakeBounded(ord.FromStrictCompare[int](), 10, 0)
	clamp := Clamp(b)

	t.Run("delegates to the underlying Ord", func(t *testing.T) {
		o := ord.FromStrictCompare[int]()
		for _, x := range []int{-1, 0, 5, 11} {
			for _, y := range []int{-1, 0, 5, 11} {
				assert.Equal(t, o.Compare(x, y), b.Compare(x, y))
				assert.Equal(t, o.Equals(x, y), b.Equals(x, y))
			}
		}
	})

	t.Run("clamp is idempotent and within bounds", func(t *testing.T) {
		for i := range 30 {
			x := i - 10
			c := clamp(x)
			assert.Equal(t, c, clamp(c))
			assert.LessOrEqual(t, b.Compare(b.Bottom(), c), 0)
			assert.GreaterOrEqual(t, b.Compare(b.Top(), c), 0)
		}
	})

	t.Run("reverse is an involution", func(t *testing.T) {
		rr := Reverse(Reverse(b))
		assert.Equal(t, b.Top(), rr.Top())
		assert.Equal(t, b.Bottom(), rr.Bottom())
		for _, x := range []int{-1, 0, 5, 11} {
			assert.Equal(t, b.Compare(x, 5), rr.Compare(x, 5))
		}
	})

	t.Run("reverse swaps top and bottom", func(t *testing.T) {
		r := Reverse(b)
		assert.Equal(t, b.Bottom(), r.Top())
		assert.Equal(t, b.Top(), r.Bottom())
		assert.Equal(t, -b.Compare(1, 2), r.Compare(1, 2))
	})
}
