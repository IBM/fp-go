package common

import (
	"fmt"

	"github.com/IBM/fp-go/v2/endomorphism"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/functor"
)

type (

	// lensTag holds the display metadata for a Lens[S, A].
	//
	// It is embedded in Lens[S, A] as a non-generic carrier so that the
	// formatting and logging methods (String, Format, LogValue)
	// are compiled once and shared across all type-parameter instantiations,
	// rather than being duplicated for every distinct Lens[S, A].
	lensTag struct {
		// n is the end-user-facing name of the lens (e.g. "Person.Name").
		// It is returned by String() and LogValue().
		n string

		// parts holds the names of the operands of a composed lens. When it is
		// set, the name is n[parts[0] -> parts[1]], assembled only when it is
		// displayed, so that composing lenses does not format strings.
		parts *[2]lensTag
	}

	// Lens is a functional reference to a subpart of a data structure.
	//
	// A Lens[S, A] provides a composable way to focus on a field of type A within
	// a structure of type S. It consists of two operations:
	//   - Get: Extracts the focused value from the structure (S → A)
	//   - Set: Updates the focused value in the structure, returning a new structure (A → S → S)
	//
	// Lenses maintain immutability by always returning new copies of the structure
	// when setting values, never modifying the original.
	//
	// Type Parameters:
	//   - S: The source/structure type (the whole)
	//   - A: The focus/field type (the part)
	//
	// Lens Laws:
	//
	// A well-behaved lens must satisfy three laws:
	//
	// 1. GetSet (You get what you set):
	//    lens.Set(lens.Get(s))(s) == s
	//
	// 2. SetGet (You set what you get):
	//    lens.Get(lens.Set(a)(s)) == a
	//
	// 3. SetSet (Setting twice is the same as setting once):
	//    lens.Set(a2)(lens.Set(a1)(s)) == lens.Set(a2)(s)
	//
	// Example Usage:
	//
	//	type Person struct {
	//	    Name string
	//	    Age  int
	//	}
	//
	//	// Create a lens focusing on the Name field
	//	nameLens := lens.MakeLens(
	//	    func(p Person) string { return p.Name },
	//	    func(name string) func(Person) Person {
	//	        return func(p Person) Person {
	//	            return Person{Name: name, Age: p.Age}
	//	        }
	//	    },
	//	)
	//
	//	person := Person{Name: "Alice", Age: 30}
	//	name := nameLens.Get(person)           // Returns: "Alice"
	//	updated := nameLens.Set("Bob")(person) // Returns: Person{Name: "Bob", Age: 30}
	//	// Original person remains unchanged (immutability preserved)
	Lens[S, A any] struct {
		lensTag

		// Get extracts the focused value of type A from structure S.
		Get func(s S) A

		// Set returns a function that updates the focused value in structure S.
		// The returned function takes a structure S and returns a new structure S
		// with the focused value updated to a. The original structure is never modified.
		//
		// Lenses are immutable values: Modify and composition use the setter the
		// lens was constructed with, so assigning a different function to Set on
		// a copy of a lens built by MakeLens is not seen by them. Construct a new
		// lens instead.
		Set func(a A) Endomorphism[S]

		// set is the uncurried form of Set, set.set(s, a) == Set(a)(s). It is
		// nil for lenses created from a curried setter (or as a literal), in
		// which case Set is used. Composition and Modify use it to avoid
		// building an endomorphism per update.
		set lensSetter[S, A]
	}

	// LensKleisli represents a function that takes a value of type A and returns a Lens[S, B].
	// This is useful for composing lenses in a monadic style, allowing for dynamic lens creation
	// based on input values.
	//
	// Type Parameters:
	//   - S: The source/structure type
	//   - A: The input type
	//   - B: The focus type of the resulting lens
	LensKleisli[S, A, B any] = func(A) Lens[S, B]

	// LensOperator is a specialized Kleisli that takes a Lens[S, A] and returns a Lens[S, B].
	// This enables lens transformations and compositions where one lens is used to derive another.
	//
	// Type Parameters:
	//   - S: The source/structure type
	//   - A: The focus type of the input lens
	//   - B: The focus type of the resulting lens
	LensOperator[S, A, B any] = LensKleisli[S, Lens[S, A], B]
)

// lensSetCopy wraps a setter for a pointer into a setter that first creates a copy before
// modifying that copy
func lensSetCopy[SET ~func(*S, A) *S, S, A any](setter SET) func(s *S, a A) *S {

	var empty S
	safeSet := func(s *S, a A) *S {
		// make sure we have a total implementation
		cpy := *s
		return setter(&cpy, a)
	}

	return func(s *S, a A) *S {
		// make sure we have a total implementation
		if s != nil {
			return safeSet(s, a)
		}
		// fallback to the empty object
		return safeSet(&empty, a)
	}
}

// lensSetCopyWithEq wraps a setter for a pointer into a setter that first creates a copy before
// modifying that copy, but skips the copy entirely when the new value is equal to the current
// one according to pred. This is intentionally independent of the type parameters of the
// enclosing Lens[S, A] to avoid per-instantiation code bloat.
func lensSetCopyWithEq[GET ~func(*S) A, SET ~func(*S, A) *S, S, A any](pred EQ.Eq[A], getter GET, setter SET) func(s *S, a A) *S {

	var empty S
	safeSet := func(s *S, a A) *S {
		if pred.Equals(getter(s), a) {
			return s
		}
		// we need to make a copy
		cpy := *s
		return setter(&cpy, a)
	}

	return func(s *S, a A) *S {
		// make sure we have a total implementation
		if s != nil {
			return safeSet(s, a)
		}
		// fallback to the empty object
		return safeSet(&empty, a)
	}
}

// lensSetCopyCurried wraps a setter for a pointer into a setter that first creates a copy before
// modifying that copy
func lensSetCopyCurried[SET ~func(A) Endomorphism[*S], S, A any](setter SET) func(A) Endomorphism[*S] {
	var empty S

	return func(a A) Endomorphism[*S] {
		seta := setter(a)

		safeSet := func(s *S) *S {
			// make sure we have a total implementation
			cpy := *s
			return seta(&cpy)
		}

		return func(s *S) *S {
			// make sure we have a total implementation
			if s != nil {
				return safeSet(s)
			}
			// fallback to the empty object
			return safeSet(&empty)
		}
	}
}

