package option

import (
	"github.com/IBM/fp-go/v2/endomorphism"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/common"
	"github.com/IBM/fp-go/v2/lazy"

	O "github.com/IBM/fp-go/v2/option"
)

// Compose composes two lenses that both return optional values.
//
// This handles the case where both the intermediate structure A and the inner focus B are optional.
// The getter returns None[B] if either A or B is None. The setter behavior is:
//   - Set(Some[B]) when A exists: Updates B in A
//   - Set(Some[B]) when A doesn't exist: Creates A with defaultA and sets B
//   - Set(None[B]) when A doesn't exist: Identity operation (no change)
//   - Set(None[B]) when A exists: Removes B from A (sets it to None)
//
// Lens laws: GetSet and SetGet hold (given lawful input lenses), SetSet does not hold in
// general. If A is absent, Set(Some(b)) creates A from defaultA, while Set(None[B]) leaves
// the source unchanged. So Set(None)(Set(Some(b))(s)) yields an A built from defaultA,
// whereas Set(None)(s) leaves A absent.
//
// Type Parameters:
//   - S: Outer structure type
//   - B: Inner focus type (optional)
//   - A: Intermediate structure type (optional)
//
// Parameters:
//   - defaultA: Default value for A when it doesn't exist but B needs to be set
//
// Returns:
//   - A function that takes a LensO[A, B] and returns a function that takes a
//     LensO[S, A] and returns a LensO[S, B]
//
// Example:
//
//	type Settings struct {
//	    MaxRetries *int
//	}
//
//	type Config struct {
//	    Settings *Settings
//	}
//
//	settingsLens := lens.FromNillable(common.MakeLens(
//	    func(c Config) *Settings { return c.Settings },
//	    func(c Config, s *Settings) Config { c.Settings = s; return c },
//	))
//
//	retriesLens := lens.FromNillable(common.MakeLensRef(
//	    func(s *Settings) *int { return s.MaxRetries },
//	    func(s *Settings, r *int) *Settings { s.MaxRetries = r; return s },
//	))
//
//	defaultSettings := &Settings{}
//	configRetriesLens := F.Pipe1(settingsLens,
//	    common.LensComposeLens[Config, *int](defaultSettings)(retriesLens))
func Compose[S, B, A any](defaultA A) func(LensO[A, B]) Operator[S, A, B] {
	noneb := O.None[B]()
	return func(ab LensO[A, B]) Operator[S, A, B] {
		abGet := ab.Get
		abSetNone := ab.Set(noneb)
		return func(sa LensO[S, A]) LensO[S, B] {
			saGet := sa.Get
			// Pre-compute setter for Some[A]
			setSomeA := F.Flow2(O.Some[A], sa.Set)
			return common.MakeLensCurried(
				F.Flow2(saGet, O.Chain(abGet)),
				F.Flow2(
					O.Fold(
						// optB is None
						lazy.Of(F.Flow2(
							saGet,
							O.Fold(endomorphism.Identity[S], F.Flow2(abSetNone, setSomeA)),
						)),
						// optB is Some
						func(b B) func(S) Endomorphism[S] {
							setB := ab.Set(O.Some(b))
							return F.Flow2(
								saGet,
								O.Fold(lazy.Of(setSomeA(setB(defaultA))), F.Flow2(setB, setSomeA)),
							)
						},
					),
					endomorphism.Join[S],
				),
			)
		}
	}
}

// ComposeOption composes a lens returning an optional value with a lens returning a definite value.
//
// This is useful when you have an optional intermediate structure and want to focus on a field
// within it. The getter returns Option[B] because the container A might not exist. The setter
// behavior depends on the input:
//   - Set(Some[B]): Updates B in A, creating A with defaultA if it doesn't exist
//   - Set(None[B]): Removes A entirely (sets it to None[A])
//
// Lens laws: GetSet and SetGet hold (given lawful input lenses), SetSet does not hold in
// general. Set(None[B]) removes A, so a following Set(Some(b)) builds A from defaultA and
// loses the other fields of the original A, whereas Set(Some(b)) applied directly keeps them.
//
// Type Parameters:
//   - S: Outer structure type
//   - B: Inner focus type (definite value)
//   - A: Intermediate structure type (optional)
//
// Parameters:
//   - defaultA: Default value for A when it doesn't exist but B needs to be set
//
// Returns:
//   - A function that takes a Lens[A, B] and returns a function that takes a
//     LensO[S, A] and returns a LensO[S, B]
//
// Example:
//
//	type Database struct {
//	    Host string
//	    Port int
//	}
//
//	type Config struct {
//	    Database *Database
//	}
//
//	dbLens := lens.FromNillable(common.MakeLens(
//	    func(c Config) *Database { return c.Database },
//	    func(c Config, db *Database) Config { c.Database = db; return c },
//	))
//
//	portLens := common.MakeLensRef(
//	    func(db *Database) int { return db.Port },
//	    func(db *Database, port int) *Database { db.Port = port; return db },
//	)
//
//	defaultDB := &Database{Host: "localhost", Port: 5432}
//	configPortLens := F.Pipe1(dbLens, lens.ComposeOption[Config, int](defaultDB)(portLens))
//
//	config := Config{Database: nil}
//	port := configPortLens.Get(config)  // None[int]
//	updated := configPortLens.Set(O.Some(3306))(config)
//	// updated.Database.Port == 3306, Host == "localhost" (from default)
func ComposeOption[S, B, A any](defaultA A) func(Lens[A, B]) Operator[S, A, B] {
	return func(ab Lens[A, B]) Operator[S, A, B] {
		abGet := ab.Get
		abSet := ab.Set
		return func(sa LensO[S, A]) LensO[S, B] {
			saGet := sa.Get
			saSet := sa.Set
			// Pre-compute setters
			setNoneA := saSet(O.None[A]())
			setSomeA := F.Flow2(O.Some[A], saSet)
			return common.MakeLensCurried(
				F.Flow2(saGet, O.Map(abGet)),
				O.Fold(
					// optB is None - remove A entirely
					lazy.Of(setNoneA),
					// optB is Some - set B
					func(b B) Endomorphism[S] {
						absetB := abSet(b)
						abSetA := absetB(defaultA)
						return endomorphism.Join(F.Flow3(
							saGet,
							O.Fold(lazy.Of(abSetA), absetB),
							setSomeA,
						))
					},
				),
			)
		}
	}
}
