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

package alt_test

import (
	"slices"
	"testing"

	"github.com/IBM/fp-go/v2/internal/alt"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

func TestAltAll_Success(t *testing.T) {
	as := []O.Option[int]{O.None[int](), O.Some(2), O.Some(3)}

	t.Run("AltAllArray picks the first success", func(t *testing.T) {
		assert.Equal(t, O.Some(2), alt.AltAllArray(O.Alt[int])(O.None[int]())(as))
		assert.Equal(t, O.Some(1), alt.AltAllArray(O.Alt[int])(O.Some(1))(as))
	})

	t.Run("AltAllSeq picks the first success", func(t *testing.T) {
		assert.Equal(t, O.Some(2), alt.AltAllSeq(O.Alt[int])(O.None[int]())(slices.Values(as)))
		assert.Equal(t, O.Some(1), alt.AltAllSeq(O.Alt[int])(O.Some(1))(slices.Values(as)))
	})

	t.Run("folds left to right", func(t *testing.T) {
		concat := func(that func() []int) func([]int) []int {
			return func(first []int) []int { return append(slices.Clone(first), that()...) }
		}
		assert.Equal(t, []int{0, 1, 2}, alt.AltAllArray(concat)([]int{0})([][]int{{1}, {2}}))
		assert.Equal(t, []int{0, 1, 2}, alt.AltAllSeq(concat)([]int{0})(slices.Values([][]int{{1}, {2}})))
	})
}

func TestAltAll_Failure(t *testing.T) {
	as := []O.Option[int]{O.None[int](), O.None[int]()}
	assert.Equal(t, O.None[int](), alt.AltAllArray(O.Alt[int])(O.None[int]())(as))
	assert.Equal(t, O.None[int](), alt.AltAllSeq(O.Alt[int])(O.None[int]())(slices.Values(as)))
}

func TestAltAll_EdgeCases(t *testing.T) {
	t.Run("empty input returns the start value", func(t *testing.T) {
		assert.Equal(t, O.Some(1), alt.AltAllArray(O.Alt[int])(O.Some(1))(nil))
		assert.Equal(t, O.None[int](), alt.AltAllSeq(O.Alt[int])(O.None[int]())(slices.Values([]O.Option[int]{})))
	})
}