// MakeLens creates a [Lens] based on a getter and a setter F.
//
// The setter must create a (shallow) copy of the data structure. This happens automatically
// when the data is passed by value. For pointer-based structures, use [MakeLensRef] instead.
// For other reference types (slices, maps), ensure the setter creates a copy.
//
// Type Parameters:
//   - GET: Getter function type (S → A)
//   - SET: Setter function type (S, A → S)
//   - S: Source structure type
//   - A: Focus/field type
//
// Parameters:
//   - get: Function to extract value A from structure S
//   - set: Function to update value A in structure S, returning a new S
//
// Returns:
//   - A Lens[S, A] that can get and set values immutably
//
// Example:
//
//	type Person struct {
//	    Name string
//	    Age  int
//	}
//
//	nameLens := lens.MakeLens(
//	    func(p Person) string { return p.Name },
//	    func(p Person, name string) Person {
//	        p.Name = name
//	        return p
//	    },
//	)
//
//	person := Person{Name: "Alice", Age: 30}
//	name := nameLens.Get(person)           // "Alice"
//	updated := nameLens.Set("Bob")(person) // Person{Name: "Bob", Age: 30}
//
//go:inline
func MakeLens[GET ~func(S) A, SET ~func(S, A) S, S, A any](get GET, set SET) Lens[S, A] {
	return MakeLensWithName(get, set, "Lens")
}

// MakeLensWithName creates a [Lens] with a custom name for debugging and logging.
//
// This is identical to [MakeLens] but allows you to specify a name that will be used
// when the lens is printed or formatted. The name is useful for debugging complex lens
// compositions and understanding which lens is being used in error messages or logs.
//
// The setter must create a (shallow) copy of the data structure. This happens automatically
// when the data is passed by value. For pointer-based structures, use [MakeLensRef] instead.
//
// Type Parameters:
//   - GET: Getter function type (S → A)
//   - SET: Setter function type (S, A → S)
//   - S: Source structure type
//   - A: Focus/field type
//
// Parameters:
//   - get: Function to extract value A from structure S
//   - set: Function to update value A in structure S, returning a new S
//   - name: A descriptive name for the lens (used in String() and Format())
//
// Returns:
//   - A Lens[S, A] with the specified name
//
// Example:
//
//	type Person struct {
//	    Name string
//	    Age  int
//	}
//
//	nameLens := lens.MakeLensWithName(
//	    func(p Person) string { return p.Name },
//	    func(p Person, name string) Person {
//	        p.Name = name
//	        return p
//	    },
//	    "Person.Name",
//	)
//
//	fmt.Printf("Using lens: %s\n", nameLens)  // Prints: "Using lens: Person.Name"
//
//go:inline
func MakeLensWithName[GET ~func(S) A, SET ~func(S, A) S, S, A any](get GET, set SET, name string) Lens[S, A] {
	return Lens[S, A]{lensTag: makeLensName(name), Get: get, Set: F.Bind2of2(set), set: uncurriedSetter[S, A](set)}
}

// MakeLensCurried creates a [Lens] with a curried setter F.
//
// This is similar to [MakeLens] but accepts a curried setter (A → S → S) instead of
// an uncurried one (S, A → S). The curried form is more composable in functional pipelines.
//
// The setter must create a (shallow) copy of the data structure. This happens automatically
// when the data is passed by value. For pointer-based structures, use [MakeLensRefCurried].
//
// Type Parameters:
//   - GET: Getter function type (S → A)
//   - SET: Curried setter function type (A → S → S)
//   - S: Source structure type
//   - A: Focus/field type
//
// Parameters:
//   - get: Function to extract value A from structure S
//   - set: Curried function to update value A in structure S
//
// Returns:
//   - A Lens[S, A] that can get and set values immutably
//
// Example:
//
//	nameLens := lens.MakeLensCurried(
//	    func(p Person) string { return p.Name },
//	    func(name string) func(Person) Person {
//	        return func(p Person) Person {
//	            p.Name = name
//	            return p
//	        }
//	    },
//	)
//
//go:inline
func MakeLensCurried[GET ~func(S) A, SET ~func(A) Endomorphism[S], S, A any](get GET, set SET) Lens[S, A] {
	return MakeLensCurriedWithName(get, set, "Lens")
}

func makeLensName(name string) lensTag {
	return lensTag{n: name}
}

// MakeLensCurriedWithName creates a [Lens] with a curried setter and a custom name.
//
// This combines the benefits of [MakeLensCurried] (curried setter for better composition)
// with [MakeLensWithName] (custom name for debugging). The name is useful for debugging
// complex lens compositions and understanding which lens is being used in error messages or logs.
//
// The setter must create a (shallow) copy of the data structure. This happens automatically
// when the data is passed by value. For pointer-based structures, use [MakeLensRefCurried].
//
// Type Parameters:
//   - GET: Getter function type (S → A)
//   - SET: Curried setter function type (A → S → S)
//   - S: Source structure type
//   - A: Focus/field type
//
// Parameters:
//   - get: Function to extract value A from structure S
//   - set: Curried function to update value A in structure S
//   - name: A descriptive name for the lens (used in String() and Format())
//
// Returns:
//   - A Lens[S, A] with the specified name
//
// Example:
//
//	type Person struct {
//	    Name string
//	    Age  int
//	}
//
//	nameLens := lens.MakeLensCurriedWithName(
//	    func(p Person) string { return p.Name },
//	    func(name string) func(Person) Person {
//	        return func(p Person) Person {
//	            p.Name = name
//	            return p
//	        }
//	    },
//	    "Person.Name",
//	)
//
//	fmt.Printf("Using lens: %s\n", nameLens)  // Prints: "Using lens: Person.Name"
//
//go:inline
func MakeLensCurriedWithName[GET ~func(S) A, SET ~func(A) Endomorphism[S], S, A any](get GET, set SET, name string) Lens[S, A] {
	return Lens[S, A]{lensTag: makeLensName(name), Get: get, Set: set}
}

