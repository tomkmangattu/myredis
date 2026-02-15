package store

import (
	"sync"
	"time"
)

type DataType int

const (
	STRING DataType = iota
	LIST
	SET
	HASH
)

// returns redis type
func (d DataType) String() string {
	switch d {
	case STRING:
		return "string"
	case LIST:
		return "list"
	case SET:
		return "set"
	case HASH:
		return "hash"
	default:
		return "unknown"
	}
}

type Entry struct {
	Type     DataType
	Value    interface{}
	ExpireAt time.Time
}

func (e *Entry) HasExpiry() bool {
	return !e.ExpireAt.IsZero()
}

func (e *Entry) IsExpired() bool {
	if e.ExpireAt.IsZero() {
		return false
	}
	return time.Now().After(e.ExpireAt)
}

type Store struct {
	mu   sync.RWMutex
	data map[string]*Entry
}

func New() *Store {
	return &Store{
		data: make(map[string]*Entry),
	}
}

// stores a string value
func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = &Entry{
		Type:  STRING,
		Value: value,
	}
}

func (s *Store) SetWithExpiry(key, value string, expiry time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = &Entry{
		Type:     STRING,
		Value:    value,
		ExpireAt: time.Now().Add(expiry),
	}
}

func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, ok := s.data[key]
	if !ok {
		return "", false
	}

	if entry.IsExpired() {
		delete(s.data, key)
		return "", false
	}

	if entry.Type != STRING {
		return "", false
	}

	return entry.Value.(string), true
}

func (s *Store) GetEntry(key string) *Entry {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok {
		return nil
	}

	if entry.IsExpired() {
		delete(s.data, key)
		return nil
	}

	return entry
}

func (s *Store) Del(keys ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	count := 0
	for _, key := range keys {
		if _, ok := s.data[key]; ok {
			delete(s.data, key)
			count++
		}
	}
	return count
}

func (s *Store) Exists(keys ...string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	count := 0
	for _, key := range keys {
		entry, ok := s.data[key]
		if !ok {
			continue
		}
		if entry.IsExpired() {
			delete(s.data, key)
			continue
		}
		count++
	}
	return count
}

func (s *Store) Keys(pattern string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []string
	for key, entry := range s.data {
		if entry.IsExpired() {
			delete(s.data, key)
			continue
		}
		if matched, _ := matchGlob(pattern, key); matched {
			result = append(result, key)
		}
	}
	return result
}

func (s *Store) TypeOf(key string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok {
		return "none"
	}

	if entry.IsExpired() {
		delete(s.data, key)
		return "none"
	}

	return entry.Type.String()
}

func (s *Store) Rename(oldKey, newKey string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[oldKey]
	if !ok {
		return false
	}

	if entry.IsExpired() {
		delete(s.data, oldKey)
		return false
	}

	delete(s.data, oldKey)
	s.data[newKey] = entry
	return true
}

func (s *Store) DBSize() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	count := 0
	for _, entry := range s.data {
		if entry.IsExpired() {
			continue
		}
		count++
	}
	return count
}

func (s *Store) FlushDB() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = make(map[string]*Entry)
}

func (s *Store) SetEntry(key string, entry *Entry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = entry
}

func matchGlob(pattern, str string) (bool, error) {
	return false, nil //TODO
}
