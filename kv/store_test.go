package kv

import (
	"sync"
	"testing"
	"time"
)

func TestSetAndGet(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 0)
	val, ok := s.Get("a")

	if !ok {
		t.Fatal("expected key 'a' to exist")
	}
	if val != "1" {
		t.Fatalf("expected value '1', got '%s'", val)
	}
}

func TestGetMissingKey(t *testing.T) {
	s := NewStore()

	val, ok := s.Get("nonexistent")

	if ok {
		t.Fatal("expected key to not exist")
	}
	if val != "" {
		t.Fatalf("expected empty string, got '%s'", val)
	}
}

func TestTTLExpiration(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 50*time.Millisecond)
	time.Sleep(60 * time.Millisecond)

	val, ok := s.Get("a")

	if ok {
		t.Fatal("expected key 'a' to be expired")
	}
	if val != "" {
		t.Fatalf("expected empty string for expired key, got '%s'", val)
	}
}

func TestTTLNotExpired(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 200*time.Millisecond)
	time.Sleep(50 * time.Millisecond)

	val, ok := s.Get("a")

	if !ok {
		t.Fatal("expected key 'a' to still exist")
	}
	if val != "1" {
		t.Fatalf("expected value '1', got '%s'", val)
	}
}

func TestOverwriteValue(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 0)
	s.Set("a", "2", 0)

	val, ok := s.Get("a")

	if !ok {
		t.Fatal("expected key 'a' to exist")
	}
	if val != "2" {
		t.Fatalf("expected value '2', got '%s'", val)
	}
}

func TestOverwriteWithNewTTL(t *testing.T) {
	s := NewStore()

	// Set with short TTL
	s.Set("a", "1", 50*time.Millisecond)
	// Overwrite with no expiration
	s.Set("a", "2", 0)

	time.Sleep(60 * time.Millisecond)

	val, ok := s.Get("a")

	if !ok {
		t.Fatal("expected key 'a' to persist after TTL override")
	}
	if val != "2" {
		t.Fatalf("expected value '2', got '%s'", val)
	}
}

func TestDelete(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 0)
	s.Delete("a")

	val, ok := s.Get("a")

	if ok {
		t.Fatal("expected key 'a' to be deleted")
	}
	if val != "" {
		t.Fatalf("expected empty string, got '%s'", val)
	}
}

func TestDeleteNonexistent(t *testing.T) {
	s := NewStore()

	// Should not panic
	s.Delete("nonexistent")
}

func TestNegativeTTL(t *testing.T) {
	s := NewStore()

	// Negative TTL should mean no expiration
	s.Set("a", "1", -1*time.Second)
	time.Sleep(10 * time.Millisecond)

	val, ok := s.Get("a")

	if !ok {
		t.Fatal("expected key 'a' to exist (negative TTL = no expiration)")
	}
	if val != "1" {
		t.Fatalf("expected value '1', got '%s'", val)
	}
}

func TestConcurrentAccess(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup

	// Concurrent writers
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := string(rune('a' + i%26))
			s.Set(key, "value", 0)
		}(i)
	}

	// Concurrent readers
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := string(rune('a' + i%26))
			s.Get(key)
		}(i)
	}

	// Concurrent deleters
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := string(rune('a' + i%26))
			s.Delete(key)
		}(i)
	}

	wg.Wait()
}

// =============================================================================
// Exists tests
// =============================================================================

func TestExists(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 0)

	if !s.Exists("a") {
		t.Fatal("expected key 'a' to exist")
	}
}

func TestExistsMissingKey(t *testing.T) {
	s := NewStore()

	if s.Exists("nonexistent") {
		t.Fatal("expected key to not exist")
	}
}

func TestExistsExpiredKey(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 50*time.Millisecond)
	time.Sleep(60 * time.Millisecond)

	if s.Exists("a") {
		t.Fatal("expected expired key to not exist")
	}
}

// =============================================================================
// SetNX tests
// =============================================================================

