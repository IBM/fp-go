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

package di

import (
	"fmt"
	"strconv"
	"sync/atomic"

	DIE "github.com/IBM/fp-go/v2/di/erasure"
	IO "github.com/IBM/fp-go/v2/io"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/result"
)

// Dependency describes the relationship to a service, that has a type and
// a behaviour such as required, option or lazy
type Dependency[T any] interface {
	DIE.Dependency
	// Unerase converts a value with erased type signature into a strongly typed value
	Unerase(val any) Result[T]
}

// InjectionToken uniquely identifies a dependency by giving it an Id, Type and name
type InjectionToken[T any] interface {
	Dependency[T]
	// Identity idenifies this dependency as a mandatory, required dependency, it will be resolved eagerly and injected as `T`.
	// If the dependency cannot be resolved, the resolution process fails
	Identity() Dependency[T]
	// Option identifies this dependency as optional, it will be resolved eagerly and injected as [Option[T]].
	// If the dependency cannot be resolved, the resolution process continues and the dependency is represented as [O.None[T]]
	Option() Dependency[Option[T]]
	// IOEither identifies this dependency as mandatory but it will be resolved lazily as a [IOResult[T]]. This
	// value is memoized to make sure the dependency is a singleton.
	// If the dependency cannot be resolved, the resolution process fails
	IOEither() Dependency[IOResult[T]]
	// IOOption identifies this dependency as optional but it will be resolved lazily as a [IOOption[T]]. This
	// value is memoized to make sure the dependency is a singleton.
	// If the dependency cannot be resolved, the resolution process continues and the dependency is represented as the none value.
	IOOption() Dependency[IOOption[T]]
}

// MultiInjectionToken uniquely identifies a dependency by giving it an Id, Type and name that can have multiple implementations.
// Implementations are provided via the [MultiInjectionToken.Item] injection token.
type MultiInjectionToken[T any] interface {
	// Container returns the injection token used to request an array of all provided items
	Container() InjectionToken[[]T]
	// Item returns the injection token used to provide an item
	Item() InjectionToken[T]
}

// makeID creates a generator of unique string IDs
func makeID() IO.IO[string] {
	var count atomic.Int64
	return func() string {
		return strconv.FormatInt(count.Add(1), 16)
	}
}

// genID is the common generator of unique string IDs
var genID = makeID()

type token[T any] struct {
	name            string
	id              string
	flag            int
	providerFactory Option[DIE.ProviderFactory]
	toType          result.Kleisli[any, T]
}

func (t *token[T]) Id() string {
	return t.id
}

func (t *token[T]) Flag() int {
	return t.flag
}

// String returns the name of the token for debugging and display purposes.
// The exact format is not a stable contract and may change across versions.
func (t *token[T]) String() string {
	return t.name
}

func (t *token[T]) Unerase(val any) Result[T] {
	return t.toType(val)
}

func (t *token[T]) ProviderFactory() Option[DIE.ProviderFactory] {
	return t.providerFactory
}

type injectionToken[T any] struct {
	token[T]
	option   Dependency[Option[T]]
	ioeither Dependency[IOResult[T]]
	iooption Dependency[IOOption[T]]
}

type multiInjectionToken[T any] struct {
	container *injectionToken[[]T]
	item      *injectionToken[T]
}

func (i *injectionToken[T]) Identity() Dependency[T] {
	return i
}

func (i *injectionToken[T]) Option() Dependency[Option[T]] {
	return i.option
}

func (i *injectionToken[T]) IOEither() Dependency[IOResult[T]] {
	return i.ioeither
}

func (i *injectionToken[T]) IOOption() Dependency[IOOption[T]] {
	return i.iooption
}

func (m *multiInjectionToken[T]) Container() InjectionToken[[]T] {
	return m.container
}

func (m *multiInjectionToken[T]) Item() InjectionToken[T] {
	return m.item
}

// behaviours returns the flags of the identity, option, ioeither and iooption variants of a token of a type
func behaviours(typ int) [4]int {
	return [4]int{typ | DIE.IDENTITY, typ | DIE.OPTION, typ | DIE.IOEITHER, typ | DIE.IOOPTION}
}

// makeInjectionTokenWithID creates an [InjectionToken] whose variants share the same id and carry the given flags
func makeInjectionTokenWithID[T any](name, id string, flags [4]int, toIdentity result.Kleisli[any, T], providerFactory Option[DIE.ProviderFactory]) *injectionToken[T] {
	return &injectionToken[T]{
		token[T]{name, id, flags[0], providerFactory, toIdentity},
		&token[Option[T]]{fmt.Sprintf("Option[%s]", name), id, flags[1], providerFactory, toOptionType(toIdentity)},
		&token[IOResult[T]]{fmt.Sprintf("IOEither[%s]", name), id, flags[2], providerFactory, toIOEitherType(toIdentity)},
		&token[IOOption[T]]{fmt.Sprintf("IOOption[%s]", name), id, flags[3], providerFactory, toIOOptionType(toIdentity)},
	}
}

// makeInjectionToken create a unique [InjectionToken] for a specific type
func makeInjectionToken[T any](name string, providerFactory Option[DIE.ProviderFactory]) InjectionToken[T] {
	return makeInjectionTokenWithID(name, genID(), behaviours(0), toType[T](), providerFactory)
}

// MakeToken create a unique [InjectionToken] for a specific type
func MakeToken[T any](name string) InjectionToken[T] {
	return makeInjectionToken[T](name, O.None[DIE.ProviderFactory]())
}

// MakeToken create a unique [InjectionToken] for a specific type
func MakeTokenWithDefault[T any](name string, providerFactory DIE.ProviderFactory) InjectionToken[T] {
	return makeInjectionToken[T](name, O.Of(providerFactory))
}

// MakeMultiToken creates a [MultiInjectionToken]
func MakeMultiToken[T any](name string) MultiInjectionToken[T] {
	id := genID()
	toItem := toType[T]()
	// multi tokens have no default provider
	none := O.None[DIE.ProviderFactory]()
	return &multiInjectionToken[T]{
		// the lazy variants of the container carry the OPTION instead of the MULTI type flag, kept for compatibility
		makeInjectionTokenWithID(fmt.Sprintf("Container[%s]", name), id,
			[4]int{DIE.MULTI | DIE.IDENTITY, DIE.MULTI | DIE.OPTION, DIE.OPTION | DIE.IOEITHER, DIE.OPTION | DIE.IOOPTION},
			toArrayType(toItem), none),
		makeInjectionTokenWithID(fmt.Sprintf("Item[%s]", name), id, behaviours(DIE.ITEM), toItem, none),
	}
}
