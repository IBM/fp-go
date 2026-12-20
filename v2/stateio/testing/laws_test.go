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

	EQ "github.com/IBM/fp-go/v2/eq"
	"github.com/stretchr/testify/assert"
)

func TestMonadLaws_Success(t *testing.T) {
	eqs := EQ.FromStrictEquals[int]()
	eqa := EQ.FromStrictEquals[bool]()
	eqb := EQ.FromStrictEquals[string]()
	eqc := EQ.FromStrictEquals[int]()

	ab := strconv.FormatBool
	bc := func(s string) int { return len(s) }

	for _, s := range []int{-1, 0, 42} {
		laws := AssertLaws(t, eqs, eqa, eqb, eqc, ab, bc, s)
		assert.True(t, laws(true))
		assert.True(t, laws(false))
	}
}
