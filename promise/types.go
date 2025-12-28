package promise

type PromiseCallback[T any] func() (T, error)

type CallbackResult[T any] struct {
	Data T
	Err  error
}
