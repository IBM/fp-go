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
	"errors"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/stretchr/testify/assert"
)

// countingRWC counts acquisitions, writes and closes
type countingRWC struct {
	closed   int
	written  []byte
	writeErr error
}

func (c *countingRWC) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func (c *countingRWC) Write(p []byte) (int, error) {
	c.written = append(c.written, p...)
	return len(p), c.writeErr
}

func (c *countingRWC) Close() error {
	c.closed++
	return nil
}

// acquireCounting returns a lazy acquisition that counts its executions
func acquireCounting(c *countingRWC, acquired *int) IOEither[error, *countingRWC] {
	return func() Either[error, *countingRWC] {
		*acquired++
		return E.Of[error](c)
	}
}

func TestResource_EdgeCases(t *testing.T) {
	errUse := errors.New("use failed")

	t.Run("Read releases exactly once on success and failure", func(t *testing.T) {
		for _, use := range []Kleisli[error, *countingRWC, int]{
			F.Constant1[*countingRWC](ioeither.Of[error](1)),
			F.Constant1[*countingRWC](ioeither.Left[int](errUse)),
		} {
			c, acquired := &countingRWC{}, 0
			io := Read[int](acquireCounting(c, &acquired))(use)
			assert.Equal(t, 0, acquired)
			assert.Equal(t, 0, c.closed)
			io()
			assert.Equal(t, 1, acquired)
			assert.Equal(t, 1, c.closed)
		}
	})

	t.Run("ReadAll releases exactly once on read failure", func(t *testing.T) {
		c, acquired := &countingRWC{}, 0
		io := ReadAll(acquireCounting(c, &acquired))
		assert.Equal(t, 0, c.closed)
		assert.True(t, E.IsLeft(io()))
		assert.Equal(t, 1, acquired)
		assert.Equal(t, 1, c.closed)
	})

	t.Run("WriteAll releases exactly once on success", func(t *testing.T) {
		c, acquired := &countingRWC{}, 0
		io := WriteAll[*countingRWC]([]byte("data"))(acquireCounting(c, &acquired))
		assert.Equal(t, 0, acquired)
		assert.Equal(t, E.Of[error]([]byte("data")), io())
		assert.Equal(t, []byte("data"), c.written)
		assert.Equal(t, 1, acquired)
		assert.Equal(t, 1, c.closed)
	})

	t.Run("WriteAll releases exactly once on write failure", func(t *testing.T) {
		c, acquired := &countingRWC{writeErr: errUse}, 0
		io := WriteAll[*countingRWC]([]byte("data"))(acquireCounting(c, &acquired))
		assert.Equal(t, E.Left[[]byte](errUse), io())
		assert.Equal(t, 1, c.closed)
	})

	t.Run("Write does not release if the acquisition fails", func(t *testing.T) {
		used := 0
		io := Write[int](ioeither.Left[*countingRWC](errUse))(func(*countingRWC) IOEither[error, int] {
			used++
			return ioeither.Of[error](1)
		})
		assert.Equal(t, E.Left[int](errUse), io())
		assert.Equal(t, 0, used)
	})
}
