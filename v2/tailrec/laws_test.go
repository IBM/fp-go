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

package tailrec

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// run is a minimal trampoline driver, mirroring the loops used by the
// TailRec implementations of the monadic packages.
func run[A, B any](f func(A) Trampoline[A, B]) func(A) B {
	return func(a A) B {
		current := f(a)
		for current.IsBounce() {
			current = f(current.Bounce)
		}
		return current.Land
	}
}

func TestTrampolineLaws_Success(t *testing.T) {
	t.Run("Land is recognised and round-trips through GetLand", func(t *testing.T) {
		for i := range 10 {
			tr := Land[string](i)
			assert.True(t, IsLand(tr))
			assert.False(t, IsBounce(tr))
			l, ok := GetLand(tr)
			assert.True(t, ok)
			assert.Equal(t, i, l)
			b, ok := GetBounce(tr)
			assert.False(t, ok)
			assert.Equal(t, "", b)
		}
	})

	t.Run("Bounce is recognised and round-trips through GetBounce", func(t *testing.T) {
		for i := range 10 {
			tr := Bounce[string](i)
			assert.True(t, IsBounce(tr))
			assert.False(t, IsLand(tr))
			b, ok := GetBounce(tr)
			assert.True(t, ok)
			assert.Equal(t, i, b)
			l, ok := GetLand(tr)
			assert.False(t, ok)
			assert.Equal(t, "", l)
		}
	})

	t.Run("IsLand and IsBounce are complementary", func(t *testing.T) {
		for _, tr := range []Trampoline[int, int]{Land[int](1), Bounce[int](1), {}} {
			assert.NotEqual(t, tr.IsLand(), tr.IsBounce())
			assert.Equal(t, tr.IsLand(), IsLand(tr))
			assert.Equal(t, tr.IsBounce(), IsBounce(tr))
		}
	})

	t.Run("the zero value is a Bounce of the zero state", func(t *testing.T) {
		var tr Trampoline[int, string]
		b, ok := tr.GetBounce()
		assert.True(t, ok)
		assert.Equal(t, 0, b)
	})
}

func TestTrampolineDriver_Success(t *testing.T) {
	t.Run("Land in the first step terminates without further steps", func(t *testing.T) {
		calls := 0
		result := run(func(n int) Trampoline[int, string] {
			calls++
			return Land[int]("done")
		})(42)
		assert.Equal(t, "done", result)
		assert.Equal(t, 1, calls)
	})

	t.Run("step is called exactly n+1 times for n bounces", func(t *testing.T) {
		for n := range 20 {
			calls := 0
			result := run(func(k int) Trampoline[int, int] {
				calls++
				if k == 0 {
					return Land[int](n)
				}
				return Bounce[int](k - 1)
			})(n)
			assert.Equal(t, n, result)
			assert.Equal(t, n+1, calls)
		}
	})

	t.Run("each Bounce feeds its state into the next step", func(t *testing.T) {
		var seen []int
		run(func(k int) Trampoline[int, int] {
			seen = append(seen, k)
			if k >= 4 {
				return Land[int](k)
			}
			return Bounce[int](k + 1)
		})(0)
		assert.Equal(t, []int{0, 1, 2, 3, 4}, seen)
	})
}

func TestTrampolineDriver_EdgeCases(t *testing.T) {
	t.Run("stack safe for very large n", func(t *testing.T) {
		type state struct{ n, acc int }
		sum := run(func(s state) Trampoline[state, int] {
			if s.n == 0 {
				return Land[state](s.acc)
			}
			return Bounce[int](state{s.n - 1, s.acc + s.n})
		})
		const n = 10_000_000
		assert.Equal(t, n*(n+1)/2, sum(state{n, 0}))
	})

	t.Run("Land carrying a zero value still terminates", func(t *testing.T) {
		assert.Equal(t, 0, run(func(int) Trampoline[int, int] { return Land[int](0) })(7))
	})
}
