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

package fromoption_test

import (
	"strconv"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	FO "github.com/IBM/fp-go/v2/internal/fromoption"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

var (
	isEven  = func(n int) bool { return n%2 == 0 }
	toEvenS = F.Flow2(O.FromPredicate(isEven), O.Map(strconv.Itoa))
)

func TestFromPredicate_Success(t *testing.T) {
	assert.Equal(t, O.Some(2), FO.FromPredicate(F.Identity[O.Option[int]], isEven)(2))
}

func TestFromPredicate_Failure(t *testing.T) {
	assert.Equal(t, O.None[int](), FO.FromPredicate(F.Identity[O.Option[int]], isEven)(3))
}

func TestFromPredicate_EdgeCases(t *testing.T) {
	t.Run("lifts into Either", func(t *testing.T) {
		f := FO.FromPredicate(E.FromOption[int](F.Constant("none")), isEven)
		assert.Equal(t, E.Right[string](2), f(2))
		assert.Equal(t, E.Left[int]("none"), f(3))
	})
}

func TestChainOptionK_Success(t *testing.T) {
	op := FO.ChainOptionK(O.Chain[int, string], F.Identity[O.Option[string]], toEvenS)
	assert.Equal(t, O.Some("2"), op(O.Some(2)))
	assert.Equal(t, O.Some("2"), FO.MonadChainOptionK(O.MonadChain[int, string], F.Identity[O.Option[string]], O.Some(2), toEvenS))
}

func TestChainOptionK_Failure(t *testing.T) {
	op := FO.ChainOptionK(O.Chain[int, string], F.Identity[O.Option[string]], toEvenS)
	assert.Equal(t, O.None[string](), op(O.Some(3)))
	assert.Equal(t, O.None[string](), FO.MonadChainOptionK(O.MonadChain[int, string], F.Identity[O.Option[string]], O.Some(3), toEvenS))
}

func TestChainOptionK_EdgeCases(t *testing.T) {
	t.Run("short-circuits on None without calling f", func(t *testing.T) {
		calls := 0
		f := func(n int) O.Option[string] {
			calls++
			return toEvenS(n)
		}
		assert.Equal(t, O.None[string](), FO.ChainOptionK(O.Chain[int, string], F.Identity[O.Option[string]], f)(O.None[int]()))
		assert.Equal(t, O.None[string](), FO.MonadChainOptionK(O.MonadChain[int, string], F.Identity[O.Option[string]], O.None[int](), f))
		assert.Equal(t, 0, calls)
	})
}
