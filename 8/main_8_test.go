package main

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestBasic(t *testing.T) {
	wg := NewWaitGroup()
	var counter int64
	const n = 100

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1)
		}()
	}
	wg.Wait()

	got := atomic.LoadInt64(&counter)
	assert.Equal(t, n, got)
}

// TestAddWithBatchDelta проверяет Add(n) с положительным дельта больше 1
// за один вызов, а не только Add(1) в цикле.
func TestAddWithBatchDelta(t *testing.T) {
	wg := NewWaitGroup()
	var counter int64
	const n = 50

	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1)
		}()
	}
	wg.Wait()

	got := atomic.LoadInt64(&counter)
	assert.Equal(t, n, got)
}

func TestReuse(t *testing.T) {
	wg := NewWaitGroup()
	for round := 0; round < 5; round++ {
		var counter int64
		const n = 30

		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				atomic.AddInt64(&counter, 1)
			}()
		}
		wg.Wait()

		got := atomic.LoadInt64(&counter)
		assert.Equal(t, n, got)
	}
}

func TestWaitReturnsImmediatelyWhenZero(t *testing.T) {
	wg := NewWaitGroup()
	done := make(chan struct{})

	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Wait() заблокировался при нулевом счётчике")
	}
}

func TestMultipleWaiters(t *testing.T) {
	wg := NewWaitGroup()
	wg.Add(1)

	const waiters = 20
	released := make(chan struct{}, waiters)

	for i := 0; i < waiters; i++ {
		go func() {
			wg.Wait()
			released <- struct{}{}
		}()
	}

	time.Sleep(50 * time.Millisecond)
	wg.Done()

	for i := 0; i < waiters; i++ {
		select {
		case <-released:
		case <-time.After(time.Second):
			t.Fatal("не все ожидающие были освобождены после Done()")
		}
	}
}

func TestDoneIsAddMinusOne(t *testing.T) {
	wg := NewWaitGroup()
	wg.Add(2)
	wg.Done()

	select {
	case <-wg.gate:
		t.Fatal("gate закрылся раньше времени: счётчик ещё не равен 0")
	default:
	}

	wg.Done()

	select {
	case <-wg.gate:
	case <-time.After(time.Second):
		t.Fatal("gate не закрылся после того, как счётчик достиг 0")
	}
}

func TestNegativeCounterPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("ожидалась паника при отрицательном счётчике, но её не было")
		}
	}()

	wg := NewWaitGroup()
	wg.Done() // счётчик 0 -> -1, должна быть паника
}

func TestConcurrentAddDone(t *testing.T) {
	wg := NewWaitGroup()
	const n = 200
	var started int64

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			atomic.AddInt64(&started, 1)
			defer wg.Done()
			time.Sleep(time.Millisecond)
		}()
	}
	wg.Wait()

	if got := atomic.LoadInt64(&started); got != n {
		t.Fatalf("expected %d goroutines started, got %d", n, got)
	}
}