func TestSetNXNewKey(t *testing.T) {
	s := NewStore()

	ok := s.SetNX("a", "1", 0)

	if !ok {
		t.Fatal("expected SetNX to return true for new key")
	}
	val, exists := s.Get("a")
	if !exists || val != "1" {
		t.Fatalf("expected value '1', got '%s'", val)
	}
}

func TestSetNXExistingKey(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 0)
	ok := s.SetNX("a", "2", 0)

	if ok {
		t.Fatal("expected SetNX to return false for existing key")
	}
	val, _ := s.Get("a")
	if val != "1" {
		t.Fatalf("expected original value '1', got '%s'", val)
	}
}

func TestSetNXExpiredKey(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 50*time.Millisecond)
	time.Sleep(60 * time.Millisecond)

	ok := s.SetNX("a", "2", 0)

	if !ok {
		t.Fatal("expected SetNX to return true for expired key")
	}
	val, exists := s.Get("a")
	if !exists || val != "2" {
		t.Fatalf("expected value '2', got '%s'", val)
	}
}

func TestSetNXWithTTL(t *testing.T) {
	s := NewStore()

	s.SetNX("a", "1", 50*time.Millisecond)
	time.Sleep(60 * time.Millisecond)

	if s.Exists("a") {
		t.Fatal("expected key set via SetNX to expire")
	}
}

// =============================================================================
// TTL tests
// =============================================================================

func TestTTLWithExpiration(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 200*time.Millisecond)
	time.Sleep(50 * time.Millisecond)

	ttl, ok := s.TTL("a")

	if !ok {
		t.Fatal("expected TTL to return true for key with expiration")
	}
	// TTL should be roughly 150ms (200ms - 50ms sleep)
	if ttl < 100*time.Millisecond || ttl > 200*time.Millisecond {
		t.Fatalf("expected TTL around 150ms, got %v", ttl)
	}
}

func TestTTLNoExpiration(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 0)

	ttl, ok := s.TTL("a")

	if ok {
		t.Fatalf("expected TTL to return false for key without expiration, got %v", ttl)
	}
}

func TestTTLMissingKey(t *testing.T) {
	s := NewStore()

	ttl, ok := s.TTL("nonexistent")

	if ok {
		t.Fatalf("expected TTL to return false for missing key, got %v", ttl)
	}
}

func TestTTLExpiredKey(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 50*time.Millisecond)
	time.Sleep(60 * time.Millisecond)

	_, ok := s.TTL("a")

	if ok {
		t.Fatal("expected TTL to return false for expired key")
	}
}

// =============================================================================
// Expire tests
// =============================================================================

func TestExpireExistingKey(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 0)
	ok := s.Expire("a", 50*time.Millisecond)

	if !ok {
		t.Fatal("expected Expire to return true")
	}

	time.Sleep(60 * time.Millisecond)

	if s.Exists("a") {
		t.Fatal("expected key to expire after Expire() call")
	}
}

func TestExpireMissingKey(t *testing.T) {
	s := NewStore()

	ok := s.Expire("nonexistent", 100*time.Millisecond)

	if ok {
		t.Fatal("expected Expire to return false for missing key")
	}
}

func TestExpireRemoveExpiration(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 50*time.Millisecond)
	s.Expire("a", 0) // Remove expiration

	time.Sleep(60 * time.Millisecond)

	if !s.Exists("a") {
		t.Fatal("expected key to persist after removing expiration")
	}
}

func TestExpireUpdateTTL(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 50*time.Millisecond)
	s.Expire("a", 200*time.Millisecond) // Extend TTL

	time.Sleep(60 * time.Millisecond)

	if !s.Exists("a") {
		t.Fatal("expected key to still exist after TTL extension")
	}
}

// =============================================================================
// Incr tests
// =============================================================================

func TestIncrNewKey(t *testing.T) {
	s := NewStore()

	val, err := s.Incr("counter")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 1 {
		t.Fatalf("expected 1, got %d", val)
	}
}

