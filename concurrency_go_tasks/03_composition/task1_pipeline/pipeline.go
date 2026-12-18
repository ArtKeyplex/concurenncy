package pipeline

// Run строит конвейер из трёх стадий: квадрат, умножение на 2 и суммирование.
func Run(nums []int) int {
	ch1 := make(chan int)
	ch2 := make(chan int)

	// Стадия 1: квадрат
	go func() {
		defer close(ch1)
		for _, n := range nums {
			ch1 <- n * n
		}
	}()

	// Стадия 2: умножение на 2
	go func() {
		defer close(ch2)
		for v := range ch1 {
			ch2 <- v * 2
		}
	}()

	// Стадия 3: суммирование
	sum := 0
	for v := range ch2 {
		sum += v
	}

	return sum
}
