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
	"bytes"
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToWriteCloser_Success(t *testing.T) {
	t.Run("writes and closes a file", func(t *testing.T) {
		name := Join("out.txt")(t.TempDir())
		f, err := os.Create(name)
		assert.NoError(t, err)

		wc := ToWriteCloser(f)
		_, err = wc.Write([]byte("hello"))
		assert.NoError(t, err)
		assert.NoError(t, wc.Close())

		data, err := os.ReadFile(name)
		assert.NoError(t, err)
		assert.Equal(t, []byte("hello"), data)
	})

	t.Run("returns the same instance", func(t *testing.T) {
		wc := NopWriteCloser(&bytes.Buffer{})
		assert.Same(t, wc, ToWriteCloser(wc))
	})
}

func TestToWriteCloser_Failure(t *testing.T) {
	t.Run("close is forwarded to the file", func(t *testing.T) {
		f, err := os.Create(Join("out.txt")(t.TempDir()))
		assert.NoError(t, err)

		wc := ToWriteCloser(f)
		assert.NoError(t, wc.Close())
		assert.Error(t, wc.Close())
		_, err = wc.Write([]byte("late"))
		assert.Error(t, err)
	})
}

func TestToReadCloser_Success(t *testing.T) {
	t.Run("reads and closes a file", func(t *testing.T) {
		name := Join("in.txt")(t.TempDir())
		assert.NoError(t, os.WriteFile(name, []byte("content"), 0o600))
		f, err := os.Open(name)
		assert.NoError(t, err)

		rc := ToReadCloser(f)
		data, err := io.ReadAll(rc)
		assert.NoError(t, err)
		assert.Equal(t, []byte("content"), data)
		assert.NoError(t, rc.Close())
	})

	t.Run("returns the same instance", func(t *testing.T) {
		rc := NopReadCloser(bytes.NewReader(nil))
		assert.Equal(t, rc, ToReadCloser(rc))
	})
}

func TestToReadCloser_Failure(t *testing.T) {
	t.Run("close is forwarded to the file", func(t *testing.T) {
		name := Join("in.txt")(t.TempDir())
		assert.NoError(t, os.WriteFile(name, nil, 0o600))
		f, err := os.Open(name)
		assert.NoError(t, err)

		rc := ToReadCloser(f)
		assert.NoError(t, rc.Close())
		assert.Error(t, rc.Close())
	})
}

func TestNopWriteCloser_RepeatedClose(t *testing.T) {
	t.Run("close is a no-op and can be repeated", func(t *testing.T) {
		var buf bytes.Buffer
		wc := NopWriteCloser(&buf)
		for range 3 {
			assert.NoError(t, wc.Close())
		}
		_, err := wc.Write([]byte("after close"))
		assert.NoError(t, err)
		assert.Equal(t, "after close", buf.String())
	})
}
