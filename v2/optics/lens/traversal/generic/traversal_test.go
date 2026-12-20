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

package generic

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	I "github.com/IBM/fp-go/v2/identity"
	L "github.com/IBM/fp-go/v2/internal/common"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/stretchr/testify/assert"
)

func TestCompose_Success(t *testing.T) {
	first := L.MakeLens(
		func(p [2]int) int { return p[0] },
		func(p [2]int, a int) [2]int { p[0] = a; return p },
	)
	// a traversal that focuses on the single value itself
	self := Traversal[int, int, int, int](F.Identity[func(int) int])

	trav := Compose[int, int](I.Map[int, [2]int])(self)(first)

	assert.Equal(t, [2]int{2, 2}, trav(N.Add(1))([2]int{1, 2}))
	for i := range 3 {
		assert.Equal(t, first.Modify(N.Mul(i))([2]int{3, 4}), trav(N.Mul(i))([2]int{3, 4}))
	}
}
