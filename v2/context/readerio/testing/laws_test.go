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
	"context"
	"strconv"
	"testing"

	RIO "github.com/IBM/fp-go/v2/context/readerio"
	EQ "github.com/IBM/fp-go/v2/eq"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

func TestMonadLaws(t *testing.T) {
	laws := AssertLaws(t,
		EQ.FromStrictEquals[int](),
		EQ.FromStrictEquals[string](),
		EQ.FromStrictEquals[bool](),
		strconv.Itoa,
		S.IsNonEmpty,
		t.Context(),
	)

	for i := range 5 {
		assert.True(t, laws(i-2))
	}
}

type key struct{}

func TestEq(t *testing.T) {
	ctx := context.WithValue(t.Context(), key{}, 3)
	eq := Eq(EQ.FromStrictEquals[int](), ctx)
	fromCtx := RIO.FromReader(func(c context.Context) int { return c.Value(key{}).(int) })

	t.Run("equal computations", func(t *testing.T) {
		assert.True(t, eq.Equals(RIO.Of(3), fromCtx))
	})

	t.Run("different computations", func(t *testing.T) {
		assert.False(t, eq.Equals(RIO.Of(4), fromCtx))
	})
}
