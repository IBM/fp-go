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

var contextReaderIOEitherContext = readerContext{ctx: "context.Context", typeParams: "R", readerType: "ReaderIOEither[R]"}

func generateContextReaderIOEitherEitherize(f, fg *os.File, i int) {
	contextReaderIOEitherContext.writeEitherize(f, fg, i,
		fmt.Sprintf("\n// Eitherize%[1]d converts a function with %[1]d parameters returning a tuple into a function with %[1]d parameters returning a [ReaderIOEither[R]]\n// The inverse function is [Uneitherize%[1]d]\n", i),
		fmt.Sprintf("\n// Eitherize%[1]d converts a function with %[1]d parameters returning a tuple into a function with %[1]d parameters returning a [GRA]\n// The inverse function is [Uneitherize%[1]d]\n", i),
		fmt.Sprintf("  return RE.Eitherize%d[GRA](f)\n}\n", i),
	)
}

func generateContextReaderIOEitherUneitherize(f, fg *os.File, i int) {
	contextReaderIOEitherContext.writeUneitherize(f, fg, i,
		fmt.Sprintf("\n// Uneitherize%d converts a function with %d parameters returning a [ReaderIOEither[R]] into a function with %d parameters returning a tuple.\n// The first parameter is considered to be the [context.Context].\n", i, i+1, i),
		fmt.Sprintf("\n// Uneitherize%[1]d converts a function with %[1]d parameters returning a [GRA] into a function with %[1]d parameters returning a tuple.\n// The first parameter is considered to be the [context.Context].\n", i),
	)
}

func nonGenericContextReaderIOEither(param string) string {
	return fmt.Sprintf("ReaderIOEither[%s]", param)
}

// ContextReaderIOEitherCommand creates the command that generates the arity dependent helpers of context/readerioresult.
func ContextReaderIOEitherCommand() *C.Command {
	return generatorCommand("contextreaderioeither", "generate code for ContextReaderIOEither", "", true, func(f, fg *os.File, pkg string, count int) {
		writePackage(f, pkg)
		fmt.Fprintf(f, `
import (
	"context"

	G "github.com/IBM/fp-go/v2/context/%s/generic"
	"github.com/IBM/fp-go/v2/internal/apply"
	"github.com/IBM/fp-go/v2/tuple"
)
`, pkg)
		writePackage(fg, "generic")
		fmt.Fprint(fg, `
import (
	"context"

	E "github.com/IBM/fp-go/v2/either"
	RE "github.com/IBM/fp-go/v2/readerioeither/generic"
)
`)
		sequences := generateGenericSequences(nonGenericContextReaderIOEither, nil)
		for i := 0; i <= count; i++ {
			generateContextReaderIOEitherEitherize(f, fg, i)
			generateContextReaderIOEitherUneitherize(f, fg, i)
			if i > 0 {
				sequences(f, i)
			}
		}
	})
}
