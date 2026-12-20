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

package statereaderioeither_test

import (
	"strconv"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/pair"
	RIOE "github.com/IBM/fp-go/v2/readerioeither"
	SR "github.com/IBM/fp-go/v2/statereaderioeither"
	"github.com/stretchr/testify/assert"
)

func TestLocal_EdgeCases(t *testing.T) {
	t.Run("local is lazy and maps the environment once per run", func(t *testing.T) {
		calls := 0
		f := func(r string) string {
			countEffect(&calls)
			return r + "!"
		}
		m := SR.Local[int, error, int, int](f)(envLen(1))
		assert.Equal(t, 0, calls)
		rioe := m(0)
		assert.Equal(t, 0, calls)
		assert.Equal(t, E.Right[error](pair.MakePair(3, 2)), rioe("ab")())
		assert.Equal(t, 1, calls)
	})
}

func TestMonadChainK_Failure(t *testing.T) {
	t.Run("lifts do not call f after a left", func(t *testing.T) {
		calls := 0
		ek := func(n int) E.Either[error, string] { countEffect(&calls); return E.Right[error](strconv.Itoa(n)) }
		iek := func(n int) IOE.IOEither[error, string] { countEffect(&calls); return IOE.Of[error](strconv.Itoa(n)) }
		riek := func(n int) RIOE.ReaderIOEither[string, error, string] {
			countEffect(&calls)
			return RIOE.Of[string, error](strconv.Itoa(n))
		}
		iok := func(n int) io.IO[string] { countEffect(&calls); return io.Of(strconv.Itoa(n)) }
		var log []string
		left := fail[int](&log, "left")
		want := E.Left[pair.Pair[int, string]](errBoom)

		assert.Equal(t, want, run(SR.MonadChainEitherK(left, ek), 0, ""))
		assert.Equal(t, want, run(SR.MonadChainIOEitherK(left, iek), 0, ""))
		assert.Equal(t, want, run(SR.MonadChainReaderIOEitherK(left, riek), 0, ""))
		assert.Equal(t, want, run(SR.MonadChainIOK(left, iok), 0, ""))
		assert.Equal(t, 0, calls)
		assert.Equal(t, []string{"left", "left", "left", "left"}, log)
	})
}
