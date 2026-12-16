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

func eitherHKT(typeE string) func(typeA string) string {
	return func(typeA string) string {
		return fmt.Sprintf("Either[%s, %s]", typeE, typeA)
	}
}

// writeLift writes the function name<i> that converts a function F with i
// parameters returning from into a function with i parameters returning to.
// The body is the format of the returned expression, applied to the arguments.
func writeLift(f *os.File, name string, i int, from, to, body string) {
	types := seq("T%d", ", ", 0, i-1)
	fmt.Fprintf(f, "func %s%d[F ~func(%s) %s%s, R any](f F) func(%s) %s {\n", name, i, types, from, seq(", T%d", "", 0, i-1), types, to)
	fmt.Fprintf(f, "  return func(%s) %s {\n", seq("t%[1]d T%[1]d", ", ", 0, i-1), to)
	fmt.Fprintf(f, "    return %s\n  }\n}\n", fmt.Sprintf(body, seq("t%d", ", ", 0, i-1)))
}

func generateUneitherize(f *os.File, i int) {
	fmt.Fprintf(f, "\n// Uneitherize%[1]d converts a function with %[1]d parameters returning an Either into a function with %[1]d parameters returning a tuple\n// The inverse function is [Eitherize%[1]d]\n", i)
	writeLift(f, "Uneitherize", i, "Either[error, R]", "(R, error)", "UnwrapError(f(%s))")
}

func generateEitherize(f *os.File, i int) {
	fmt.Fprintf(f, "\n// Eitherize%[1]d converts a function with %[1]d parameters returning a tuple into a function with %[1]d parameters returning an Either\n// The inverse function is [Uneitherize%[1]d]\n", i)
	writeLift(f, "Eitherize", i, "(R, error)", "Either[error, R]", "TryCatchError(f(%s))")
}

// importsApplyTuple imports internal/apply as A and tuple as T.
const importsApplyTuple = `
import (
	A "github.com/IBM/fp-go/v2/internal/apply"
	T "github.com/IBM/fp-go/v2/tuple"
)
`

// EitherCommand creates the command that generates the arity dependent helpers of Either.
func EitherCommand() *C.Command {
	return generatorCommand("either", "generate code for Either", "", false, func(f, _ *os.File, pkg string, count int) {
		writeImports(f, pkg, importsApplyTuple)
		// zero level functions
		arities(f, 0, 0, generateEitherize, generateUneitherize)
		arities(f, 1, count, generateEitherize, generateUneitherize, generateSequences1(eitherHKT("E"), A.Of("E")))
	})
}
