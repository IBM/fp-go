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

package file

import (
	"context"
	"errors"
	"strings"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/stretchr/testify/assert"
)

type (
	resource struct {
		released int
	}
	result = E.Either[error, string]
)

var (
	errUse     = errors.New("use failed")
	errRelease = errors.New("release failed")
	errCreate  = errors.New("create failed")
)

// withResource instantiates WithResource for Either
func withResource(onCreate func() E.Either[error, *resource], onRelease func(*resource) E.Either[error, F.Void]) func(func(*resource) result) result {
	return WithResource(
		E.MonadChain[error, *resource, string],
		E.MonadFold[error, string, result],
		E.MonadFold[error, F.Void, result],
		E.MonadMap[error, F.Void, string],
		E.Left[string, error],
	)(onCreate, onRelease)
}

func release(err error) func(*resource) E.Either[error, F.Void] {
	return func(r *resource) E.Either[error, F.Void] {
		r.released++
		if err != nil {
			return E.Left[F.Void](err)
		}
		return E.Of[error](F.VOID)
	}
}

func TestWithResource_Success(t *testing.T) {
	t.Run("uses and releases the resource exactly once", func(t *testing.T) {
		r := &resource{}
		res := withResource(F.Constant(E.Of[error](r)), release(nil))(F.Constant1[*resource](E.Of[error]("ok")))
		assert.Equal(t, E.Of[error]("ok"), res)
		assert.Equal(t, 1, r.released)
	})
}

func TestWithResource_Failure(t *testing.T) {
	t.Run("releases exactly once if the use fails and keeps the use error", func(t *testing.T) {
		r := &resource{}
		res := withResource(F.Constant(E.Of[error](r)), release(errRelease))(F.Constant1[*resource](E.Left[string](errUse)))
		assert.Equal(t, E.Left[string](errUse), res)
		assert.Equal(t, 1, r.released)
	})

	t.Run("reports the release error after a successful use", func(t *testing.T) {
		r := &resource{}
		res := withResource(F.Constant(E.Of[error](r)), release(errRelease))(F.Constant1[*resource](E.Of[error]("ok")))
		assert.Equal(t, E.Left[string](errRelease), res)
		assert.Equal(t, 1, r.released)
	})

	t.Run("does not use or release if the creation fails", func(t *testing.T) {
		used := 0
		res := withResource(F.Constant(E.Left[*resource](errCreate)), release(nil))(func(*resource) result {
			used++
			return E.Of[error]("ok")
		})
		assert.Equal(t, E.Left[string](errCreate), res)
		assert.Equal(t, 0, used)
	})
}

func TestReadAll_Success(t *testing.T) {
	assert.Equal(t, E.Of[error]([]byte("data")), ReadAll(context.Background(), strings.NewReader("data")))
}

func TestReadAll_Failure(t *testing.T) {
	t.Run("cancelled context stops reading", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		assert.Equal(t, E.Left[[]byte](context.Canceled), ReadAll(ctx, strings.NewReader("data")))
	})
}