// MakeLensCurriedRefWithName creates a [Lens] for pointer-based structures with a curried setter
// and a custom name.
//
// This is the named variant of [MakeLensCurriedRefWithName] combined with automatic copy-on-write
// semantics for pointer receivers. The setter does not need to create a copy manually; the copy
// is applied by the wrapped curried setter produced by setCopyCurried. The name is used in
// String, Format, and LogValue for debugging and structured logging.
//
// Type Parameters:
//   - GET: Getter function type (*S → A)
//   - SET: Curried setter function type (A → *S → *S)
//   - S: Source structure type (will be used as *S)
//   - A: Focus/field type
//
// Parameters:
//   - get: Function to extract value A from pointer *S
//   - set: Curried function to update value A in pointer *S (copying handled automatically)
//   - name: A descriptive name for the lens (used in String() and Format())
//
// Returns:
//   - A Lens[*S, A] with the specified name
//
//go:inline
func MakeLensCurriedRefWithName[GET ~func(*S) A, SET ~func(A) Endomorphism[*S], S, A any](get GET, set SET, name string) Lens[*S, A] {
	return Lens[*S, A]{lensTag: makeLensName(name), Get: get, Set: lensSetCopyCurried(set)}
}

// MakeLensRef creates a [Lens] for pointer-based structures.
//
// Unlike [MakeLens], the setter does not need to create a copy manually. This function
// automatically wraps the setter to create a shallow copy of the pointed-to value before
// modification, ensuring immutability.
//
// This lens assumes that property A always exists in structure S (i.e., it's not optional).
//
// Type Parameters:
//   - GET: Getter function type (*S → A)
//   - SET: Setter function type (*S, A → *S)
//   - S: Source structure type (will be used as *S)
//   - A: Focus/field type
//
// Parameters:
//   - get: Function to extract value A from pointer *S
//   - set: Function to update value A in pointer *S (copying handled automatically)
//
// Returns:
//   - A Lens[*S, A] that can get and set values immutably on pointers
//
// Example:
//
//	type Person struct {
//	    Name string
//	    Age  int
//	}
//
//	nameLens := lens.MakeLensRef(
//	    func(p *Person) string { return p.Name },
//	    func(p *Person, name string) *Person {
//	        p.Name = name  // No manual copy needed
//	        return p
//	    },
//	)
//
//	person := &Person{Name: "Alice", Age: 30}
//	updated := nameLens.Set("Bob")(person)
//	// person.Name is still "Alice", updated is a new pointer with Name "Bob"
//
//go:inline
func MakeLensRef[GET ~func(*S) A, SET func(*S, A) *S, S, A any](get GET, set SET) Lens[*S, A] {
	return MakeLens(get, lensSetCopy(set))
}

// MakeLensRefWithName creates a [Lens] for pointer-based structures with a custom name.
//
// This combines [MakeLensRef] (automatic copying for pointer structures) with
// [MakeLensWithName] (custom name for debugging). The setter does not need to create
// a copy manually; this function automatically wraps it to ensure immutability.
// The name is useful for debugging complex lens compositions and understanding which
// lens is being used in error messages or logs.
//
// This lens assumes that property A always exists in structure S (i.e., it's not optional).
//
// Type Parameters:
//   - GET: Getter function type (*S → A)
//   - SET: Setter function type (*S, A → *S)
//   - S: Source structure type (will be used as *S)
//   - A: Focus/field type
//
// Parameters:
//   - get: Function to extract value A from pointer *S
//   - set: Function to update value A in pointer *S (copying handled automatically)
//   - name: A descriptive name for the lens (used in String() and Format())
//
// Returns:
//   - A Lens[*S, A] with the specified name
//
// Example:
//
//	type Person struct {
//	    Name string
//	    Age  int
//	}
//
//	nameLens := lens.MakeLensRefWithName(
//	    func(p *Person) string { return p.Name },
//	    func(p *Person, name string) *Person {
//	        p.Name = name  // No manual copy needed
//	        return p
//	    },
//	    "Person.Name",
//	)
//
//	person := &Person{Name: "Alice", Age: 30}
//	fmt.Printf("Using lens: %s\n", nameLens)  // Prints: "Using lens: Person.Name"
//	updated := nameLens.Set("Bob")(person)
//	// person.Name is still "Alice", updated is a new pointer with Name "Bob"
//
//go:inline
func MakeLensRefWithName[GET ~func(*S) A, SET func(*S, A) *S, S, A any](get GET, set SET, name string) Lens[*S, A] {
	return MakeLensWithName(get, lensSetCopy(set), name)
}

// MakeLensWithEq creates a [Lens] for pointer-based structures with equality optimization.
//
// This is similar to [MakeLensRef] but includes an optimization: if the new value equals
// the current value (according to the provided Eq predicate), the original pointer is returned
// unchanged instead of creating a copy. This can improve performance and reduce allocations
// when setting values that don't actually change the structure.
//
// The setter does not need to create a copy manually; this function automatically wraps it
// to ensure immutability when changes are made.
//
// This lens assumes that property A always exists in structure S (i.e., it's not optional).
//
// Type Parameters:
//   - GET: Getter function type (*S → A)
//   - SET: Setter function type (*S, A → *S)
//   - S: Source structure type (will be used as *S)
//   - A: Focus/field type
//
// Parameters:
//   - pred: Equality predicate to compare values of type A
//   - get: Function to extract value A from pointer *S
//   - set: Function to update value A in pointer *S (copying handled automatically)
//
// Returns:
//   - A Lens[*S, A] that can get and set values immutably on pointers with equality optimization
//
// Example:
//
//	type Person struct {
//	    Name string
//	    Age  int
//	}
//
//	nameLens := lens.MakeLensWithEq(
//	    eq.FromStrictEquals[string](),
//	    func(p *Person) string { return p.Name },
//	    func(p *Person, name string) *Person {
//	        p.Name = name  // No manual copy needed
//	        return p
//	    },
//	)
//
//	person := &Person{Name: "Alice", Age: 30}
//
//	// Setting the same value returns the original pointer (no copy)
//	same := nameLens.Set("Alice")(person)
//	// same == person (same pointer)
//
//	// Setting a different value creates a new copy
//	updated := nameLens.Set("Bob")(person)
//	// person.Name is still "Alice", updated is a new pointer with Name "Bob"
//
//go:inline
func MakeLensWithEq[GET ~func(*S) A, SET func(*S, A) *S, S, A any](pred EQ.Eq[A], get GET, set SET) Lens[*S, A] {
	return MakeLens(get, lensSetCopyWithEq(pred, get, set))
}