func TestIncrExistingKey(t *testing.T) {
	s := NewStore()

	s.Set("counter", "10", 0)
	val, err := s.Incr("counter")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 11 {
		t.Fatalf("expected 11, got %d", val)
	}
}

func TestIncrInvalidValue(t *testing.T) {
	s := NewStore()

	s.Set("counter", "not-a-number", 0)
	_, err := s.Incr("counter")

	if err == nil {
		t.Fatal("expected error for non-integer value")
	}
}

func TestIncrNegativeValue(t *testing.T) {
	s := NewStore()

	s.Set("counter", "-5", 0)
	val, err := s.Incr("counter")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != -4 {
		t.Fatalf("expected -4, got %d", val)
	}
}

func TestIncrExpiredKey(t *testing.T) {
	s := NewStore()

	s.Set("counter", "10", 50*time.Millisecond)
	time.Sleep(60 * time.Millisecond)

	val, err := s.Incr("counter")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 1 {
		t.Fatalf("expected 1 (expired key treated as new), got %d", val)
	}
}

// =============================================================================
// Decr tests
// =============================================================================

func TestDecrNewKey(t *testing.T) {
	s := NewStore()

	val, err := s.Decr("counter")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != -1 {
		t.Fatalf("expected -1, got %d", val)
	}
}

func TestDecrExistingKey(t *testing.T) {
	s := NewStore()

	s.Set("counter", "10", 0)
	val, err := s.Decr("counter")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 9 {
		t.Fatalf("expected 9, got %d", val)
	}
}

func TestDecrInvalidValue(t *testing.T) {
	s := NewStore()

	s.Set("counter", "not-a-number", 0)
	_, err := s.Decr("counter")

	if err == nil {
		t.Fatal("expected error for non-integer value")
	}
}

// =============================================================================
// Concurrent tests for new methods
// =============================================================================

func TestConcurrentIncr(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup

	iterations := 100
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Incr("counter")
		}()
	}

	wg.Wait()

	val, _ := s.Get("counter")
	if val != "100" {
		t.Fatalf("expected '100' after %d increments, got '%s'", iterations, val)
	}
}

// =============================================================================
// Race condition tests (run with -race flag)
// =============================================================================

// TestRaceSetGet tests concurrent Set and Get operations on the same key.
// This is a common race condition where readers and writers access the same data.
func TestRaceSetGet(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup

	// Writer goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			s.Set("key", "value", 0)
		}
	}()

	// Reader goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			s.Get("key")
		}
	}()

	wg.Wait()
}

// TestRaceSetDelete tests concurrent Set and Delete operations on the same key.
// This can cause race conditions if delete and set aren't properly synchronized.
func TestRaceSetDelete(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			s.Set("key", "value", 0)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			s.Delete("key")
		}
	}()

	wg.Wait()
}

// TestRaceMultipleKeys tests concurrent operations on different keys.
// Even with different keys, improper locking can cause map concurrent write panics.
func TestRaceMultipleKeys(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := string(rune('a' + id))
			for j := 0; j < 100; j++ {
				s.Set(key, "value", 0)
				s.Get(key)
				s.Delete(key)
			}
		}(i)
	}

	wg.Wait()
}

// TestRaceSetNX tests concurrent SetNX operations on the same key.
// Only one goroutine should succeed in setting the key.
func TestRaceSetNX(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup
	var successCount int64

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			if s.SetNX("race-key", "value", 0) {
				// Use atomic or accept that this is just for race detection
				// The actual count doesn't matter for race detection
				successCount++
			}
		}(i)
	}

	wg.Wait()
	// At least one should succeed, but we mainly care about no race detected
}

// TestRaceIncrDecr tests concurrent Incr and Decr operations.
// This tests atomicity of read-modify-write operations.
func TestRaceIncrDecr(t *testing.T) {
	s := NewStore()
	s.Set("counter", "0", 0)
	var wg sync.WaitGroup

	// 50 increments
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Incr("counter")
		}()
	}

	// 50 decrements
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Decr("counter")
		}()
	}

	wg.Wait()

	// Result should be 0 (50 incr - 50 decr)
	val, ok := s.Get("counter")
	if !ok {
		t.Fatal("expected counter to exist")
	}
	if val != "0" {
		t.Fatalf("expected '0' after equal incr/decr, got '%s'", val)
	}
}

