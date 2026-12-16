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

package errors

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIdentity_Success(t *testing.T) {
	err := fmt.Errorf("boom")
	assert.Same(t, err, Identity(err))
	assert.Nil(t, Identity(nil))
}

func TestIsNonNil_Success(t *testing.T) {
	assert.True(t, IsNonNil(fmt.Errorf("boom")))
	assert.False(t, IsNonNil(nil))
}

func TestOnError_EdgeCases(t *testing.T) {
	cause := errors.New("cause")

	t.Run("wraps the cause", func(t *testing.T) {
		err := OnError("failed")(cause)
		assert.Equal(t, "failed, Caused By: cause", err.Error())
		assert.ErrorIs(t, err, cause)
	})

	t.Run("multiple args precede the cause", func(t *testing.T) {
		err := OnError("failed %s/%d", "a", 1)(cause)
		assert.Equal(t, "failed a/1, Caused By: cause", err.Error())
		assert.ErrorIs(t, err, cause)
	})

	t.Run("does not mutate the args between calls", func(t *testing.T) {
		args := make([]any, 1, 4)
		args[0] = "x"
		onError := OnError("op %s", args...)
		e1 := onError(errors.New("one"))
		e2 := onError(errors.New("two"))
		assert.Equal(t, "op x, Caused By: one", e1.Error())
		assert.Equal(t, "op x, Caused By: two", e2.Error())
		assert.Equal(t, []any{"x"}, args)
	})
}

func TestOnSome_EdgeCases(t *testing.T) {
	t.Run("value precedes multiple args", func(t *testing.T) {
		err := OnSome[int]("%d-%s-%s", "a", "b")(7)
		assert.Equal(t, "7-a-b", err.Error())
	})

	t.Run("wraps an error value", func(t *testing.T) {
		cause := errors.New("cause")
		err := OnSome[error]("wrapped: %w")(cause)
		assert.ErrorIs(t, err, cause)
	})

	t.Run("repeated calls are independent", func(t *testing.T) {
		makeError := OnSome[int]("%d %s", "x")
		assert.Equal(t, "1 x", makeError(1).Error())
		assert.Equal(t, "2 x", makeError(2).Error())
	})

	t.Run("creates a fresh error per call", func(t *testing.T) {
		makeError := OnNone("none")
		assert.NotSame(t, makeError(), makeError())
	})
}