// MakeLensWithEqWithName creates a [Lens] for pointer-based structures with equality optimization and a custom name.
//
// This combines [MakeLensWithEq] (equality optimization) with [MakeLensWithName] (custom name for debugging).
// If the new value equals the current value (according to the provided Eq predicate), the original pointer
// is returned unchanged instead of creating a copy. The name is useful for debugging complex lens compositions.
//
// The setter does not need to create a copy manually; this function automatically wraps it
// to ensure immutability when changes are made.
//
// This lens assumes that property A always exists in structure S (i.e., it's not optional).
//
// Type Parameters:
//   - GET: Getter function type (*S → A)
//   - SET: Setter function type (*S, A → *S)
//   - S: Source structure type (will be used as *S)
//   - A: Focus/field type
//
// Parameters:
//   - pred: Equality predicate to compare values of type A
//   - get: Function to extract value A from pointer *S
//   - set: Function to update value A in pointer *S (copying handled automatically)
//   - name: A descriptive name for the lens (used in String() and Format())
//
// Returns:
//   - A Lens[*S, A] with equality optimization and the specified name
//
// Example:
//
//	type Person struct {
//	    Name string
//	    Age  int
//	}
//
//	nameLens := lens.MakeLensWithEqWithName(
//	    eq.FromStrictEquals[string](),
//	    func(p *Person) string { return p.Name },
//	    func(p *Person, name string) *Person {
//	        p.Name = name  // No manual copy needed
//	        return p
//	    },
//	    "Person.Name",
//	)
//
//	person := &Person{Name: "Alice", Age: 30}
//	fmt.Printf("Using lens: %s\n", nameLens)  // Prints: "Using lens: Person.Name"
//
//	// Setting the same value returns the original pointer (no copy)
//	same := nameLens.Set("Alice")(person)  // same == person
//
//	// Setting a different value creates a new copy
//	updated := nameLens.Set("Bob")(person)  // person.Name still "Alice"
//
//go:inline
func MakeLensWithEqWithName[GET ~func(*S) A, SET func(*S, A) *S, S, A any](pred EQ.Eq[A], get GET, set SET, name string) Lens[*S, A] {
	return MakeLensWithName(get, lensSetCopyWithEq(pred, get, set), name)
}

// MakeLensStrict creates a [Lens] for pointer-based structures with strict equality optimization.
//
// This is a convenience function that combines [MakeLensWithEq] with strict equality comparison (==).
// It's suitable for comparable types (primitives, strings, pointers, etc.) and provides the same
// optimization as MakeLensWithEq: if the new value equals the current value, the original pointer
// is returned unchanged instead of creating a copy.
//
// The setter does not need to create a copy manually; this function automatically wraps it
// to ensure immutability when changes are made.
//
// This lens assumes that property A always exists in structure S (i.e., it's not optional).
//
// Type Parameters:
//   - GET: Getter function type (*S → A)
//   - SET: Setter function type (*S, A → *S)
//   - S: Source structure type (will be used as *S)
//   - A: Focus/field type (must be comparable)
//
// Parameters:
//   - get: Function to extract value A from pointer *S
//   - set: Function to update value A in pointer *S (copying handled automatically)
//
// Returns:
//   - A Lens[*S, A] that can get and set values immutably on pointers with strict equality optimization
//
// Example:
//
//	type Person struct {
//	    Name string
//	    Age  int
//	}
//
//	// Using MakeLensStrict for a string field (comparable type)
//	nameLens := lens.MakeLensStrict(
//	    func(p *Person) string { return p.Name },
//	    func(p *Person, name string) *Person {
//	        p.Name = name  // No manual copy needed
//	        return p
//	    },
//	)
//
//	person := &Person{Name: "Alice", Age: 30}
//
//	// Setting the same value returns the original pointer (no copy)
//	same := nameLens.Set("Alice")(person)
//	// same == person (same pointer)
//
//	// Setting a different value creates a new copy
//	updated := nameLens.Set("Bob")(person)
//	// person.Name is still "Alice", updated is a new pointer with Name "Bob"
//
//go:inline
func MakeLensStrict[GET ~func(*S) A, SET func(*S, A) *S, S any, A comparable](get GET, set SET) Lens[*S, A] {
	return MakeLensWithEq(EQ.FromStrictEquals[A](), get, set)
}

