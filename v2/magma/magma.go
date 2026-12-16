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

package magma

import F "github.com/IBM/fp-go/v2/function"

// Magma is a set together with a closed binary operation Concat.
type Magma[A any] interface {
	Concat(x A, y A) A
}

type magma[A any] struct {
	c func(A, A) A
}

func (m magma[A]) Concat(x, y A) A {
	return m.c(x, y)
}

// MakeMagma creates a Magma from a binary operation.
func MakeMagma[A any](c func(A, A) A) Magma[A] {
	return magma[A]{c: c}
}

// Reverse returns the Magma that applies the operation of m with swapped arguments.
func Reverse[A any](m Magma[A]) Magma[A] {
	return MakeMagma(F.Swap(m.Concat))
}

// FilterFirst returns a Magma transformer that combines x and y only if p(x) holds, otherwise it returns y.
func FilterFirst[A any](p func(A) bool) func(Magma[A]) Magma[A] {
	return func(m Magma[A]) Magma[A] {
		c := m.Concat
		return MakeMagma(func(x, y A) A {
			if p(x) {
				return c(x, y)
			}
			return y
		})
	}
}

// FilterSecond returns a Magma transformer that combines x and y only if p(y) holds, otherwise it returns x.
func FilterSecond[A any](p func(A) bool) func(Magma[A]) Magma[A] {
	return func(m Magma[A]) Magma[A] {
		c := m.Concat
		return MakeMagma(func(x, y A) A {
			if p(y) {
				return c(x, y)
			}
			return x
		})
	}
}

// First returns the Magma that always selects its first argument.
func First[A any]() Magma[A] {
	return MakeMagma(F.First[A, A])
}

// Second returns the Magma that always selects its second argument.
func Second[A any]() Magma[A] {
	return MakeMagma(F.Second[A, A])
}

// Endo returns a Magma transformer that applies f to both arguments before combining them.
func Endo[A any](f func(A) A) func(Magma[A]) Magma[A] {
	return func(m Magma[A]) Magma[A] {
		c := m.Concat
		return MakeMagma(func(x, y A) A {
			return c(f(x), f(y))
		})
	}
}
