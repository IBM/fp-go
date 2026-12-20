package generic

import (
	F "github.com/IBM/fp-go/v2/function"
	C "github.com/IBM/fp-go/v2/internal/common"
	"github.com/IBM/fp-go/v2/internal/functor"
)

// AsTraversal converts a iso to a traversal
func AsTraversal[R ~func(func(A) HKTA) func(S) HKTS, S, A, HKTS, HKTA any](
	fmap functor.MapType[A, S, HKTA, HKTS],
) func(C.Iso[S, A]) R {
	return func(sa C.Iso[S, A]) R {
		saSet := fmap(sa.ReverseGet)
		return func(f func(A) HKTA) func(S) HKTS {
			return F.Flow3(
				sa.Get,
				f,
				saSet,
			)
		}
	}
}
