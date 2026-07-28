package main

import (
	"fmt"
	"sync"
)

type WaitGroup struct {
	sync.Mutex
	counter int
	gate    chan struct{}
}

func NewWaitGroup() *WaitGroup {
	return &WaitGroup{Mutex: sync.Mutex{}, gate: make(chan struct{})}
}

func (wg *WaitGroup) Add(delta int) {
	wg.Mutex.Lock()
	defer wg.Mutex.Unlock()

	if wg.gate == nil {
		wg.gate = make(chan struct{})
	}
	if wg.counter == 0 && delta > 0 {
		select {
		case <-wg.gate:
			wg.gate = make(chan struct{})
		default:
		}
	}
	wg.counter += delta
	if wg.counter < 0 {
		panic("wg.Wait: negative WaitGroup counter")
	}
	if wg.counter == 0 {
		close(wg.gate)
	}

}

func (wg *WaitGroup) Done() {
	wg.Add(-1)
}

func (wg *WaitGroup) Wait() {
	wg.Mutex.Lock()
	counter := wg.counter
	gate := wg.gate
	wg.Mutex.Unlock()

	if counter == 0 {
		return
	}
	<-gate
}

func main() {
	wg := NewWaitGroup()

	n := 10
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fmt.Println(i)
		}()
	}

	wg.Wait()
}
