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

package exec

import (
	"os"
	osexec "os/exec"
	"path/filepath"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	"github.com/stretchr/testify/assert"
)

func TestCommand_EdgeCases(t *testing.T) {
	t.Run("is lazy and runs the command once per execution", func(t *testing.T) {
		if _, err := osexec.LookPath("sh"); err != nil {
			t.Skip("sh not available")
		}
		marker := filepath.Join(t.TempDir(), "marker")
		cmd := Command("sh")([]string{"-c", "echo x >> \"$0\"", marker})(nil)
		assert.NoFileExists(t, marker)
		for i := range 2 {
			assert.True(t, E.IsRight(cmd()))
			data, err := os.ReadFile(marker)
			assert.NoError(t, err)
			assert.Len(t, data, 2*(i+1))
		}
	})
}

func TestCommand_Failure(t *testing.T) {
	t.Run("non zero exit fails", func(t *testing.T) {
		if _, err := osexec.LookPath("sh"); err != nil {
			t.Skip("sh not available")
		}
		cmd := Command("sh")([]string{"-c", "exit 1"})(nil)
		assert.True(t, E.IsLeft(cmd()))
	})
}