// MakeLensStrictWithName creates a [Lens] for pointer-based structures with strict equality optimization and a custom name.
//
// This combines [MakeLensStrict] (strict equality optimization using ==) with [MakeLensWithName]
// (custom name for debugging). It's a convenience function suitable for comparable types
// (primitives, strings, pointers, etc.). If the new value equals the current value, the original
// pointer is returned unchanged instead of creating a copy. The name is useful for debugging.
//
// The setter does not need to create a copy manually; this function automatically wraps it
// to ensure immutability when changes are made.
//
// This lens assumes that property A always exists in structure S (i.e., it's not optional).
//
// Type Parameters:
//   - GET: Getter function type (*S → A)
//   - SET: Setter function type (*S, A → *S)
//   - S: Source structure type (will be used as *S)
//   - A: Focus/field type (must be comparable)
//
// Parameters:
//   - get: Function to extract value A from pointer *S
//   - set: Function to update value A in pointer *S (copying handled automatically)
//   - name: A descriptive name for the lens (used in String() and Format())
//
// Returns:
//   - A Lens[*S, A] with strict equality optimization and the specified name
//
// Example:
//
//	type Person struct {
//	    Name string
//	    Age  int
//	}
//
//	// Using MakeLensStrictWithName for a string field (comparable type)
//	nameLens := lens.MakeLensStrictWithName(
//	    func(p *Person) string { return p.Name },
//	    func(p *Person, name string) *Person {
//	        p.Name = name  // No manual copy needed
//	        return p
//	    },
//	    "Person.Name",
//	)
//
//	person := &Person{Name: "Alice", Age: 30}
//	fmt.Printf("Using lens: %s\n", nameLens)  // Prints: "Using lens: Person.Name"
//
//	// Setting the same value returns the original pointer (no copy)
//	same := nameLens.Set("Alice")(person)  // same == person
//
//	// Setting a different value creates a new copy
//	updated := nameLens.Set("Bob")(person)  // person.Name still "Alice"
//
//go:inline
func MakeLensStrictWithName[GET ~func(*S) A, SET func(*S, A) *S, S any, A comparable](get GET, set SET, name string) Lens[*S, A] {
	return MakeLensWithEqWithName(EQ.FromStrictEquals[A](), get, set, name)
}

// MakeLensRefCurried creates a [Lens] for pointer-based structures with a curried setter.
//
// This combines the benefits of [MakeLensRef] (automatic copying) with [MakeLensCurried]
// (curried setter for better composition). The setter does not need to create a copy manually;
// this function automatically wraps it to ensure immutability.
//
// This lens assumes that property A always exists in structure S (i.e., it's not optional).
//
// Type Parameters:
//   - S: Source structure type (will be used as *S)
//   - A: Focus/field type
//
// Parameters:
//   - get: Function to extract value A from pointer *S
//   - set: Curried function to update value A in pointer *S (copying handled automatically)
//
// Returns:
//   - A Lens[*S, A] that can get and set values immutably on pointers
//
// Example:
//
//	nameLens := lens.MakeLensRefCurried(
//	    func(p *Person) string { return p.Name },
//	    func(name string) func(*Person) *Person {
//	        return func(p *Person) *Person {
//	            p.Name = name  // No manual copy needed
//	            return p
//	        }
//	    },
//	)
//
//go:inline
func MakeLensRefCurried[S, A any](get func(*S) A, set func(A) Endomorphism[*S]) Lens[*S, A] {
	return MakeLensCurried(get, lensSetCopyCurried(set))
}

// MakeLensRefCurriedWithName creates a [Lens] for pointer-based structures with a curried setter and custom name.
//
// This combines the benefits of [MakeLensRefCurried] (automatic copying with curried setter)
// with [MakeLensWithName] (custom name for debugging). The setter does not need to create
// a copy manually; this function automatically wraps it to ensure immutability. The curried
// form is more composable in functional pipelines, and the name is useful for debugging.
//
// This lens assumes that property A always exists in structure S (i.e., it's not optional).
//
// Type Parameters:
//   - S: Source structure type (will be used as *S)
//   - A: Focus/field type
//
// Parameters:
//   - get: Function to extract value A from pointer *S
//   - set: Curried function to update value A in pointer *S (copying handled automatically)
//   - name: A descriptive name for the lens (used in String() and Format())
//
// Returns:
//   - A Lens[*S, A] with the specified name
//
// Example:
//
//	type Person struct {
//	    Name string
//	    Age  int
//	}
//
//	nameLens := lens.MakeLensRefCurriedWithName(
//	    func(p *Person) string { return p.Name },
//	    func(name string) func(*Person) *Person {
//	        return func(p *Person) *Person {
//	            p.Name = name  // No manual copy needed
//	            return p
//	        }
//	    },
//	    "Person.Name",
//	)
//
//	person := &Person{Name: "Alice", Age: 30}
//	fmt.Printf("Using lens: %s\n", nameLens)  // Prints: "Using lens: Person.Name"
//	updated := nameLens.Set("Bob")(person)
//	// person.Name is still "Alice", updated is a new pointer with Name "Bob"
//
//go:inline
func MakeLensRefCurriedWithName[S, A any](get func(*S) A, set func(A) Endomorphism[*S], name string) Lens[*S, A] {
	return MakeLensCurriedWithName(get, lensSetCopyCurried(set), name)
}

// lensId returns a [Lens] implementing the identity operation
func lensId[GET ~func(S) S, SET ~func(S, S) S, S any](creator func(get GET, set SET, name string) Lens[S, S]) Lens[S, S] {
	return creator(F.Identity[S], F.Second[S, S], "LensIdentity")
}

// LensId returns an identity [Lens] that focuses on the entire structure.
//
// The identity lens is useful as a starting point for lens composition or when you need
// a lens that doesn't actually focus on a subpart. Get returns the structure unchanged,
// and Set replaces the entire structure.
//
// Type Parameters:
//   - S: The structure type
//
// Returns:
//   - A Lens[S, S] where both source and focus are the same type
//
// Example:
//
//	type Person struct {
//	    Name string
//	    Age  int
//	}
//
//	idLens := lens.LensId[Person]()
//	person := Person{Name: "Alice", Age: 30}
//
//	same := idLens.Get(person)  // Returns person unchanged
//	replaced := idLens.Set(Person{Name: "Bob", Age: 25})(person)
//	// replaced is Person{Name: "Bob", Age: 25}
func LensId[S any]() Lens[S, S] {
	return lensId(MakeLensWithName[Endomorphism[S], func(S, S) S])
}

// LensIdRef returns an identity [Lens] for pointer-based structures.
//
// This is the pointer version of [LensId]. It focuses on the entire pointer structure,
// with automatic copying to ensure immutability.
//
// Type Parameters:
//   - S: The structure type (will be used as *S)
//
// Returns:
//   - A Lens[*S, *S] where both source and focus are pointers to the same type
//
// Example:
//
//	idLens := lens.LensIdRef[Person]()
//	person := &Person{Name: "Alice", Age: 30}
//
//	same := idLens.Get(person)  // Returns person pointer
//	replaced := idLens.Set(&Person{Name: "Bob", Age: 25})(person)
//	// person.Name is still "Alice", replaced is a new pointer
func LensIdRef[S any]() Lens[*S, *S] {
	return lensId(MakeLensRefWithName[Endomorphism[*S], func(*S, *S) *S])
}

