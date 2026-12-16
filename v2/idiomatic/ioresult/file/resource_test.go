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
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// countingWC counts writes and closes
type countingWC struct {
	closed   int
	written  []byte
	writeErr error
}

func (c *countingWC) Write(p []byte) (int, error) {
	c.written = append(c.written, p...)
	return len(p), c.writeErr
}

func (c *countingWC) Close() error {
	c.closed++
	return nil
}

func acquireCounting(c *countingWC, acquired *int) IOResult[*countingWC] {
	return func() (*countingWC, error) {
		*acquired++
		return c, nil
	}
}

func TestWriteAll_EdgeCases(t *testing.T) {
	errWrite := errors.New("write failed")

	t.Run("is lazy and releases exactly once on success", func(t *testing.T) {
		c, acquired := &countingWC{}, 0
		io := WriteAll[*countingWC]([]byte("data"))(acquireCounting(c, &acquired))
		assert.Equal(t, 0, acquired)
		data, err := io()
		assert.NoError(t, err)
		assert.Equal(t, []byte("data"), data)
		assert.Equal(t, []byte("data"), c.written)
		assert.Equal(t, 1, acquired)
		assert.Equal(t, 1, c.closed)
	})

	t.Run("releases exactly once on write failure", func(t *testing.T) {
		c, acquired := &countingWC{writeErr: errWrite}, 0
		_, err := WriteAll[*countingWC]([]byte("data"))(acquireCounting(c, &acquired))()
		assert.Equal(t, errWrite, err)
		assert.Equal(t, 1, c.closed)
	})

	t.Run("does not write if the acquisition fails", func(t *testing.T) {
		_, err := WriteAll[*countingWC]([]byte("data"))(func() (*countingWC, error) { return nil, errWrite })()
		assert.Equal(t, errWrite, err)
	})
}

func TestRemove_EdgeCases(t *testing.T) {
	t.Run("keeps the name next to the error", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "missing")
		name, err := Remove(missing)()
		assert.Equal(t, missing, name)
		assert.Error(t, err)
	})

	t.Run("Mkdir keeps the path next to the error", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "a", "b")
		path, err := Mkdir(missing, 0o755)()
		assert.Equal(t, missing, path)
		assert.Error(t, err)
	})
}
