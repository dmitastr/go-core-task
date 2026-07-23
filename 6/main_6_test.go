package main

import (
	"testing"
	"time"
)

func TestRandomGenerator_ProducesCorrectCount(t *testing.T) {
	ch := make(chan int)
	go randomGenerator(10, 10, ch)

	count := 0
	for range ch {
		count++
	}

	if count != 10 {
		t.Errorf("ожидалось 10 чисел, получено %d", count)
	}
}

func TestRandomGenerator_ClosesChannel(t *testing.T) {
	ch := make(chan int)
	go randomGenerator(10, 10, ch)

	for range ch {
		// вычитываем всё
	}

	// после того как range завершился, канал должен быть закрыт
	select {
	case _, ok := <-ch:
		if ok {
			t.Error("канал должен быть закрыт, но получено значение")
		}
	default:
		t.Error("чтение из закрытого канала не должно блокироваться")
	}
}

func TestRandomGenerator_ZeroInput(t *testing.T) {
	ch := make(chan int)
	go randomGenerator(10, 0, ch)

	select {
	case _, ok := <-ch:
		if ok {
			t.Error("канал должен быть закрыт, но получено значение")
		}
	case <-time.After(time.Second):
		t.Error("чтение из закрытого канала не должно блокироваться")
	}
}