// compose combines two lenses and allows to narrow down the focus to a sub-lens
func lensCompose[GET ~func(S) B, SET ~func(B) func(S) S, S, A, B any](
	creator func(get GET, set SET, name string) Lens[S, B],
	ab Lens[A, B],
) LensOperator[S, A, B] {
	abget := ab.Get
	abset := ab.Set
	return func(sa Lens[S, A]) Lens[S, B] {
		saget := sa.Get
		saset := sa.Set
		return creator(
			F.Flow2(saget, abget),
			func(b B) func(S) S {
				return endomorphism.Join(F.Flow3(
					saget,
					abset(b),
					saset,
				))
			},
			fmt.Sprintf("LensCompose[%s -> %s]", sa, ab),
		)
	}
}

// LensComposeLens combines two lenses to focus on a deeply nested field.
//
// Given a lens from S to A and a lens from A to B, LensComposeLens creates a lens from S to B.
// This allows you to navigate through nested structures in a composable way.
//
// The composition follows the mathematical property: (sa ∘ ab).Get = ab.Get ∘ sa.Get
//
// Type Parameters:
//   - S: Outer structure type
//   - A: Intermediate structure type
//   - B: Inner focus type
//
// Parameters:
//   - ab: Lens from A to B (inner lens)
//
// Returns:
//   - A function that takes a Lens[S, A] and returns a Lens[S, B]
//
// Example:
//
//	type Address struct {
//	    Street string
//	    City   string
//	}
//
//	type Person struct {
//	    Name    string
//	    Address Address
//	}
//
//	addressLens := lens.MakeLens(
//	    func(p Person) Address { return p.Address },
//	    func(p Person, a Address) Person { p.Address = a; return p },
//	)
//
//	streetLens := lens.MakeLens(
//	    func(a Address) string { return a.Street },
//	    func(a Address, s string) Address { a.Street = s; return a },
//	)
//
//	// LensComposeLens to access street directly from person
//	personStreetLens := F.Pipe1(addressLens, lens.LensComposeLens[Person](streetLens))
//
//	person := Person{Name: "Alice", Address: Address{Street: "Main St"}}
//	street := personStreetLens.Get(person)  // "Main St"
//	updated := personStreetLens.Set("Oak Ave")(person)
//
//go:inline
func LensComposeLens[S, A, B any](ab Lens[A, B]) LensOperator[S, A, B] {
	return func(sa Lens[S, A]) Lens[S, B] {
		return lensComposeLens(sa, ab)
	}
}

// lensComposeLens composes sa with ab. The composed setter calls the
// uncurried setters of both lenses directly when they are known; otherwise it
// is built from the curried setters exactly like the generic composition
// Join(Flow3(sa.Get, ab.Set(b), sa.Set)).
func lensComposeLens[S, A, B any](sa Lens[S, A], ab Lens[A, B]) Lens[S, B] {
	saset, ok1 := sa.set.(uncurriedSetter[S, A])
	abset, ok2 := ab.set.(uncurriedSetter[A, B])
	if !ok1 || !ok2 {
		return lensComposeCurried(sa, ab)
	}
	// fused: one record of the operands shared by method values, no
	// endomorphism per update and the name is assembled lazily
	c := &lensComposed[S, A, B]{saget: sa.Get, saset: saset, abget: ab.Get, abset: abset, tags: [2]lensTag{sa.lensTag, ab.lensTag}}
	return Lens[S, B]{
		lensTag: lensTag{n: "LensCompose", parts: &c.tags},
		// a closure instead of the method value c.get saves the method value wrapper frame per Get
		Get: func(s S) B { return c.abget(c.saget(s)) },
		Set: c.setCurried,
		set: c,
	}
}

// lensSetter is the uncurried setter of a lens. Both implementations are
// pointer shaped, so storing them in the interface does not allocate.
type lensSetter[S, A any] interface {
	set(s S, a A) S
}

// uncurriedSetter adapts an uncurried setter function to lensSetter.
type uncurriedSetter[S, A any] func(s S, a A) S

func (f uncurriedSetter[S, A]) set(s S, a A) S {
	return f(s, a)
}

// lensComposed holds the operands of a composition of two lenses with
// uncurried setters.
type lensComposed[S, A, B any] struct {
	saget func(S) A
	saset uncurriedSetter[S, A]
	abget func(A) B
	abset uncurriedSetter[A, B]
	tags  [2]lensTag
}

func (c *lensComposed[S, A, B]) set(s S, b B) S {
	return c.saset(s, c.abset(c.saget(s), b))
}

func (c *lensComposed[S, A, B]) setCurried(b B) Endomorphism[S] {
	return func(s S) S {
		return c.set(s, b)
	}
}

// lensComposeCurried composes two lenses of which at least one only has a
// curried setter.
func lensComposeCurried[S, A, B any](sa Lens[S, A], ab Lens[A, B]) Lens[S, B] {
	saget, saset := sa.Get, sa.Set
	abget, abset := ab.Get, ab.Set
	return Lens[S, B]{
		lensTag: lensTag{n: "LensCompose", parts: &[2]lensTag{sa.lensTag, ab.lensTag}},
		Get: func(s S) B {
			return abget(saget(s))
		},
		Set: func(b B) Endomorphism[S] {
			setb := abset(b)
			return func(s S) S {
				return saset(setb(saget(s)))(s)
			}
		},
	}
}

