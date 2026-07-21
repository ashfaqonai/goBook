package queue

import (
	"errors"
	"sync"
)

// Connection is a lightweight stand-in for *amqp.Connection from the chapter
// so the example is runnable without RabbitMQ. Swap Dial for amqp.Dial when
// integrating a real broker.
type Connection struct {
	URL    string
	closed bool
	mu     sync.Mutex
}

func Dial(url string) (*Connection, error) {
	if url == "" {
		return nil, errors.New("queue url is required")
	}
	return &Connection{URL: url}, nil
}

func (c *Connection) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	return nil
}

// ConnectQueue matches the chapter's queue integration example.
func ConnectQueue(url string) (*Connection, error) {
	conn, err := Dial(url)
	if err != nil {
		return nil, err
	}
	return conn, nil
}
