package readerio

func Bracket[
	R, A, B, ANY any](

	acquire ReaderIO[R, A],
	use Kleisli[R, A, B],
	release func(A, B) ReaderIO[R, ANY],
) ReaderIO[R, B] {
	// fused: bracket.MonadBracket nests three MonadChain closures and a constant closure per run;
	// acquire is applied to the environment eagerly, use and release inside the IO
	return func(r R) IO[B] {
		acq := acquire(r)
		return func() B {
			a := acq()
			b := use(a)(r)()
			release(a, b)(r)()
			return b
		}
	}
}

func WithResource[R, A, B, ANY any](
	onCreate ReaderIO[R, A], onRelease Kleisli[R, A, ANY]) Kleisli[R, Kleisli[R, A, B], B] {
	// fused: Bind13of3(Bracket) with Ignore2of2 builds two closures and calls release through them
	return func(use Kleisli[R, A, B]) ReaderIO[R, B] {
		return func(r R) IO[B] {
			acq := onCreate(r)
			return func() B {
				a := acq()
				b := use(a)(r)()
				onRelease(a)(r)()
				return b
			}
		}
	}
}