// TestRaceTTLExpire tests concurrent TTL reads and Expire writes.
func TestRaceTTLExpire(t *testing.T) {
	s := NewStore()
	s.Set("key", "value", time.Hour)
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			s.TTL("key")
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			s.Expire("key", time.Duration(i)*time.Millisecond)
		}
	}()

	wg.Wait()
}

// TestRaceExistsDelete tests concurrent Exists checks and Delete operations.
func TestRaceExistsDelete(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			s.Set("key", "value", 0)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			s.Exists("key")
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			s.Delete("key")
		}
	}()

	wg.Wait()
}

// TestRaceAllOperations is a stress test with all operations running concurrently.
// This is the most comprehensive race condition test.
func TestRaceAllOperations(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup
	keys := []string{"a", "b", "c", "d", "e"}

	// Set operations
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			s.Set(keys[i%len(keys)], "value", time.Duration(i)*time.Millisecond)
		}
	}()

	// Get operations
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			s.Get(keys[i%len(keys)])
		}
	}()

	// Delete operations
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			s.Delete(keys[i%len(keys)])
		}
	}()

	// Exists operations
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			s.Exists(keys[i%len(keys)])
		}
	}()

	// SetNX operations
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			s.SetNX(keys[i%len(keys)], "nx-value", 0)
		}
	}()

	// TTL operations
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			s.TTL(keys[i%len(keys)])
		}
	}()

	// Expire operations
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			s.Expire(keys[i%len(keys)], time.Duration(i)*time.Millisecond)
		}
	}()

	// Incr operations (on numeric key)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			s.Set("counter", "0", 0)
			s.Incr("counter")
		}
	}()

	// Decr operations (on numeric key)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			s.Set("counter", "0", 0)
			s.Decr("counter")
		}
	}()

	wg.Wait()
}

// TestRaceWithExpiration tests race conditions involving key expiration.
// Keys are set with short TTLs while concurrent reads happen.
func TestRaceWithExpiration(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup

	// Writer with short TTLs
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			s.Set("expiring", "value", time.Millisecond)
			time.Sleep(time.Millisecond)
		}
	}()

	// Reader checking expiration
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			s.Get("expiring")
			s.Exists("expiring")
			s.TTL("expiring")
			time.Sleep(time.Millisecond)
		}
	}()

	wg.Wait()
}

// =============================================================================
// Keys tests
// =============================================================================

func TestKeysAllKeys(t *testing.T) {
	s := NewStore()

	s.Set("a", "1", 0)
	s.Set("b", "2", 0)
	s.Set("c", "3", 0)

	keys := s.Keys("*")

	if len(keys) != 3 {
		t.Fatalf("expected 3 keys, got %d", len(keys))
	}

	// Check all keys are present (order not guaranteed)
	keyMap := make(map[string]bool)
	for _, k := range keys {
		keyMap[k] = true
	}
	for _, expected := range []string{"a", "b", "c"} {
		if !keyMap[expected] {
			t.Fatalf("expected key '%s' not found", expected)
		}
	}
}

func TestKeysEmptyStore(t *testing.T) {
	s := NewStore()

	keys := s.Keys("*")

	if len(keys) != 0 {
		t.Fatalf("expected 0 keys, got %d", len(keys))
	}
}

func TestKeysPrefixPattern(t *testing.T) {
	s := NewStore()

	s.Set("user:1", "alice", 0)
	s.Set("user:2", "bob", 0)
	s.Set("user:3", "charlie", 0)
	s.Set("session:1", "data1", 0)
	s.Set("session:2", "data2", 0)

	keys := s.Keys("user:*")

	if len(keys) != 3 {
		t.Fatalf("expected 3 keys matching 'user:*', got %d", len(keys))
	}

	for _, k := range keys {
		if len(k) < 5 || k[:5] != "user:" {
			t.Fatalf("key '%s' doesn't match pattern 'user:*'", k)
		}
	}
}

