package promise

import (
	"fmt"
	"sync"
)

func All[T any](callbacks []PromiseCallback[T]) ([]CallbackResult[T], error) {
	var wg sync.WaitGroup
	results := make([]CallbackResult[T], len(callbacks))

	for idx, cb := range callbacks {
		wg.Add(1)
		go worker(idx, &wg, cb, results)
	}

	wg.Wait()

	for _, res := range results {
		if res.Err != nil {
			return nil, fmt.Errorf("error: %v", res.Err.Error())
		}
	}
	return results, nil
}

func worker[T any](
	index int,
	wg *sync.WaitGroup,
	cb PromiseCallback[T],
	results []CallbackResult[T],
) {
	defer wg.Done()
	res, err := cb()
	results[index] = CallbackResult[T]{Data: res, Err: err}
}
