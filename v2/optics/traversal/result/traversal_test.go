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

package result

import (
	"errors"
	"testing"

	N "github.com/IBM/fp-go/v2/number"
	AG "github.com/IBM/fp-go/v2/optics/traversal/array/generic"
	R "github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

var errNegative = errors.New("negative")

func positive(i int) Result[int] {
	return R.FromPredicate(N.MoreThan(0), func(int) error { return errNegative })(i)
}

func traversal() Traversal[[][]int, int] {
	inner := AG.FromArray[[]int, []int](R.Of[[]int], R.Map[[]int, func(int) []int], R.Ap[[]int, int])
	outer := AG.FromArray[[][]int, [][]int](R.Of[[][]int], R.Map[[][]int, func([]int) [][]int], R.Ap[[][]int, []int])
	return Compose[[][]int](inner)(outer)
}

func TestCompose_Success(t *testing.T) {
	assert.Equal(t, R.Of([][]int{{1}, {2, 3}}), traversal()(positive)([][]int{{1}, {2, 3}}))
}

func TestCompose_Failure(t *testing.T) {
	assert.Equal(t, R.Left[[][]int](errNegative), traversal()(positive)([][]int{{1}, {-2, 3}}))
}
