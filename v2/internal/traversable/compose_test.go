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

package traversable_test

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	INTA "github.com/IBM/fp-go/v2/internal/array"
	T "github.com/IBM/fp-go/v2/internal/traversable"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type (
	Either[A any] = E.Either[error, A]
	Option[A any] = O.Option[A]
)

var (
	// traverse over Option with Either as the effect
	travOption = O.MakeTraversable[string, int](E.Of[error, Option[int]], E.Map[error, int, Option[int]])

	// traverse over arrays of Option with Either as the effect
	travArray = INTA.MakeTraversable[[]Option[string], []Option[int]](
		E.Of[error, []Option[int]],
		E.Map[error, []Option[int], func(Option[int]) []Option[int]],
		E.Ap[[]Option[int], error, Option[int]],
	)

	composed = T.ComposeTraversables(travArray, travOption)

	errBoom = errors.New("boom")
)

func parse(s string) Either[int] {
	n, err := strconv.Atoi(s)
	if err != nil {
		return E.Left[int](errBoom)
	}
	return E.Of[error](n)
}

// ExampleComposeTraversables traverses an array of options with an Either effect.
func ExampleComposeTraversables() {
	fmt.Println(composed(parse)([]Option[string]{O.Of("1"), O.None[string](), O.Of("3")}))
	// Output: Right[[]common.Option[int]]([Some[int](1) None[int] Some[int](3)])
}

func TestComposeTraversables_Success(t *testing.T) {
	t.Run("traverses the nested structure", func(t *testing.T) {
		assert.Equal(t,
			E.Of[error]([]Option[int]{O.Of(1), O.None[int](), O.Of(3)}),
			composed(parse)([]Option[string]{O.Of("1"), O.None[string](), O.Of("3")}),
		)
	})

	t.Run("equals outer traverse of inner traverse", func(t *testing.T) {
		in := []Option[string]{O.Of("1"), O.Of("2")}
		assert.Equal(t, travArray(travOption(parse))(in), composed(parse)(in))
	})
}

func TestComposeTraversables_Failure(t *testing.T) {
	assert.Equal(t,
		E.Left[[]Option[int]](errBoom),
		composed(parse)([]Option[string]{O.Of("1"), O.Of("x"), O.None[string]()}),
	)
}

func TestComposeTraversables_EdgeCases(t *testing.T) {
	assert.Equal(t, E.Of[error, []Option[int]](nil), composed(parse)(nil))
}

func TestComposeTraversables_Laws(t *testing.T) {
	t.Run("traverse with of equals of", func(t *testing.T) {
		travOptionId := O.MakeTraversable[string, string](E.Of[error, Option[string]], E.Map[error, string, Option[string]])
		travArrayId := INTA.MakeTraversable[[]Option[string], []Option[string]](
			E.Of[error, []Option[string]],
			E.Map[error, []Option[string], func(Option[string]) []Option[string]],
			E.Ap[[]Option[string], error, Option[string]],
		)
		in := []Option[string]{O.Of("a"), O.None[string](), O.Of("c")}
		assert.Equal(t, E.Of[error](in), T.ComposeTraversables(travArrayId, travOptionId)(E.Of[error, string])(in))
	})

	t.Run("composition with identity traversal is neutral", func(t *testing.T) {
		in := []Option[string]{O.Of("1"), O.Of("2")}
		assert.Equal(t, travArray(travOption(parse))(in),
			T.ComposeTraversables(travArray, F.Identity[func(Option[string]) Either[Option[int]]])(travOption(parse))(in))
	})
}
