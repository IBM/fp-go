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
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	N "github.com/IBM/fp-go/v2/number"
	AG "github.com/IBM/fp-go/v2/optics/traversal/array/generic"
	"github.com/stretchr/testify/assert"
)

func positive(i int) E.Either[string, int] {
	return E.FromPredicate(N.MoreThan(0), func(int) string { return "negative" })(i)
}

func TestCompose_Success(t *testing.T) {
	inner := AG.FromArray[[]int, []int](E.Of[string, []int], E.Map[string, []int, func(int) []int], E.Ap[[]int, string, int])
	outer := AG.FromArray[[][]int, [][]int](E.Of[string, [][]int], E.Map[string, [][]int, func([]int) [][]int], E.Ap[[][]int, string, []int])
	tr := Compose[string, [][]int](inner)(outer)
	assert.Equal(t, E.Of[string]([][]int{{1}, {2, 3}}), tr(positive)([][]int{{1}, {2, 3}}))
}

func TestCompose_Failure(t *testing.T) {
	inner := AG.FromArray[[]int, []int](E.Of[string, []int], E.Map[string, []int, func(int) []int], E.Ap[[]int, string, int])
	outer := AG.FromArray[[][]int, [][]int](E.Of[string, [][]int], E.Map[string, [][]int, func([]int) [][]int], E.Ap[[][]int, string, []int])
	tr := Compose[string, [][]int](inner)(outer)
	assert.Equal(t, E.Left[[][]int]("negative"), tr(positive)([][]int{{1}, {-2, 3}}))
}
