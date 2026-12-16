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
	"os"
	"path/filepath"
	"testing"

	IO "github.com/IBM/fp-go/v2/io"
	"github.com/stretchr/testify/assert"
)

// countingCloser counts how often it has been closed.
type countingCloser struct {
	closed int
}

func (c *countingCloser) Close() error {
	c.closed++
	return nil
}

func TestClose_EdgeCases(t *testing.T) {
	t.Run("is lazy and closes once per execution", func(t *testing.T) {
		c := &countingCloser{}
		closeIO := Close(c)
		assert.Equal(t, 0, c.closed)
		for i := range 3 {
			assert.Same(t, c, closeIO())
			assert.Equal(t, i+1, c.closed)
		}
	})

	t.Run("releases exactly once in a resource pipeline", func(t *testing.T) {
		c := &countingCloser{}
		pipeline := IO.ChainFirst(Close[*countingCloser])(IO.Of(c))
		assert.Equal(t, 0, c.closed)
		assert.Same(t, c, pipeline())
		assert.Equal(t, 1, c.closed)
	})
}

func TestRemove_EdgeCases(t *testing.T) {
	t.Run("is lazy", func(t *testing.T) {
		name := filepath.Join(t.TempDir(), "lazy.txt")
		assert.NoError(t, os.WriteFile(name, nil, 0o600))
		removeIO := Remove(name)
		assert.FileExists(t, name)
		assert.Equal(t, name, removeIO())
		assert.NoFileExists(t, name)
	})

	t.Run("does not remove a non empty directory", func(t *testing.T) {
		dir := t.TempDir()
		name := filepath.Join(dir, "keep.txt")
		assert.NoError(t, os.WriteFile(name, nil, 0o600))
		assert.Equal(t, dir, Remove(dir)())
		assert.FileExists(t, name)
	})
}
