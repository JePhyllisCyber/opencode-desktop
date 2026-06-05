package pubsub

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBroker(t *testing.T) {
	b := NewBroker[string]()
	require.NotNil(t, b)
	assert.Equal(t, 0, b.GetSubscriberCount())
}

func TestBroker_PublishSubscribe(t *testing.T) {
	b := NewBroker[int]()
	ctx := context.Background()

	sub := b.Subscribe(ctx)
	require.NotNil(t, sub)
	assert.Equal(t, 1, b.GetSubscriberCount())

	b.Publish(CreatedEvent, 42)

	select {
	case event := <-sub:
		assert.Equal(t, CreatedEvent, event.Type)
		assert.Equal(t, 42, event.Payload)
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for event")
	}
}

func TestBroker_MultipleSubscribers(t *testing.T) {
	b := NewBroker[string]()
	ctx := context.Background()

	sub1 := b.Subscribe(ctx)
	sub2 := b.Subscribe(ctx)
	assert.Equal(t, 2, b.GetSubscriberCount())

	b.Publish(UpdatedEvent, "hello")

	for i, sub := range []<-chan Event[string]{sub1, sub2} {
		select {
		case event := <-sub:
			assert.Equal(t, UpdatedEvent, event.Type)
			assert.Equal(t, "hello", event.Payload, "subscriber %d", i)
		case <-time.After(time.Second):
			t.Fatalf("subscriber %d timed out", i)
		}
	}
}

func TestBroker_ContextCancellation(t *testing.T) {
	b := NewBroker[int]()
	ctx, cancel := context.WithCancel(context.Background())

	sub := b.Subscribe(ctx)
	assert.Equal(t, 1, b.GetSubscriberCount())

	cancel()

	// Give goroutine time to clean up
	assert.Eventually(t, func() bool {
		return b.GetSubscriberCount() == 0
	}, time.Second, 10*time.Millisecond)

	// Channel should be closed
	_, ok := <-sub
	assert.False(t, ok)
}

func TestBroker_Shutdown(t *testing.T) {
	b := NewBroker[int]()
	ctx := context.Background()

	sub := b.Subscribe(ctx)
	assert.Equal(t, 1, b.GetSubscriberCount())

	b.Shutdown()
	assert.Equal(t, 0, b.GetSubscriberCount())

	// Channel should be closed
	_, ok := <-sub
	assert.False(t, ok)
}

func TestBroker_ShutdownIdempotent(t *testing.T) {
	b := NewBroker[int]()

	b.Shutdown()
	b.Shutdown() // should not panic
}

func TestBroker_SubscribeAfterShutdown(t *testing.T) {
	b := NewBroker[int]()
	b.Shutdown()

	sub := b.Subscribe(context.Background())

	// Should return a closed channel
	_, ok := <-sub
	assert.False(t, ok)
}

func TestBroker_PublishAfterShutdown(t *testing.T) {
	b := NewBroker[int]()
	b.Shutdown()

	// Should not panic and should not block
	b.Publish(CreatedEvent, 1)
}

func TestBroker_NonBlockingPublish(t *testing.T) {
	// Create a broker with a tiny buffer so the subscriber fills up quickly
	b := NewBrokerWithOptions[int](1, 100)
	ctx := context.Background()

	sub := b.Subscribe(ctx)

	// Fill the buffer
	b.Publish(CreatedEvent, 1)
	b.Publish(CreatedEvent, 2)

	// This should not block even though the buffer is full
	done := make(chan struct{})
	go func() {
		b.Publish(CreatedEvent, 3) // dropped
		close(done)
	}()

	select {
	case <-done:
		// Good — non-blocking
	case <-time.After(time.Second):
		t.Fatal("Publish blocked on full subscriber buffer")
	}

	// Read the events we can
	<-sub
	<-sub
}

func TestBroker_ConcurrentPublishSubscribe(t *testing.T) {
	b := NewBroker[int]()
	ctx := context.Background()

	var wg sync.WaitGroup

	// Start multiple subscribers
	subs := make([]<-chan Event[int], 5)
	for i := range subs {
		subs[i] = b.Subscribe(ctx)
	}

	// Publish from multiple goroutines
	const numPublishes = 100
	wg.Add(numPublishes)
	for i := 0; i < numPublishes; i++ {
		go func(val int) {
			defer wg.Done()
			b.Publish(CreatedEvent, val)
		}(i)
	}
	wg.Wait()

	// Each subscriber should receive some events (may lose some due to buffer)
	for i, sub := range subs {
		received := 0
		timeout := time.After(2 * time.Second)
		for {
			select {
			case <-sub:
				received++
				if received >= numPublishes {
					goto nextSub
				}
			case <-timeout:
				// Due to non-blocking publish, some events may be dropped
				assert.Greater(t, received, 0, "subscriber %d should have received at least some events", i)
				goto nextSub
			}
		}
	nextSub:
	}
}

func TestBroker_EventTypes(t *testing.T) {
	b := NewBroker[string]()
	ctx := context.Background()
	sub := b.Subscribe(ctx)

	b.Publish(CreatedEvent, "created")
	b.Publish(UpdatedEvent, "updated")
	b.Publish(DeletedEvent, "deleted")

	expected := []struct {
	 eventType EventType
	 payload  string
	}{
		{CreatedEvent, "created"},
		{UpdatedEvent, "updated"},
		{DeletedEvent, "deleted"},
	}

	for _, exp := range expected {
		select {
		case event := <-sub:
			assert.Equal(t, exp.eventType, event.Type)
			assert.Equal(t, exp.payload, event.Payload)
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for %s event", exp.eventType)
		}
	}
}
