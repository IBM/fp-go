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

package generic

import (
	F "github.com/IBM/fp-go/v2/function"
	C "github.com/IBM/fp-go/v2/internal/common"
	OP "github.com/IBM/fp-go/v2/optics/optional"
	RR "github.com/IBM/fp-go/v2/record/generic"
)

// AtKey returns a Optional that gets and sets properties of a map
func AtKey[M ~map[K]V, K comparable, V any](key K) C.Optional[M, V] {
	return OP.MakeOptionalCurried(RR.Lookup[M](key), F.Bind1st(RR.UpsertAt[M, K, V], key))
}
