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
	"errors"
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	RR "github.com/IBM/fp-go/v2/idiomatic/context/readerresult"
	"github.com/stretchr/testify/assert"
)

type ctxKey struct{}

func TestMonadLaws(t *testing.T) {
	eqa := EQ.FromStrictEquals[bool]()
	eqb := EQ.FromStrictEquals[int]()
	eqc := EQ.FromStrictEquals[string]()

	ab := func(a bool) int {
		if a {
			return 1
		}
		return 0
	}

	laws := AssertLaws(t, eqa, eqb, eqc, ab, strconv.Itoa, context.Background())

	assert.True(t, laws(true))
	assert.True(t, laws(false))
}

func TestEq(t *testing.T) {
	err := errors.New("boom")
	ctx := context.WithValue(context.Background(), ctxKey{}, "x")
	eq := Eq(EQ.FromStrictEquals[string](), ctx)
	name := func(ctx context.Context) string { return ctx.Value(ctxKey{}).(string) }

	assert.True(t, eq.Equals(RR.Asks(name), RR.Of("x")))
	assert.False(t, eq.Equals(RR.Asks(name), RR.Of("y")))
	assert.True(t, eq.Equals(RR.Left[string](err), RR.Left[string](err)))
	assert.False(t, eq.Equals(RR.Left[string](err), RR.Of("x")))
}
