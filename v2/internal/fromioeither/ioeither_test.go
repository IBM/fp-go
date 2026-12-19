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

package fromioeither_test

import (
	"strconv"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	FIOE "github.com/IBM/fp-go/v2/internal/fromioeither"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	"github.com/stretchr/testify/assert"
)

type IOEither[A any] = IOE.IOEither[string, A]

// toEvenS returns an IOEither producing the string of an even input or a Left, and a pointer to its run counter
func toEvenS() (func(int) IOEither[string], *int) {
	calls := 0
	return func(n int) IOEither[string] {
		return func() E.Either[string, string] {
			calls++
			if n%2 == 0 {
				return E.Right[string](strconv.Itoa(n))
			}
			return E.Left[string]("odd")
		}
	}, &calls
}

func TestChainIOEitherK_Success(t *testing.T) {
	f, calls := toEvenS()
	io := FIOE.ChainIOEitherK(IOE.Chain[string, int, string], F.Identity[IOEither[string]], f)(IOE.Of[string](2))
	assert.Equal(t, 0, *calls)
	assert.Equal(t, E.Right[string]("2"), io())
	assert.Equal(t, 1, *calls)
	assert.Equal(t, E.Right[string]("2"), FIOE.MonadChainIOEitherK(IOE.MonadChain[string, int, string], F.Identity[IOEither[string]], IOE.Of[string](2), f)())
}

func TestChainIOEitherK_Failure(t *testing.T) {
	f, calls := toEvenS()
	op := FIOE.ChainIOEitherK(IOE.Chain[string, int, string], F.Identity[IOEither[string]], f)
	assert.Equal(t, E.Left[string]("odd"), op(IOE.Of[string](3))())
	assert.Equal(t, E.Left[string]("boom"), op(IOE.Left[int]("boom"))())
	assert.Equal(t, 1, *calls)
	assert.Equal(t, E.Left[string]("boom"), FIOE.MonadChainIOEitherK(IOE.MonadChain[string, int, string], F.Identity[IOEither[string]], IOE.Left[int]("boom"), f)())
	assert.Equal(t, 1, *calls)
}

func TestChainFirstIOEitherK_Success(t *testing.T) {
	f, calls := toEvenS()
	io := FIOE.ChainFirstIOEitherK(IOE.Chain[string, int, int], IOE.Map[string, string, int], F.Identity[IOEither[string]], f)(IOE.Of[string](2))
	assert.Equal(t, 0, *calls)
	assert.Equal(t, E.Right[string](2), io())
	assert.Equal(t, 1, *calls)
	assert.Equal(t, E.Right[string](2), FIOE.MonadChainFirstIOEitherK(IOE.MonadChain[string, int, int], IOE.MonadMap[string, string, int], F.Identity[IOEither[string]], IOE.Of[string](2), f)())
}

func TestChainFirstIOEitherK_Failure(t *testing.T) {
	f, calls := toEvenS()
	op := FIOE.ChainFirstIOEitherK(IOE.Chain[string, int, int], IOE.Map[string, string, int], F.Identity[IOEither[string]], f)
	assert.Equal(t, E.Left[int]("odd"), op(IOE.Of[string](3))())
	assert.Equal(t, E.Left[int]("boom"), op(IOE.Left[int]("boom"))())
	assert.Equal(t, 1, *calls)
	assert.Equal(t, E.Left[int]("odd"), FIOE.MonadChainFirstIOEitherK(IOE.MonadChain[string, int, int], IOE.MonadMap[string, string, int], F.Identity[IOEither[string]], IOE.Of[string](3), f)())
}
