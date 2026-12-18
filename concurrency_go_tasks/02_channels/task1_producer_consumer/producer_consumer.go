package producerconsumer

import (
	"fmt"
	"io"
	"sync"
)

func Run(w io.Writer) {
	// 1. Создаем небуферизованный канал
	ch := make(chan int)
	var wg sync.WaitGroup

	// 2. Продюсер (отправляет числа от 1 до 10)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i++ {
			ch <- i
		}
		// ОБЯЗАТЕЛЬНО закрываем канал, чтобы консьюмер понял, что данных больше не будет
		close(ch)
	}()

	// 3. Консьюмер (читает из канала и пишет в w)
	wg.Add(1)
	go func() {
		defer wg.Done()
		// Читаем, пока канал не закроется
		for val := range ch {
			// ВАЖНО: Пишем каждое число с новой строки (тест ожидает именно такой формат)
			fmt.Fprintf(w, "%d\n", val)
		}
	}()

	// 4. Ждем, пока обе горутины полностью не завершат работу
	wg.Wait()
}
