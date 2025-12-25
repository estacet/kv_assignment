package kv

import "time"

// Store is an in-memory key-value store with optional TTL support.
// All methods must be safe for concurrent use.
type Store interface {
	// Set stores a key-value pair with an optional TTL.
	// If ttl <= 0, the key never expires.
	Set(key, value string, ttl time.Duration)

	// Get retrieves a value by key.
	// Returns ("", false) if the key doesn't exist or has expired.
	Get(key string) (string, bool)

	// Delete removes a key from the store.
	Delete(key string)

	// Exists checks if a key exists and is not expired.
	Exists(key string) bool

	// SetNX sets a key only if it does Not eXist.
	// Returns true if the key was set, false if it already existed.
	SetNX(key, value string, ttl time.Duration) bool

	// TTL returns the remaining time-to-live for a key.
	// Returns (0, false) if key doesn't exist or has no expiration.
	// Returns (duration, true) if key exists and has TTL set.
	TTL(key string) (time.Duration, bool)

	// Expire sets or updates the TTL on an existing key.
	// Returns true if the key exists and TTL was set, false otherwise.
	// If ttl <= 0, the expiration is removed (key becomes permanent).
	Expire(key string, ttl time.Duration) bool

	// Incr increments the integer value of a key by 1.
	Incr(key string) (int64, error)

	// Decr decrements the integer value of a key by 1.
	Decr(key string) (int64, error)

	// Keys returns all keys matching the given pattern.
	// Supports '*' as wildcard (e.g., "user:*" matches "user:1", "user:abc").
	// Use "*" to get all keys.
	// Only returns non-expired keys.
	Keys(pattern string) []string
}

func NewStore() Store {
	// Create and return your Store instance here

	return nil
}

type Entry struct {
	value          string
	expirationTime time.Time
}
type MyStore struct {
	myCache map[string]Entry
}

func (s MyStore) Set(key, value string, ttl time.Duration) {
	var expirationTime time.Time
	if ttl > 0 {
		expirationTime = time.Now().Add(ttl)
	}

	s.myCache = map[string]Entry{
		key: {value, expirationTime},
	}
}
func (s MyStore) Get(key string) (string, bool) {
	value, exists := s.myCache[key]

	if !exists {
		return "", false
	}

	if value.expirationTime.Before(time.Now()) {
		return value.value, false
	}

	return value.value, true
}

func (s MyStore) Delete(key string) {
	delete(s.myCache, key)
}

func (s MyStore) Exists(key string) bool {
	value, exists := s.myCache[key]

	if !exists {
		return false
	}

	if value.expirationTime.Before(time.Now()) {
		return false
	}

	return true
}

// SetNX sets a key only if it does Not eXist.
// Returns true if the key was set, false if it already existed.
func (s MyStore) SetNX(key, value string, ttl time.Duration) bool {
	_, exists := s.myCache[key]

	if exists {
		return false
	}

	expirationTime := time.Now().Add(ttl)
	s.myCache = map[string]Entry{
		key: {value, expirationTime},
	}

	return true
}

// TTL returns the remaining time-to-live for a key.
// Returns (0, false) if key doesn't exist or has no expiration.
// Returns (duration, true) if key exists and has TTL set.
func (s MyStore) TTL(key string) (time.Duration, bool) {
	value, exists := s.myCache[key]

	if !exists {
		return 0, false
	}

	if value.expirationTime.IsZero() {
		return 0, false
	}

	return value.expirationTime.Sub(time.Now()), true
}

// Expire sets or updates the TTL on an existing key.
// Returns true if the key exists and TTL was set, false otherwise.
// If ttl <= 0, the expiration is removed (key becomes permanent).
func (s MyStore) Expire(key string, ttl time.Duration) bool {
	value, exists := s.myCache[key]

	if !exists {
		return false
	}

	if !value.expirationTime.IsZero() {
		value.expirationTime = time.Now().Add(ttl)
	} else {
		value.expirationTime = time.Time{}
	}

	s.myCache[key] = value

	return true
}
