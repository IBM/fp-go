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

package cli

import (
	"fmt"
	"os"

	A "github.com/IBM/fp-go/v2/array"
	C "github.com/urfave/cli/v3"
)

func nonGenericIOEither(param string) string {
	return fmt.Sprintf("IOEither[E, %s]", param)
}

func generateIOEitherUneitherize(f, fg *os.File, i int) {
	types, args := seq("T%d", ", ", 1, i), seq(", T%d", "", 1, i)
	// non generic version
	fmt.Fprintf(f, "\n// Uneitherize%d converts a function with %d parameters returning a tuple into a function with %d parameters returning a [IOEither[error, R]]\n", i, i+1, i)
	fmt.Fprintf(f, "func Uneitherize%d[F ~func(%s) IOEither[error, R]%s, R any](f F) func(%s) (R, error) {\n", i, types, args, types)
	fmt.Fprintf(f, "  return G.Uneitherize%d[IOEither[error, R]](f)\n}\n", i)

	// generic version
	fmt.Fprintf(fg, "\n// Uneitherize%[1]d converts a function with %[1]d parameters returning a tuple into a function with %[1]d parameters returning a [GIOA]\n", i)
	fmt.Fprintf(fg, "func Uneitherize%d[GIOA ~func() ET.Either[error, R], GTA ~func(%s) GIOA%s, R any](f GTA) func(%s) (R, error) {\n", i, types, args, types)
	fmt.Fprintf(fg, "  return func(%s) (R, error) {\n", seq("t%[1]d T%[1]d", ", ", 1, i))
	fmt.Fprintf(fg, "    return ET.Unwrap(f(%s)())\n  }\n}\n", seq("t%d", ", ", 1, i))
}

func generateIOEitherEitherize(f, fg *os.File, i int) {
	types, args := seq("T%d", ", ", 1, i), seq(", T%d", "", 1, i)
	// non generic version
	fmt.Fprintf(f, "\n// Eitherize%d converts a function with %d parameters returning a tuple into a function with %d parameters returning a [IOEither[error, R]]\n", i, i+1, i)
	fmt.Fprintf(f, "func Eitherize%d[F ~func(%s) (R, error)%s, R any](f F) func(%s) IOEither[error, R] {\n", i, types, args, types)
	fmt.Fprintf(f, "  return G.Eitherize%d[IOEither[error, R]](f)\n}\n", i)

	// generic version
	fmt.Fprintf(fg, "\n// Eitherize%[1]d converts a function with %[1]d parameters returning a tuple into a function with %[1]d parameters returning a [GIOA]\n", i)
	fmt.Fprintf(fg, "func Eitherize%d[GIOA ~func() ET.Either[error, R], F ~func(%s) (R, error)%s, R any](f F) func(%s) GIOA {\n", i, types, args, types)
	fmt.Fprintf(fg, "  e := ET.Eitherize%d(f)\n", i)
	fmt.Fprintf(fg, "  return func(%s) GIOA {\n", seq("t%[1]d T%[1]d", ", ", 1, i))
	fmt.Fprintf(fg, "    return func() ET.Either[error, R] {\n      return e(%s)\n    }}\n}\n", seq("t%d", ", ", 1, i))
}

// IOEitherCommand creates the command that generates the arity dependent helpers of IOEither.
func IOEitherCommand() *C.Command {
	return generatorCommand("ioeither", "generate code for IOEither", "", true, func(f, fg *os.File, pkg string, count int) {
		writeImports(f, pkg, fmt.Sprintf(`
import (
	G "github.com/IBM/fp-go/v2/%s/generic"	
	"github.com/IBM/fp-go/v2/internal/apply"
	"github.com/IBM/fp-go/v2/tuple"
)
`, pkg))
		writeGenericImports(fg, `
import (
	ET "github.com/IBM/fp-go/v2/either"
)
`)
		sequences := generateGenericSequences(nonGenericIOEither, A.From("E"))
		for i := 0; i <= count; i++ {
			generateIOEitherEitherize(f, fg, i)
			generateIOEitherUneitherize(f, fg, i)
			if i > 0 {
				sequences(f, i)
			}
		}
	})
}
