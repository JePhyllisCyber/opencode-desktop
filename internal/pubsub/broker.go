package pubsub

import (
	"context"
	"log"
	"sync"
	"sync/atomic"
)

const bufferSize = 64

// dropWarnOnce ensures the slow-subscriber warning is emitted only once per
// process (drops can be frequent under streaming load; we don't want to spam).
var dropWarnOnce sync.Once

type Broker[T any] struct {
	subs      map[chan Event[T]]struct{}
	mu        sync.RWMutex
	done      chan struct{}
	subCount  int
	maxEvents int
	dropped   uint64 // atomic: events silently dropped because a subscriber's buffer was full
}

func NewBroker[T any]() *Broker[T] {
	return NewBrokerWithOptions[T](bufferSize, 1000)
}

func NewBrokerWithOptions[T any](channelBufferSize, maxEvents int) *Broker[T] {
	b := &Broker[T]{
		subs:      make(map[chan Event[T]]struct{}),
		done:      make(chan struct{}),
		subCount:  0,
		maxEvents: maxEvents,
	}
	return b
}

func (b *Broker[T]) Shutdown() {
	select {
	case <-b.done: // Already closed
		return
	default:
		close(b.done)
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	for ch := range b.subs {
		delete(b.subs, ch)
		close(ch)
	}

	b.subCount = 0
}

func (b *Broker[T]) Subscribe(ctx context.Context) <-chan Event[T] {
	b.mu.Lock()
	defer b.mu.Unlock()

	select {
	case <-b.done:
		ch := make(chan Event[T])
		close(ch)
		return ch
	default:
	}

	sub := make(chan Event[T], bufferSize)
	b.subs[sub] = struct{}{}
	b.subCount++

	go func() {
		<-ctx.Done()

		b.mu.Lock()
		defer b.mu.Unlock()

		select {
		case <-b.done:
			return
		default:
		}

		delete(b.subs, sub)
		close(sub)
		b.subCount--
	}()

	return sub
}

func (b *Broker[T]) GetSubscriberCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.subCount
}

func (b *Broker[T]) Publish(t EventType, payload T) {
	b.mu.RLock()
	select {
	case <-b.done:
		b.mu.RUnlock()
		return
	default:
	}

	subscribers := make([]chan Event[T], 0, len(b.subs))
	for sub := range b.subs {
		subscribers = append(subscribers, sub)
	}
	b.mu.RUnlock()

	event := Event[T]{Type: t, Payload: payload}

	for _, sub := range subscribers {
		select {
		case sub <- event:
		default:
			// Subscriber's buffer is full (slow consumer, e.g. a stalled
			// frontend). The event is dropped to keep the publisher
			// non-blocking. Count it and warn once so this silent failure
			// mode is at least observable.
			atomic.AddUint64(&b.dropped, 1)
			dropWarnOnce.Do(func() {
				log.Printf("pubsub: dropped an event for a slow subscriber (further drops counted silently; see Broker.DroppedEvents())")
			})
		}
	}
}

// DroppedEvents returns the number of events silently dropped because a
// subscriber's buffer was full. Useful for diagnostics: a rising counter
// indicates a consumer (e.g. the Wails event bridge) can't keep up.
func (b *Broker[T]) DroppedEvents() uint64 {
	return atomic.LoadUint64(&b.dropped)
}
