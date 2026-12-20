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

package identity

import (
	"testing"

	AR "github.com/IBM/fp-go/v2/array"
	EQ "github.com/IBM/fp-go/v2/eq"
	N "github.com/IBM/fp-go/v2/number"
	TT "github.com/IBM/fp-go/v2/optics/traversal/testing"
	"github.com/stretchr/testify/assert"
)

func TestFromArray_Success(t *testing.T) {
	assert.Equal(t, []int{2, 4}, FromArray[int]()(N.Mul(2))([]int{1, 2}))
}

func TestFromArray_Laws(t *testing.T) {
	laws := TT.AssertLaws[[]int, int](t, AR.Eq(EQ.FromStrictEquals[int]()))(FromArray[int]())
	for _, s := range [][]int{nil, {}, {1, 2, 3}} {
		assert.True(t, laws(s, N.Mul(2), N.Add(1)))
	}
}
