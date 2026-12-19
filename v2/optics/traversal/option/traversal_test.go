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

package option

import (
	"testing"

	N "github.com/IBM/fp-go/v2/number"
	AG "github.com/IBM/fp-go/v2/optics/traversal/array/generic"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

func traversal() Traversal[[][]int, int] {
	inner := Traversal[[]int, int](AG.FromArray[[]int, []int](O.Of[[]int], O.Map[[]int, func(int) []int], O.Ap[[]int, int]))
	outer := Traversal[[][]int, []int](AG.FromArray[[][]int, [][]int](O.Of[[][]int], O.Map[[][]int, func([]int) [][]int], O.Ap[[][]int, []int]))
	return Compose[[][]int](inner)(outer)
}

func TestCompose_Success(t *testing.T) {
	assert.Equal(t, O.Of([][]int{{1}, {2, 3}}), traversal()(O.FromPredicate(N.MoreThan(0)))([][]int{{1}, {2, 3}}))
}

func TestCompose_Failure(t *testing.T) {
	assert.Equal(t, O.None[[][]int](), traversal()(O.FromPredicate(N.MoreThan(0)))([][]int{{1}, {-2, 3}}))
}
