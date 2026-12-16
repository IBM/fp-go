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

package testing

import (
	"strconv"
	"testing"

	"github.com/IBM/fp-go/v2/eq"
	N "github.com/IBM/fp-go/v2/number"
	P "github.com/IBM/fp-go/v2/optics/prism"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

func TestAssertLaws_Success(t *testing.T) {
	t.Run("option prism", func(t *testing.T) {
		laws := AssertLaws(t, eq.FromStrictEquals[int](), O.FromStrictEquals[int]())(P.FromOption[int]())
		assert.True(t, laws(O.Some(1), 2))
		assert.True(t, laws(O.None[int](), 3))
	})

	t.Run("predicate prism", func(t *testing.T) {
		laws := AssertLaws(t, eq.FromStrictEquals[int](), eq.FromStrictEquals[int]())(P.FromPredicate(N.MoreThan(0)))
		for i := range 5 {
			assert.True(t, laws(i-2, i+1))
		}
	})

	t.Run("canonical parse prism", func(t *testing.T) {
		laws := AssertLaws(t, eq.FromStrictEquals[int](), eq.FromStrictEquals[string]())(P.ParseInt())
		for i := range 5 {
			assert.True(t, laws(strconv.Itoa(i), i))
		}
		assert.True(t, laws("abc", 7))
	})
}

func TestPrismReviewPreview_Success(t *testing.T) {
	law := PrismReviewPreview[[]int](t, eq.FromStrictEquals[int]())(P.Head[int]())
	for i := range 3 {
		assert.True(t, law(i))
	}
}

func TestPrismPreviewReview_EdgeCases(t *testing.T) {
	t.Run("holds trivially for None", func(t *testing.T) {
		law := PrismPreviewReview[string, int](t, eq.FromStrictEquals[string]())(P.ParseInt())
		assert.True(t, law("not a number"))
		assert.True(t, law(""))
	})
}

func TestAssertComposeLaws_Success(t *testing.T) {
	laws := AssertComposeLaws[O.Option[string], string, int, int](t, eq.FromStrictEquals[int](), O.FromStrictEquals[string]())(
		P.FromOption[string](),
		P.ParseInt(),
		P.FromPredicate(N.MoreThan(0)),
	)
	assert.True(t, laws(O.Some("42"), 7))
	assert.True(t, laws(O.Some("-1"), 1))
	assert.True(t, laws(O.Some("x"), 2))
	assert.True(t, laws(O.None[string](), 3))
}
