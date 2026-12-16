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

package effect

import (
	"context"

	thunk "github.com/IBM/fp-go/v2/context/readerioresult"
	"github.com/IBM/fp-go/v2/context/readerreaderioresult"
	"github.com/IBM/fp-go/v2/idiomatic/context/readerresult"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/reader"
)

// Provide supplies the dependencies to an effect, converting it to a Thunk.
// This is the first step in running an effect - it eliminates the dependency
// type C by providing the required dependency value. The resulting Thunk still
// needs the runtime context.Context, which RunSync supplies.
//
// # Type Parameters
//
//   - A: The type of the success value. It cannot be inferred through the
//     returned function, so it must be given explicitly: Provide[A](deps)
//   - C: The dependency type required by the effect (inferred from c)
//
// # Parameters
//
//   - c: The dependencies to provide to the effect
//
// # Returns
//
//   - func(Effect[C, A]) ReaderIOResult[A]: A function that converts an effect to a thunk
//
// # Example
//
//	deps := MyDeps{APIKey: "secret"}
//	eff := effect.Of[MyDeps](42)
//	thunk := effect.Provide[int](deps)(eff)
//	// thunk is now a ReaderIOResult[int] that can be run
func Provide[A, C any](c C) thunk.Kleisli[Effect[C, A], A] {
	return readerreaderioresult.Read[A](c)
}

// RunSync executes a Thunk synchronously, converting it to a standard Go function.
// This is the final step in running an effect - it executes the IO operations
// and returns the result as a standard (value, error) tuple.
//
// # Type Parameters
//
//   - A: The type of the success value
//
// # Parameters
//
//   - fa: The thunk to execute
//
// # Returns
//
//   - readerresult.ReaderResult[A]: A function that takes a context.Context and returns (A, error)
//
// # Example
//
//	deps := MyDeps{APIKey: "secret"}
//	eff := effect.Of[MyDeps](42)
//	thunk := effect.Provide[int](deps)(eff)
//	readerResult := effect.RunSync(thunk)
//	value, err := readerResult(context.Background())
//	// value == 42, err == nil
//
// # Complete Example
//
//	// Typical usage pattern:
//	result, err := effect.RunSync(
//		effect.Provide[string](myDeps)(myEffect),
//	)(context.Background())
func RunSync[A any](fa ReaderIOResult[A]) readerresult.ReaderResult[A] {
	return readerresult.FromReaderResult(reader.Map[context.Context](io.Run[Result[A]])(fa))
}
