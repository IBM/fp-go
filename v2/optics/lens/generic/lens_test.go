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
	L "github.com/IBM/fp-go/v2/internal/common"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type optTraversal = func(func(int) O.Option[int]) func([2]int) O.Option[[2]int]

var firstLens = L.MakeLens(
	func(p [2]int) int { return p[0] },
	func(p [2]int, a int) [2]int { p[0] = a; return p },
)

func TestAsTraversal_Success(t *testing.T) {
	trav := AsTraversal[optTraversal](O.Map[int, [2]int])(firstLens)

	t.Run("Some updates the focus", func(t *testing.T) {
		assert.Equal(t, O.Some([2]int{2, 2}), trav(F.Flow2(N.Add(1), O.Some[int]))([2]int{1, 2}))
	})

	t.Run("traversal with Of is Of", func(t *testing.T) {
		for i := range 3 {
			assert.Equal(t, O.Of([2]int{i, 5}), trav(O.Of[int])([2]int{i, 5}))
		}
	})

	t.Run("traversal is ModifyF", func(t *testing.T) {
		f := F.Flow2(N.Mul(3), O.Some[int])
		assert.Equal(t, L.LensModifyF(O.Map[int, [2]int])(f)(firstLens)([2]int{4, 1}), trav(f)([2]int{4, 1}))
	})
}

func TestAsTraversal_Failure(t *testing.T) {
	trav := AsTraversal[optTraversal](O.Map[int, [2]int])(firstLens)
	assert.Equal(t, O.None[[2]int](), trav(F.Constant1[int](O.None[int]()))([2]int{1, 2}))
}