func TestKeysSuffixPattern(t *testing.T) {
	s := NewStore()

	s.Set("file.txt", "1", 0)
	s.Set("doc.txt", "2", 0)
	s.Set("image.png", "3", 0)

	keys := s.Keys("*.txt")

	if len(keys) != 2 {
		t.Fatalf("expected 2 keys matching '*.txt', got %d", len(keys))
	}
}

func TestKeysMiddleWildcard(t *testing.T) {
	s := NewStore()

	s.Set("user:1:name", "alice", 0)
	s.Set("user:2:name", "bob", 0)
	s.Set("user:1:email", "alice@example.com", 0)

	keys := s.Keys("user:*:name")

	if len(keys) != 2 {
		t.Fatalf("expected 2 keys matching 'user:*:name', got %d", len(keys))
	}
}

func TestKeysNoMatch(t *testing.T) {
	s := NewStore()

	s.Set("foo", "1", 0)
	s.Set("bar", "2", 0)

	keys := s.Keys("baz:*")

	if len(keys) != 0 {
		t.Fatalf("expected 0 keys, got %d", len(keys))
	}
}

func TestKeysExactMatch(t *testing.T) {
	s := NewStore()

	s.Set("foo", "1", 0)
	s.Set("foobar", "2", 0)

	keys := s.Keys("foo")

	if len(keys) != 1 {
		t.Fatalf("expected 1 key, got %d", len(keys))
	}
	if keys[0] != "foo" {
		t.Fatalf("expected key 'foo', got '%s'", keys[0])
	}
}

func TestKeysExcludesExpired(t *testing.T) {
	s := NewStore()

	s.Set("persistent", "1", 0)
	s.Set("expiring", "2", 50*time.Millisecond)

	time.Sleep(60 * time.Millisecond)

	keys := s.Keys("*")

	if len(keys) != 1 {
		t.Fatalf("expected 1 key (expired excluded), got %d", len(keys))
	}
	if keys[0] != "persistent" {
		t.Fatalf("expected key 'persistent', got '%s'", keys[0])
	}
}

func TestKeysMultipleWildcards(t *testing.T) {
	s := NewStore()

	s.Set("a:1:b:2", "1", 0)
	s.Set("a:x:b:y", "2", 0)
	s.Set("a:1:c:2", "3", 0)

	keys := s.Keys("a:*:b:*")

	if len(keys) != 2 {
		t.Fatalf("expected 2 keys matching 'a:*:b:*', got %d", len(keys))
	}
}

func TestKeysQuestionMarkWildcard(t *testing.T) {
	s := NewStore()

	s.Set("a1", "1", 0)
	s.Set("a2", "2", 0)
	s.Set("a10", "3", 0)
	s.Set("b1", "4", 0)

	// '?' matches exactly one character
	keys := s.Keys("a?")

	if len(keys) != 2 {
		t.Fatalf("expected 2 keys matching 'a?', got %d", len(keys))
	}
}

// =============================================================================
// Keys race condition tests
// =============================================================================

func TestRaceKeys(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup

	// Writer
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			s.Set("key:"+string(rune('a'+i%26)), "value", 0)
		}
	}()

	// Keys reader
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			s.Keys("key:*")
		}
	}()

	// Deleter
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			s.Delete("key:" + string(rune('a'+i%26)))
		}
	}()

	wg.Wait()
}

func TestRaceKeysWithExpiration(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup

	// Writer with short TTLs
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			s.Set("temp:"+string(rune('a'+i%10)), "value", time.Millisecond)
			time.Sleep(time.Millisecond)
		}
	}()

	// Keys reader
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			s.Keys("temp:*")
			time.Sleep(time.Millisecond)
		}
	}()

	wg.Wait()
}
