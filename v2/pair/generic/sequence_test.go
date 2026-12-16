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

package generic_test

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	P "github.com/IBM/fp-go/v2/pair"
	G "github.com/IBM/fp-go/v2/pair/generic"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

func sequence(t P.Pair[O.Option[int], O.Option[string]]) O.Option[P.Pair[int, string]] {
	return G.SequencePair(
		O.Map[int, func(string) P.Pair[int, string]],
		O.Ap[P.Pair[int, string], string],
		t,
	)
}

func traverse(t P.Pair[int, string]) O.Option[P.Pair[int, string]] {
	return G.TraversePair(
		O.Map[int, func(string) P.Pair[int, string]],
		O.Ap[P.Pair[int, string], string],
		O.FromPredicate(N.MoreThan(0)),
		O.FromPredicate(S.IsNonEmpty),
		t,
	)
}

func TestSequencePair_Success(t *testing.T) {
	t.Run("both values present", func(t *testing.T) {
		assert.Equal(t, O.Some(P.MakePair(1, "a")), sequence(P.MakePair(O.Some(1), O.Some("a"))))
	})
}

func TestSequencePair_Failure(t *testing.T) {
	t.Run("head missing", func(t *testing.T) {
		assert.Equal(t, O.None[P.Pair[int, string]](), sequence(P.MakePair(O.None[int](), O.Some("a"))))
	})
	t.Run("tail missing", func(t *testing.T) {
		assert.Equal(t, O.None[P.Pair[int, string]](), sequence(P.MakePair(O.Some(1), O.None[string]())))
	})
}

func TestTraversePair_Success(t *testing.T) {
	t.Run("both values valid", func(t *testing.T) {
		assert.Equal(t, O.Some(P.MakePair(1, "a")), traverse(P.MakePair(1, "a")))
	})
}

func TestTraversePair_Failure(t *testing.T) {
	t.Run("head invalid", func(t *testing.T) {
		assert.Equal(t, O.None[P.Pair[int, string]](), traverse(P.MakePair(0, "a")))
	})
	t.Run("tail invalid", func(t *testing.T) {
		assert.Equal(t, O.None[P.Pair[int, string]](), traverse(P.MakePair(1, "")))
	})
}

func TestTraversePair_Integration(t *testing.T) {
	t.Run("Sequence equals Traverse with identity", func(t *testing.T) {
		data := []P.Pair[O.Option[int], O.Option[string]]{
			P.MakePair(O.Some(1), O.Some("a")),
			P.MakePair(O.None[int](), O.Some("a")),
			P.MakePair(O.Some(1), O.None[string]()),
		}
		for _, p := range data {
			assert.Equal(t, sequence(p), G.TraversePair(
				O.Map[int, func(string) P.Pair[int, string]],
				O.Ap[P.Pair[int, string], string],
				F.Identity[O.Option[int]],
				F.Identity[O.Option[string]],
				p,
			))
		}
	})

	t.Run("Traverse equals Sequence after BiMap", func(t *testing.T) {
		f1 := O.FromPredicate(N.MoreThan(0))
		f2 := O.FromPredicate(S.IsNonEmpty)
		for _, p := range []P.Pair[int, string]{P.MakePair(1, "a"), P.MakePair(0, "a"), P.MakePair(1, "")} {
			assert.Equal(t, traverse(p), sequence(P.BiMap(f1, f2)(p)))
		}
	})
}
