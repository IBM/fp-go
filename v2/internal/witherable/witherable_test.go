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

package witherable_test

import (
	"strconv"
	"testing"

	A "github.com/IBM/fp-go/v2/array"
	W "github.com/IBM/fp-go/v2/internal/witherable"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

var (
	filter    = W.Filter(O.Map[[]int, []int], A.Filter[int])
	filterMap = W.FilterMap(O.Map[[]int, []string], A.FilterMap[int, string])

	isEven     = func(n int) bool { return n%2 == 0 }
	evenString = func(n int) O.Option[string] {
		return O.Map(strconv.Itoa)(O.FromPredicate(isEven)(n))
	}
)

func TestFilter_Success(t *testing.T) {
	t.Run("filters inside the functor preserving order", func(t *testing.T) {
		assert.Equal(t, O.Of([]int{2, 4}), filter(isEven)(O.Of([]int{1, 2, 3, 4})))
	})

	t.Run("equals mapping the inner filter", func(t *testing.T) {
		in := O.Of([]int{1, 2, 3, 4})
		assert.Equal(t, O.Map(A.Filter(isEven))(in), filter(isEven)(in))
	})

	t.Run("always true is identity", func(t *testing.T) {
		in := O.Of([]int{1, 2, 3})
		assert.Equal(t, in, filter(func(int) bool { return true })(in))
	})
}

func TestFilter_EdgeCases(t *testing.T) {
	assert.Equal(t, O.None[[]int](), filter(isEven)(O.None[[]int]()))
	assert.Equal(t, O.Of[[]int](nil), filter(isEven)(O.Of([]int{1, 3})))
	assert.Equal(t, O.Of[[]int](nil), filter(isEven)(O.Of[[]int](nil)))
}

func TestFilterMap_Success(t *testing.T) {
	t.Run("maps and keeps some values in order", func(t *testing.T) {
		assert.Equal(t, O.Of([]string{"2", "4"}), filterMap(evenString)(O.Of([]int{1, 2, 3, 4})))
	})

	t.Run("filter map with some of predicate equals filter", func(t *testing.T) {
		in := O.Of([]int{1, 2, 3, 4})
		fm := W.FilterMap(O.Map[[]int, []int], A.FilterMap[int, int])
		assert.Equal(t, filter(isEven)(in), fm(O.FromPredicate(isEven))(in))
	})
}

func TestFilterMap_EdgeCases(t *testing.T) {
	assert.Equal(t, O.None[[]string](), filterMap(evenString)(O.None[[]int]()))
	assert.Equal(t, O.Of[[]string](nil), filterMap(evenString)(O.Of([]int{1, 3})))
}
