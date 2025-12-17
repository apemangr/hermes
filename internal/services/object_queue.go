package services

import (
	"context"
	"errors"
	"sync"
)

type subscriber[T any] struct {
	ch      chan T
	enabled bool
}

type ObjectMessageQueue[T any] struct {
	mu    sync.RWMutex
	subs  map[string]*subscriber[T]
	bufSz int
}

func NewObjectMessageQueue[T any](buf int) *ObjectMessageQueue[T] {
	if buf <= 0 {
		buf = 4096
	}
	return &ObjectMessageQueue[T]{subs: make(map[string]*subscriber[T]), bufSz: buf}
}

func (q *ObjectMessageQueue[T]) Subscribe(key string) <-chan T {
	q.mu.Lock()
	defer q.mu.Unlock()
	if sub, ok := q.subs[key]; ok {
		sub.enabled = true
		return sub.ch
	}

	ch := make(chan T, q.bufSz)
	q.subs[key] = &subscriber[T]{ch: ch, enabled: true}
	return ch
}

func (q *ObjectMessageQueue[T]) Desubscribe(key string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if sub, ok := q.subs[key]; ok {
		sub.enabled = false
		close(sub.ch)
		delete(q.subs, key)
		return true
	}
	return false
}

func (q *ObjectMessageQueue[T]) Enqueue(message T) {
	q.mu.RLock()
	defer q.mu.RUnlock()
	for _, sub := range q.subs {
		if sub.enabled {
			select {
			case sub.ch <- message:
			default:
			}
		}
	}
}

func (q *ObjectMessageQueue[T]) Dequeue(ctx context.Context, key string) (T, error) {
	var zero T
	q.mu.RLock()
	sub, ok := q.subs[key]
	q.mu.RUnlock()
	if !ok || !sub.enabled {
		return zero, errors.New("queue disabled or missing")
	}

	select {
	case msg, ok := <-sub.ch:
		if !ok {
			return zero, errors.New("queue closed")
		}
		return msg, nil
	case <-ctx.Done():
		return zero, ctx.Err()
	}
}

func (q *ObjectMessageQueue[T]) Count(key string) int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	if sub, ok := q.subs[key]; ok && sub.enabled {
		return len(sub.ch)
	}
	return 0
}
