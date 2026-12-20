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
	"text/template"

	E "github.com/IBM/fp-go/v2/either"
)

var (
	templateFunctions = template.FuncMap{}
)

// Parse parses tmpl as a text template called name with the template functions
// of this package registered and returns the template or the parse error.
func Parse(name, tmpl string) E.Either[error, *template.Template] {
	return E.TryCatchError(template.New(name).Funcs(templateFunctions).Parse(tmpl))
}
