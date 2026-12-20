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

package ioeither_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/IBM/fp-go/v2/either"
	ioeither "github.com/IBM/fp-go/v2/ioeither"
	"github.com/stretchr/testify/assert"
)

// TestPin_SequentialTraversal pins the behaviour of the sequential
// traversals: every element runs, in input order, even after a Left, and the
// leftmost Left wins.
func TestPin_SequentialTraversal(t *testing.T) {
	var log []int
	f := func(a int) ioeither.IOEither[error, int] {
		return func() either.Either[error, int] {
			log = append(log, a)
			if a%2 == 0 {
				return either.Left[int](fmt.Errorf("e%d", a))
			}
			return either.Right[error](a)
		}
	}
	t.Run("array", func(t *testing.T) {
		log = nil
		res := ioeither.TraverseArraySeq(f)([]int{1, 2, 3, 4, 5})()
		assert.Equal(t, either.Left[[]int](errors.New("e2")), res)
		assert.Equal(t, []int{1, 2, 3, 4, 5}, log)
	})
	t.Run("array with index", func(t *testing.T) {
		log = nil
		res := ioeither.TraverseArrayWithIndexSeq(func(_ int, a int) ioeither.IOEither[error, int] { return f(a) })([]int{1, 2, 3, 4, 5})()
		assert.Equal(t, either.Left[[]int](errors.New("e2")), res)
		assert.Equal(t, []int{1, 2, 3, 4, 5}, log)
	})
	t.Run("record", func(t *testing.T) {
		log = nil
		in := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4, "e": 5}
		res := ioeither.TraverseRecordSeq[string](f)(in)()
		assert.Len(t, log, 5)
		// the first Left in run (= map iteration) order wins
		var first int
		for _, a := range log {
			if a%2 == 0 {
				first = a
				break
			}
		}
		assert.Equal(t, either.Left[map[string]int](fmt.Errorf("e%d", first)), res)
	})
	t.Run("parallel array runs all and leftmost wins", func(t *testing.T) {
		g := func(a int) ioeither.IOEither[error, int] {
			if a%2 == 0 {
				return ioeither.Left[int](fmt.Errorf("e%d", a))
			}
			return ioeither.Right[error](a)
		}
		assert.Equal(t, either.Left[[]int](errors.New("e2")), ioeither.TraverseArray(g)([]int{1, 2, 3, 4, 5})())
		assert.Equal(t, either.Left[[]int](errors.New("e2")), ioeither.TraverseArrayPar(g)([]int{1, 2, 3, 4, 5})())
	})
	t.Run("empty", func(t *testing.T) {
		assert.Equal(t, either.Right[error]([]int(nil)), ioeither.TraverseArraySeq(f)(nil)())
		assert.Equal(t, either.Right[error]([]int(nil)), ioeither.TraverseArray(f)([]int{})())
		r := ioeither.TraverseRecord[string](f)(nil)()
		m, _ := either.Unwrap(r)
		assert.NotNil(t, m)
		assert.Empty(t, m)
		r = ioeither.TraverseRecordSeq[string](f)(map[string]int{})()
		m, _ = either.Unwrap(r)
		assert.NotNil(t, m)
	})
}
