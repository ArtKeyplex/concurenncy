package generator

import "context"

func Generate(ctx context.Context) <-chan int {
	ch := make(chan int)

	go func() {
		defer close(ch)
		num := 0
		for {
			select {
			case <-ctx.Done():
				return
			case ch <- num:
				num++
			}
		}
	}()

	return ch
}
