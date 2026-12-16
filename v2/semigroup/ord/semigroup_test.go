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

package ord_test

import (
	"testing"

	"github.com/IBM/fp-go/v2/ord"
	SO "github.com/IBM/fp-go/v2/semigroup/ord"
	ST "github.com/IBM/fp-go/v2/semigroup/testing"
	"github.com/stretchr/testify/assert"
)

func TestMaxMin_Success(t *testing.T) {
	o := ord.FromStrictCompare[int]()
	data := []int{-3, 0, 2, 7}

	t.Run("Max satisfies the semigroup laws", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, SO.Max(o))(data))
	})
	t.Run("Min satisfies the semigroup laws", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, SO.Min(o))(data))
	})
	t.Run("Max selects the larger value", func(t *testing.T) {
		assert.Equal(t, 7, SO.Max(o).Concat(2, 7))
		assert.Equal(t, 7, SO.Max(o).Concat(7, 2))
	})
	t.Run("Min selects the smaller value", func(t *testing.T) {
		assert.Equal(t, 2, SO.Min(o).Concat(2, 7))
		assert.Equal(t, 2, SO.Min(o).Concat(7, 2))
	})
}