// LensComposeLensRef combines two lenses for pointer-based structures.
//
// Deprecated: LensComposeLensRef is not needed. When the outer lens is already a
// pointer lens (Lens[*S, A], created with MakeLensRef or MakeLensRefCurried),
// its Set implementation already copies *S before writing. The copy that
// LensComposeLensRef adds via MakeLensRefCurriedWithName is therefore redundant —
// the composed setter calls the outer lens's Set, which copies, so the
// original pointer is never mutated.
//
// Use [LensComposeLens][*S] instead:
//
//	// Before
//	personStreetLens := F.Pipe1(addressLens, lens.LensComposeLensRef[Person](streetLens))
//
//	// After — identical behaviour, no extra copy
//	personStreetLens := F.Pipe1(addressLens, lens.Compose[*Person](streetLens))
//
// Type Parameters:
//   - S: Outer structure type (will be used as *S)
//   - A: Intermediate structure type
//   - B: Inner focus type
//
// Parameters:
//   - ab: Lens from A to B (inner lens)
//
// Returns:
//   - A function that takes a Lens[*S, A] and returns a Lens[*S, B]
func LensComposeLensRef[S, A, B any](ab Lens[A, B]) LensOperator[*S, A, B] {
	return lensCompose(MakeLensRefCurriedWithName[S, B], ab)
}

// LensModify transforms a value through a lens using a transformation F.
//
// Instead of setting a specific value, LensModify applies a function to the current value.
// This is useful for updates like incrementing a counter, appending to a string, etc.
// If the transformation doesn't change the value, the original structure is returned.
//
// Type Parameters:
//   - S: Structure type
//   - FCT: Transformation function type (A → A)
//   - A: Focus type
//
// Parameters:
//   - f: Transformation function to apply to the focused value
//
// Returns:
//   - A function that takes a Lens[S, A] and returns an Endomorphism[S]
//
// Example:
//
//	type Counter struct {
//	    Value int
//	}
//
//	valueLens := lens.MakeLens(
//	    func(c Counter) int { return c.Value },
//	    func(c Counter, v int) Counter { c.Value = v; return c },
//	)
//
//	counter := Counter{Value: 5}
//
//	// Increment the counter
//	incremented := F.Pipe2(
//	    valueLens,
//	    lens.LensModify[Counter](func(v int) int { return v + 1 }),
//	    F.Ap(counter),
//	)
//	// incremented.Value == 6
//
//	// Double the counter
//	doubled := F.Pipe2(
//	    valueLens,
//	    lens.LensModify[Counter](N.Mul(2)),
//	    F.Ap(counter),
//	)
//	// doubled.Value == 10
func LensModify[S any, FCT ~func(A) A, A any](f FCT) func(Lens[S, A]) Endomorphism[S] {
	return func(la Lens[S, A]) Endomorphism[S] {
		return la.Modify(f)
	}
}

// LensSet returns a function that updates the focus of a lens to a constant value.
//
// This is a convenience helper for partially applying a value before supplying the lens,
// making it useful in composition pipelines with F.Pipe.
//
// Example:
//
//	type Counter struct {
//	    Value int
//	}
//
//	valueLens := lens.MakeLens(
//	    func(c Counter) int { return c.Value },
//	    func(c Counter, value int) Counter {
//	        c.Value = value
//	        return c
//	    },
//	)
//
//	counter := Counter{Value: 5}
//	updated := F.Pipe2(
//	    10,
//	    lens.LensSet[Counter](10),
//	    F.Ap(valueLens),
//	)
//	// updated.Value == 10
func LensSet[S any, A any](a A) func(Lens[S, A]) Endomorphism[S] {
	return func(l Lens[S, A]) Endomorphism[S] {
		return l.Set(a)
	}
}

// LensModifyF transforms a value through a lens using a function that returns a value in a functor context.
//
// This is the functorial version of Modify, allowing transformations that produce effects
// (like Option, Either, IO, etc.) while updating the focused value. The functor's map operation
// is used to apply the lens's setter to the transformed value, preserving the computational context.
//
// This function corresponds to modifyF from monocle-ts, enabling effectful updates through lenses.
//
// # Type Parameters
//
//   - S: Structure type
//   - A: Focus type (the value being transformed)
//   - HKTA: Higher-kinded type containing the transformed value (e.g., Option[A], Either[E, A])
//   - HKTS: Higher-kinded type containing the updated structure (e.g., Option[S], Either[E, S])
//
// # Parameters
//
//   - fmap: A functor map operation that transforms A to S within the functor context
//
// # Returns
//
//   - A curried function that takes:
//     1. A transformation function (A → HKTA)
//     2. A Lens[S, A]
//     3. A structure S
//     And returns the updated structure in the functor context (HKTS)
//
// # Example Usage
//
//	type Person struct {
//	    Name string
//	    Age  int
//	}
//
//	ageLens := lens.MakeLens(
//	    func(p Person) int { return p.Age },
//	    func(p Person, age int) Person { p.Age = age; return p },
//	)
//
//	// Validate age is positive, returning Option
//	validateAge := func(age int) option.Option[int] {
//	    if age > 0 {
//	        return option.Some(age)
//	    }
//	    return option.None[int]()
//	}
//
//	// Create a modifier that validates while updating
//	modifyAge := lens.LensModifyF[Person, int](option.Functor[int, Person]().Map)
//
//	person := Person{Name: "Alice", Age: 30}
//	result := modifyAge(validateAge)(ageLens)(person)
//	// result is Some(Person{Name: "Alice", Age: 30})
//
//	invalidResult := modifyAge(func(age int) option.Option[int] {
//	    return option.None[int]()
//	})(ageLens)(person)
//	// invalidResult is None[Person]()
//
// # See Also
//
//   - Modify: Non-functorial version for simple transformations
//   - functor.Functor: The functor interface used for mapping
func LensModifyF[S, A, HKTA, HKTS any](
	fmap functor.MapType[A, S, HKTA, HKTS],
) func(func(A) HKTA) func(Lens[S, A]) func(S) HKTS {
	return func(f func(A) HKTA) func(Lens[S, A]) func(S) HKTS {
		return func(sa Lens[S, A]) func(S) HKTS {
			return func(s S) HKTS {
				return fmap(func(a A) S {
					return sa.Set(a)(s)
				})(f(sa.Get(s)))
			}
		}
	}
}

