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
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type ints []int

func TestFromArray_Success(t *testing.T) {
	t.Run("option applicative", func(t *testing.T) {
		tr := FromArray[ints, ints](O.Of[ints], O.Map[ints, func(int) ints], O.Ap[ints, int])
		positive := F.Flow2(O.FromPredicate(N.MoreThan(0)), O.Map(N.Mul(2)))
		assert.Equal(t, O.Of(ints{2, 4}), tr(positive)(ints{1, 2}))
	})
	t.Run("identity applicative", func(t *testing.T) {
		tr := FromArray[ints, ints](I.Of[ints], I.Map[ints, func(int) ints], I.Ap[ints, int])
		assert.Equal(t, ints{2, 4}, tr(N.Mul(2))(ints{1, 2}))
	})
}

func TestFromArray_Failure(t *testing.T) {
	tr := FromArray[ints, ints](O.Of[ints], O.Map[ints, func(int) ints], O.Ap[ints, int])
	assert.Equal(t, O.None[ints](), tr(O.FromPredicate(N.MoreThan(0)))(ints{1, -2}))
}

func TestAt_Success(t *testing.T) {
	at := At[ints, ints, int, ints](I.Of[ints], I.Map[int, ints])
	tr := at(1)(F.Identity[func(ints) ints])
	assert.Equal(t, ints{1, 20, 3}, tr(N.Mul(10))(ints{1, 2, 3}))
}

func TestAt_EdgeCases(t *testing.T) {
	at := At[ints, ints, int, ints](I.Of[ints], I.Map[int, ints])
	tr := at(5)(F.Identity[func(ints) ints])
	assert.Equal(t, ints{1, 2, 3}, tr(N.Mul(10))(ints{1, 2, 3}))
	assert.Equal(t, ints{1, 2, 3}, at(-1)(F.Identity[func(ints) ints])(N.Mul(10))(ints{1, 2, 3}))
}
