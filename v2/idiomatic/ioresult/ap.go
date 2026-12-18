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

package ioresult

import (
	"github.com/IBM/fp-go/v2/idiomatic/result"
)

// MonadApFirst combines two effectful actions, keeping only the result of the first.
//
//go:inline
func MonadApFirst[A, B any](first IOResult[A], second IOResult[B]) IOResult[A] {
	// fused: apply.MonadApFirst builds a Map closure and a curried Constant1 per run;
	// like the parallel Ap, first runs on a new goroutine, second on the calling one, the error of first wins
	return func() (A, error) {
		a, aerr, _, berr := runPar(first, second)
		if aerr != nil {
			return result.Left[A](aerr)
		}
		if berr != nil {
			return result.Left[A](berr)
		}
		return result.Of(a)
	}
}

// ApFirst combines two effectful actions, keeping only the result of the first.
//
//go:inline
func ApFirst[A, B any](second IOResult[B]) Operator[A, A] {
	return func(first IOResult[A]) IOResult[A] {
		return MonadApFirst(first, second)
	}
}

// MonadApSecond combines two effectful actions, keeping only the result of the second.
//
//go:inline
func MonadApSecond[A, B any](first IOResult[A], second IOResult[B]) IOResult[B] {
	// fused: see MonadApFirst
	return func() (B, error) {
		_, aerr, b, berr := runPar(first, second)
		if aerr != nil {
			return result.Left[B](aerr)
		}
		if berr != nil {
			return result.Left[B](berr)
		}
		return result.Of(b)
	}
}

// ApSecond combines two effectful actions, keeping only the result of the second.
//
//go:inline
func ApSecond[A, B any](second IOResult[B]) Operator[A, B] {
	return func(first IOResult[A]) IOResult[B] {
		return MonadApSecond(first, second)
	}
}
