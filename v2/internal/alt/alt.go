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

package alt

import (
	F "github.com/IBM/fp-go/v2/function"
)

// AltAllArray folds a slice of alternatives into one, starting with startWith
// and combining from left to right with falt.
func AltAllArray[HKTA any](
	falt AltType[HKTA],
) func(HKTA) func([]HKTA) HKTA {
	return func(startWith HKTA) func([]HKTA) HKTA {
		return func(as []HKTA) HKTA {
			current := startWith
			for _, next := range as {
				current = falt(F.Constant(next))(current)
			}
			return current
		}
	}
}

// AltAllSeq folds a sequence of alternatives into one, starting with startWith
// and combining from left to right with falt.
func AltAllSeq[HKTA any](
	falt AltType[HKTA],
) func(HKTA) func(Seq[HKTA]) HKTA {
	return func(startWith HKTA) func(Seq[HKTA]) HKTA {
		return func(as Seq[HKTA]) HKTA {
			current := startWith
			for next := range as {
				current = falt(F.Constant(next))(current)
			}
			return current
		}
	}
}
