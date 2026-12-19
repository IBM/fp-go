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

package either

import (
	"errors"
	"testing"

	ET "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/common"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/stretchr/testify/assert"
)

var firstLens = L.MakeLens(
	func(p [2]int) int { return p[0] },
	func(p [2]int, a int) [2]int { p[0] = a; return p },
)

func TestAsTraversal_Success(t *testing.T) {
	trav := AsTraversal[error, [2]int, int]()(firstLens)
	assert.Equal(t, ET.Right[error]([2]int{2, 2}), trav(F.Flow2(N.Add(1), ET.Right[error, int]))([2]int{1, 2}))
	for i := range 3 {
		assert.Equal(t, ET.Of[error]([2]int{i, 0}), trav(ET.Of[error, int])([2]int{i, 0}))
	}
}

func TestAsTraversal_Failure(t *testing.T) {
	err := errors.New("boom")
	trav := AsTraversal[error, [2]int, int]()(firstLens)
	assert.Equal(t, ET.Left[[2]int](err), trav(F.Constant1[int](ET.Left[int](err)))([2]int{1, 2}))
}