// LensIMap transforms the focus type of a lens using an isomorphism.
//
// An isomorphism is a pair of functions (A → B, B → A) that are inverses of each other.
// LensIMap allows you to work with a lens in a different but equivalent type. This is useful
// for unit conversions, encoding/decoding, or any bidirectional transformation.
//
// Type Parameters:
//   - E: Structure type
//   - AB: Forward transformation function type (A → B)
//   - BA: Backward transformation function type (B → A)
//   - A: Original focus type
//   - B: Transformed focus type
//
// Parameters:
//   - ab: Forward transformation (A → B)
//   - ba: Backward transformation (B → A)
//
// Returns:
//   - A function that takes a Lens[E, A] and returns a Lens[E, B]
//
// Example:
//
//	type Celsius float64
//	type Fahrenheit float64
//
//	celsiusToFahrenheit := func(c Celsius) Fahrenheit {
//	    return Fahrenheit(c*9/5 + 32)
//	}
//
//	fahrenheitToCelsius := func(f Fahrenheit) Celsius {
//	    return Celsius((f - 32) * 5 / 9)
//	}
//
//	type Weather struct {
//	    Temperature Celsius
//	}
//
//	tempCelsiusLens := lens.MakeLens(
//	    func(w Weather) Celsius { return w.Temperature },
//	    func(w Weather, t Celsius) Weather { w.Temperature = t; return w },
//	)
//
//	// Create a lens that works with Fahrenheit
//	tempFahrenheitLens := F.Pipe1(
//	    tempCelsiusLens,
//	    lens.LensIMap[Weather](celsiusToFahrenheit, fahrenheitToCelsius),
//	)
//
//	weather := Weather{Temperature: 20} // 20°C
//	tempF := tempFahrenheitLens.Get(weather)  // 68°F
//	updated := tempFahrenheitLens.Set(86)(weather)  // Set to 86°F (30°C)
func LensIMap[S any, AB ~func(A) B, BA ~func(B) A, A, B any](ab AB, ba BA) LensOperator[S, A, B] {
	return func(ea Lens[S, A]) Lens[S, B] {
		return MakeLensCurriedWithName(F.Flow2(ea.Get, ab), F.Flow2(ba, ea.Set), fmt.Sprintf("IMap[%v]", ea))
	}
}

// Modify applies a transformation function to the value focused by the lens.
//
// This method transforms the focused value within a structure by applying an endomorphism
// (a function from A to A) and returns a new structure with the transformed value.
// The transformation is applied by first getting the current value, applying the function,
// and then setting the result back into the structure.
//
// Type Parameters:
//   - S: The structure type containing the focused value
//   - A: The type of the focused value
//
// Parameters:
//   - f: An endomorphism that transforms the focused value
//
// Returns:
//   - An endomorphism on S that applies the transformation
//
// Example:
//
//	type Person struct {
//	    Name string
//	    Age  int
//	}
//
//	ageLens := lens.MakeLens(
//	    func(p Person) int { return p.Age },
//	    func(p Person, age int) Person { p.Age = age; return p },
//	)
//
//	person := Person{Name: "Alice", Age: 30}
//	incrementAge := ageLens.Modify(func(age int) int { return age + 1 })
//	older := incrementAge(person)
//	// older.Age == 31, person.Age == 30 (original unchanged)
//
// See Also:
//   - Modify: Package-level function for use in pipelines
//   - Set: For setting a constant value instead of transforming
func (la Lens[S, A]) Modify(f Endomorphism[A]) Endomorphism[S] {
	get := la.Get
	if set := la.set; set != nil {
		// fused: uncurried setter, no endomorphism per update
		return func(s S) S {
			return set.set(s, f(get(s)))
		}
	}
	return lensModifyCurried(get, f, la.Set)
}

// lensModifyCurried is Join(Flow3(get, f, set)) for a curried setter.
func lensModifyCurried[S, A any](get func(S) A, f Endomorphism[A], set func(A) Endomorphism[S]) Endomorphism[S] {
	return func(s S) S {
		return set(f(get(s)))(s)
	}
}

// LensComposeIso transforms the focus of a Lens[S, A] using an Iso[A, B], producing a Lens[S, B].
//
// This allows you to reinterpret the focused value through a bidirectional isomorphism. The resulting
// lens gets by converting through the isomorphism's forward function, and sets by converting the
// new value backward through the isomorphism before delegating to the original lens.
//
// Type Parameters:
//   - S: The outer structure type
//   - A: The current focus type (input side of the isomorphism)
//   - B: The new focus type (output side of the isomorphism)
//
// Parameters:
//   - ab: Isomorphism from A to B
//
// Returns:
//   - A function that takes a Lens[S, A] and returns a Lens[S, B]
//
// See Also:
//   - LensIMap: Similar operation using a pair of plain functions instead of an Iso
//   - LensComposeLens: For composing two lenses directly
//
//go:inline
func LensComposeIso[S, A, B any](ab Iso[A, B]) LensOperator[S, A, B] {
	return F.Pipe2(
		ab,
		IsoAsLens[A, B],
		LensComposeLens[S, A, B],
	)
}

// LensComposeOptional composes a Lens[S, A] with an Optional[A, B] to produce an Optional[S, B].
//
// A lens always has a value to focus on, but an optional may not. When you compose a total lens
// with a partial optional, the result is partial: if the inner optional's GetOption returns None,
// then Get and Set on the composed optional behave as no-ops on the outer structure.
//
// The lens is first widened to an Optional[S, A] via LensAsOptional, then composed with ab using
// OptionalComposeOptional.
//
// Type Parameters:
//   - S: The outer structure type
//   - A: The intermediate type (focus of the lens, source of the optional)
//   - B: The inner focus type (focus of the optional)
//
// Parameters:
//   - ab: Optional from A to B
//
// Returns:
//   - A function that takes a Lens[S, A] and returns an Optional[S, B]
//
// See Also:
//   - LensAsOptional: Widens a Lens to an Optional
//   - OptionalComposeOptional: For composing two optionals directly
func LensComposeOptional[S, A, B any](ab Optional[A, B]) func(Lens[S, A]) Optional[S, B] {
	return F.Flow2(
		LensAsOptional,
		OptionalComposeOptional[S](ab),
	)
}
