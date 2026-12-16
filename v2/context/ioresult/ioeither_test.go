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

package ioresult

import (
	"context"
	"errors"
	"testing"

	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

func counting(n *int) IOResult[int] {
	return func() Result[int] {
		*n++
		return result.Of(42)
	}
}

func TestWithContext_Success(t *testing.T) {
	n := 0
	wrapped := WithContext(t.Context(), counting(&n))
	assert.Equal(t, 0, n, "construction must not run the computation")
	assert.Equal(t, result.Of(42), wrapped())
	assert.Equal(t, result.Of(42), wrapped())
	assert.Equal(t, 2, n)
}

func TestWithContext_Failure(t *testing.T) {
	n := 0
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	res := WithContext(ctx, counting(&n))()
	assert.Equal(t, 0, n, "cancelled context must short-circuit")
	assert.Equal(t, result.Left[int](context.Canceled), res)

	cause := errors.New("cause")
	ctx2, cancel2 := context.WithCancelCause(t.Context())
	cancel2(cause)
	assert.Equal(t, result.Left[int](cause), WithContext(ctx2, counting(&n))())
	assert.Equal(t, 0, n)
}

func TestWithContext_EdgeCases(t *testing.T) {
	// the context is checked at execution time, not at construction time
	n := 0
	ctx, cancel := context.WithCancel(t.Context())
	wrapped := WithContext(ctx, counting(&n))
	assert.Equal(t, result.Of(42), wrapped())
	cancel()
	assert.True(t, result.IsLeft(wrapped()))
	assert.Equal(t, 1, n)

	// errors of the wrapped computation pass through
	err := errors.New("boom")
	assert.Equal(t, result.Left[int](err), WithContext(t.Context(), func() Result[int] { return result.Left[int](err) })())
}
