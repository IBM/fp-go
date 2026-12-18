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

// Law tests pinning the directly written constructors to the delegation they
// replaced, so that the two cannot drift apart.

import (
	"errors"
	"testing"

	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/stretchr/testify/assert"
)

var errCtor = errors.New("ctor")

func TestCtorLaws(t *testing.T) {
	t.Run("Left", func(t *testing.T) {
		assert.Equal(t, ioeither.FromEither(either.Left[int](errCtor))(), ioeither.Left[int](errCtor)())
		assert.Equal(t, io.Of(either.Left[int](errCtor))(), ioeither.Left[int](errCtor)())
	})
	t.Run("Right", func(t *testing.T) {
		assert.Equal(t, ioeither.FromEither(either.Right[error](42))(), ioeither.Right[error](42)())
	})
	t.Run("Of", func(t *testing.T) {
		assert.Equal(t, ioeither.FromEither(either.Right[error](42))(), ioeither.Of[error](42)())
	})
	t.Run("MonadOf", func(t *testing.T) {
		assert.Equal(t, ioeither.FromEither(either.Right[error](42))(), ioeither.MonadOf[error](42)())
	})
}
