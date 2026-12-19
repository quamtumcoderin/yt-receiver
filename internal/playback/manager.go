package playback

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

const (
	defaultMaxQueue   = 100
	defaultMaxHistory = 50
)

type Status string

const (
	StatusQueued   Status = "queued"
	StatusOpened   Status = "opened"
	StatusAdvanced Status = "advanced"
	StatusFailed   Status = "failed"
)

var (
	ErrQueueFull  = errors.New("playback queue is full")
	ErrQueueEmpty = errors.New("playback queue is empty")
)

type Opener interface {
	Open(target string) error
}

type Options struct {
	MaxQueue   int
	MaxHistory int
}

type Item struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Status    Status    `json:"status"`
	Error     string    `json:"error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Snapshot struct {
	Current *Item  `json:"current"`
	Queue   []Item `json:"queue"`
	History []Item `json:"history"`
}

type Manager struct {
	mu sync.Mutex

	opener Opener

	current *Item
	queue   []Item
	history []Item

	maxQueue   int
	maxHistory int
}

func NewManager(
	opener Opener,
	options Options,
) (*Manager, error) {
	if opener == nil {
		return nil, errors.New("browser opener cannot be nil")
	}

	if options.MaxQueue <= 0 {
		options.MaxQueue = defaultMaxQueue
	}

	if options.MaxHistory <= 0 {
		options.MaxHistory = defaultMaxHistory
	}

	return &Manager{
		opener:     opener,
		queue:      make([]Item, 0),
		history:    make([]Item, 0),
		maxQueue:   options.MaxQueue,
		maxHistory: options.MaxHistory,
	}, nil
}

func (m *Manager) Enqueue(target string) (Item, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.queue) >= m.maxQueue {
		return Item{}, ErrQueueFull
	}

	id, err := generateID()
	if err != nil {
		return Item{}, err
	}

	now := time.Now().UTC()

	item := Item{
		ID:        id,
		URL:       target,
		Status:    StatusQueued,
		CreatedAt: now,
		UpdatedAt: now,
	}

	wasIdle := m.current == nil && len(m.queue) == 0

	m.queue = append(m.queue, item)

	if wasIdle {
		opened, err := m.startNextLocked()

		if err != nil {
			if opened != nil {
				return *opened, err
			}

			return Item{}, err
		}

		if opened != nil {
			return *opened, nil
		}
	}

	return item, nil
}

func (m *Manager) Next() (*Item, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	hadCurrent := m.current != nil

	if hadCurrent {
		previous := *m.current

		previous.Status = StatusAdvanced
		previous.UpdatedAt = time.Now().UTC()

		m.addHistoryLocked(previous)
		m.current = nil
	}

	if len(m.queue) == 0 {
		if !hadCurrent {
			return nil, ErrQueueEmpty
		}

		return nil, nil
	}

	return m.startNextLocked()
}

func (m *Manager) Snapshot() Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()

	snapshot := Snapshot{
		Queue:   append([]Item{}, m.queue...),
		History: append([]Item{}, m.history...),
	}

	if m.current != nil {
		current := *m.current
		snapshot.Current = &current
	}

	return snapshot
}

func (m *Manager) ClearQueue() int {
	m.mu.Lock()
	defer m.mu.Unlock()

	removed := len(m.queue)

	clear(m.queue)
	m.queue = m.queue[:0]

	return removed
}

func (m *Manager) startNextLocked() (*Item, error) {
	if m.current != nil || len(m.queue) == 0 {
		return nil, nil
	}

	item := m.queue[0]

	copy(m.queue, m.queue[1:])

	m.queue[len(m.queue)-1] = Item{}
	m.queue = m.queue[:len(m.queue)-1]

	err := m.opener.Open(item.URL)

	item.UpdatedAt = time.Now().UTC()

	if err != nil {
		item.Status = StatusFailed
		item.Error = "browser_open_failed"

		m.addHistoryLocked(item)

		return &item, err
	}

	item.Status = StatusOpened

	m.current = &item

	current := item

	return &current, nil
}

func (m *Manager) addHistoryLocked(item Item) {
	if len(m.history) >= m.maxHistory {
		copy(m.history, m.history[1:])
		m.history = m.history[:len(m.history)-1]
	}

	m.history = append(m.history, item)
}

func generateID() (string, error) {
	var data [16]byte

	if _, err := rand.Read(data[:]); err != nil {
		return "", err
	}

	return hex.EncodeToString(data[:]), nil
}
