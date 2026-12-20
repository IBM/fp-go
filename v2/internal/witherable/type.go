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

package witherable

import (
	"github.com/IBM/fp-go/v2/internal/filterable"
)

type (
	Option[A any]       = filterable.Option[A]
	Separated[A, B any] = filterable.Separated[A, B]
)

// HKTWA = W[A]
// HKTFOB = F[Option[B]]
// HKTFWB = F[W[B]]
type WitherType[A, HKTWA, HKTFOB, HKTFWB any] = func(func(A) HKTFOB) func(HKTWA) HKTFWB

// HKTWA = W[A]
// HKTFEBC = F[Either[B, C]]
// HKTSWBC = F[Either[W[B], W[C]]]
type WiltType[A, HKTWA, HKTFEBC, HKTSWBC any] = func(func(A) HKTFEBC) func(HKTWA) HKTSWBC
