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

package readert_test

import (
	"strconv"
	"testing"

	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/internal/readert"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/stretchr/testify/assert"
)

type RIOE[A any] = func(int) ioeither.IOEither[string, A]

func TestLift_Laws(t *testing.T) {
	ma := func(r int) ioeither.IOEither[string, int] {
		if r < 0 {
			return ioeither.Left[int]("negative")
		}
		return ioeither.Right[string](r * 2)
	}
	f := func(a int) either.Either[string, string] { return either.Right[string](strconv.Itoa(a)) }

	for _, r := range []int{-1, 0, 21} {
		expected := ioeither.MonadChainEitherK(ma(r), f)()
		t.Run("MonadLift2 is the lower operation under the reader", func(t *testing.T) {
			assert.Equal(t, expected, readert.MonadLift2[RIOE[int], RIOE[string]](ioeither.MonadChainEitherK[string, int, string], ma, f)(r)())
		})
		t.Run("Lift2 is the curried MonadLift2", func(t *testing.T) {
			assert.Equal(t, expected, readert.Lift2[RIOE[int], RIOE[string]](ioeither.MonadChainEitherK[string, int, string], f)(ma)(r)())
		})
		t.Run("Lift1 applies a curried lower operator", func(t *testing.T) {
			assert.Equal(t, expected, readert.Lift1[RIOE[int], RIOE[string]](ioeither.ChainEitherK(f))(ma)(r)())
		})
	}
}

func TestLift_Phase(t *testing.T) {
	var log []string
	ma := func(r int) io.IO[int] {
		recordEffect(&log, "env")
		return func() int { recordEffect(&log, "run"); return r }
	}
	op := func(fa io.IO[int], d int) io.IO[int] {
		recordEffect(&log, "op")
		return io.MonadMap(fa, func(a int) int { return a + d })
	}

	m := readert.MonadLift2[func(int) io.IO[int], func(int) io.IO[int]](op, ma, 1)
	assert.Empty(t, log, "nothing runs at build time")
	run := m(4)
	assert.Equal(t, []string{"env", "op"}, log, "ma(r) and op run when the environment is applied")
	assert.Equal(t, 5, run())
	assert.Equal(t, []string{"env", "op", "run"}, log)

	log = nil
	run = readert.Lift1[func(int) io.IO[int], func(int) io.IO[int]](func(fa io.IO[int]) io.IO[int] { return op(fa, 2) })(ma)(4)
	assert.Equal(t, []string{"env", "op"}, log)
	assert.Equal(t, 6, run())
}
