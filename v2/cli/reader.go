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

	C "github.com/urfave/cli/v3"
)

// importsGeneric imports the generic subpackage of the package as G.
const importsGeneric = `
import (
	G "github.com/IBM/fp-go/v2/%s/generic"	
)
`

func generateReaderFrom(f, fg *os.File, i int) {
	types, args := seq("T%d", ", ", 0, i-1), seq(", T%d", "", 0, i-1)
	// non generic version
	fmt.Fprintf(f, "\n// From%d converts a function with %d parameters returning a [R] into a function with %d parameters returning a [Reader[C, R]]\n// The first parameter is considered to be the context [C] of the reader\n", i, i+1, i)
	fmt.Fprintf(f, "func From%d[F ~func(C%s) R%s, C, R any](f F) func(%s) Reader[C, R] {\n", i, args, args, types)
	fmt.Fprintf(f, "  return G.From%d[Reader[C, R]](f)\n}\n", i)

	// generic version
	fmt.Fprintf(fg, "\n// From%d converts a function with %d parameters returning a [R] into a function with %d parameters returning a [GRA]\n// The first parameter is considered to be the context [C].\n", i, i+1, i)
	fmt.Fprintf(fg, "func From%d[GRA ~func(C) R, F ~func(C%s) R%s, C, R any](f F) func(%s) GRA {\n", i, args, args, types)
	fmt.Fprintf(fg, "  return func(%s) GRA {\n", seq("t%[1]d T%[1]d", ", ", 0, i-1))
	fmt.Fprintf(fg, "    return MakeReader[GRA](func(r C) R {\n      return f(r%s)\n    })\n  }\n}\n", seq(", t%d", "", 0, i-1))
}

// ReaderCommand creates the command that generates the arity dependent helpers of Reader.
func ReaderCommand() *C.Command {
	return generatorCommand("reader", "generate code for Reader", "", true, func(f, fg *os.File, pkg string, count int) {
		writeImports(f, pkg, fmt.Sprintf(importsGeneric, pkg))
		writeGenericImports(fg, "")
		for i := 0; i <= count; i++ {
			generateReaderFrom(f, fg, i)
		}
	})
}
