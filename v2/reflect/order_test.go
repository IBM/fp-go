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

package reflect

import (
	R "reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEvaluationOrder_EdgeCases(t *testing.T) {
	val := R.ValueOf([]int{1, 2, 3})

	t.Run("reduce visits elements front to back", func(t *testing.T) {
		var order []int
		MonadReduceWithIndex(val, func(i int, acc int, _ R.Value) int {
			order = append(order, i)
			return acc
		}, 0)
		assert.Equal(t, []int{0, 1, 2}, order)
	})

	t.Run("map visits elements back to front", func(t *testing.T) {
		var order []int
		res := MonadMapWithIndex(val, func(i int, v R.Value) int {
			order = append(order, i)
			return int(v.Int())
		})
		assert.Equal(t, []int{2, 1, 0}, order)
		assert.Equal(t, []int{1, 2, 3}, res)
	})

	t.Run("invalid value is treated as empty", func(t *testing.T) {
		assert.Equal(t, 7, Reduce(func(acc int, _ R.Value) int { return acc + 1 }, 7)(R.Value{}))
		assert.Nil(t, Map(func(R.Value) int { return 1 })(R.Value{}))
	})
}
