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

package templates

import (
	"strings"
	"testing"
	"text/template"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/stretchr/testify/assert"
)

func TestParse_Success(t *testing.T) {
	t.Run("parses and executes a template", func(t *testing.T) {
		tmpl := F.Pipe1(Parse("greeting", "Hello {{.}}"), E.Fold(
			func(e error) *template.Template { t.Fatal(e); return nil },
			F.Identity[*template.Template],
		))
		var sb strings.Builder
		assert.NoError(t, tmpl.Execute(&sb, "World"))
		assert.Equal(t, "Hello World", sb.String())
		assert.Equal(t, "greeting", tmpl.Name())
	})
}

func TestParse_Failure(t *testing.T) {
	t.Run("returns the parse error", func(t *testing.T) {
		assert.True(t, E.IsLeft(Parse("broken", "{{.")))
	})
}
