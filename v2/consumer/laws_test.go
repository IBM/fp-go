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

package consumer

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/stretchr/testify/assert"
)

// recorder returns a consumer that appends every received value to a log
func recorder[A any]() (Consumer[A], *[]A) {
	var log []A
	return func(a A) { log = append(log, a) }, &log
}

func TestContraMap_Laws(t *testing.T) {
	inputs := []int{-3, 0, 1, 42}

	t.Run("identity", func(t *testing.T) {
		c1, log1 := recorder[int]()
		c2, log2 := recorder[int]()
		mapped := ContraMap(F.Identity[int])(c1)
		for _, i := range inputs {
			mapped(i)
			c2(i)
		}
		assert.Equal(t, *log2, *log1)
	})

	t.Run("composition", func(t *testing.T) {
		f := strconv.Itoa
		g := N.Mul(3)

		c1, log1 := recorder[string]()
		c2, log2 := recorder[string]()

		// ContraMap(g) . ContraMap(f) == ContraMap(f . g)
		left := F.Pipe2(c1, ContraMap(f), ContraMap(g))
		right := ContraMap(F.Flow2(g, f))(c2)
		for _, i := range inputs {
			left(i)
			right(i)
		}
		assert.Equal(t, []string{"-9", "0", "3", "126"}, *log1)
		assert.Equal(t, *log2, *log1)
	})

	t.Run("Local, Compose and ContraMap agree", func(t *testing.T) {
		f := strconv.Itoa
		c1, log1 := recorder[string]()
		c2, log2 := recorder[string]()
		c3, log3 := recorder[string]()
		l, c, m := Local(f)(c1), Compose(f)(c2), ContraMap(f)(c3)
		for _, i := range inputs {
			l(i)
			c(i)
			m(i)
		}
		assert.Equal(t, *log1, *log2)
		assert.Equal(t, *log1, *log3)
	})
}

func TestLocal_Laziness(t *testing.T) {
	t.Run("does not call f or the consumer at construction", func(t *testing.T) {
		calls := 0
		c, log := recorder[int]()
		consumer := Local(func(s string) int { calls++; return len(s) })(c)
		assert.Equal(t, 0, calls)
		assert.Empty(t, *log)

		consumer("abc")
		assert.Equal(t, 1, calls)
		assert.Equal(t, []int{3}, *log)
	})
}
