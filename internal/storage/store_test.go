package storage

import (
	"bytes"
	"errors"
	"fmt"
	"sync"
	"testing"
)

// entry is one Set call that a test case runs before it checks the result.
type entry struct {
	key   string
	value []byte
}

// newStoreWith returns a store after it runs Set for each entry, in order.
func newStoreWith(entries []entry) *MemoryStore {
	store := NewMemoryStore()
	for _, e := range entries {
		store.Set(e.key, e.value)
	}

	return store
}

func TestMemoryStoreGet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		entries []entry
		key     string
		want    []byte
		wantErr error
	}{
		{
			name:    "existing key",
			entries: []entry{{"a", []byte("1")}},
			key:     "a",
			want:    []byte("1"),
		},
		{
			name:    "missing key",
			entries: []entry{{"a", []byte("1")}},
			key:     "b",
			wantErr: ErrNotFound,
		},
		{
			name:    "empty store",
			key:     "a",
			wantErr: ErrNotFound,
		},
		{
			name:    "second Set overwrites the first",
			entries: []entry{{"a", []byte("1")}, {"a", []byte("2")}},
			key:     "a",
			want:    []byte("2"),
		},
		{
			name:    "empty value is not a missing key",
			entries: []entry{{"a", []byte{}}},
			key:     "a",
			want:    []byte{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			store := newStoreWith(tc.entries)

			got, err := store.Get(tc.key)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Get(%q) error = %v, want %v", tc.key, err, tc.wantErr)
			}

			if !bytes.Equal(got, tc.want) {
				t.Errorf("Get(%q) = %q, want %q", tc.key, got, tc.want)
			}
		})
	}
}

func TestMemoryStoreDelete(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		entries []entry
		key     string
		want    bool
	}{
		{
			name:    "existing key",
			entries: []entry{{"a", []byte("1")}},
			key:     "a",
			want:    true,
		},
		{
			name:    "missing key",
			entries: []entry{{"a", []byte("1")}},
			key:     "b",
			want:    false,
		},
		{
			name: "empty store",
			key:  "a",
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			store := newStoreWith(tc.entries)

			if got := store.Delete(tc.key); got != tc.want {
				t.Errorf("Delete(%q) = %v, want %v", tc.key, got, tc.want)
			}

			if _, err := store.Get(tc.key); !errors.Is(err, ErrNotFound) {
				t.Errorf("Get(%q) after Delete error = %v, want %v", tc.key, err, ErrNotFound)
			}
		})
	}
}

func TestMemoryStore(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		goroutines  int
		deleteAfter bool
		sharedKey   bool
		getKey      func(index int) string
	}{
		{
			name:        "100 goroutines SET and GET unique keys",
			goroutines:  100,
			deleteAfter: false,
			getKey: func(index int) string {
				return fmt.Sprintf("key-%d", index)
			},
		},
		{
			name:        "100 goroutines SET, GET, and DELETE unique keys",
			goroutines:  100,
			deleteAfter: true,
			getKey: func(index int) string {
				return fmt.Sprintf("key-%d", index)
			},
		},
		{
			name:        "100 goroutines contending on single shared key",
			goroutines:  100,
			deleteAfter: true,
			sharedKey:   true,
			getKey: func(_ int) string {
				return "shared-key"
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			store := NewMemoryStore()
			var wg sync.WaitGroup

			for i := 0; i < tc.goroutines; i++ {
				wg.Add(1)

				go func() {
					defer wg.Done()

					key := tc.getKey(i)
					val := []byte(fmt.Sprintf("val-%d", i))

					store.Set(key, val)

					got, err := store.Get(key)

					// Only a shared key can be missing here: another goroutine
					// can delete it between this Set and this Get.
					missingIsOK := tc.sharedKey && errors.Is(err, ErrNotFound)
					if err != nil && !missingIsOK {
						t.Errorf("Get(%q) error = %v, want nil", key, err)
						return
					}

					// A unique key belongs to this goroutine only, so Get must
					// return the value that this goroutine stored.
					if !tc.sharedKey && !bytes.Equal(got, val) {
						t.Errorf("Get(%q) = %q, want %q", key, got, val)
					}

					if tc.deleteAfter {
						store.Delete(key)
					}
				}()
			}

			wg.Wait()

			if tc.deleteAfter {
				for i := 0; i < tc.goroutines; i++ {
					key := tc.getKey(i)

					if _, err := store.Get(key); !errors.Is(err, ErrNotFound) {
						t.Errorf("expected ErrNotFound for %q after delete, got %v", key, err)
					}
				}
			}
		})
	}
}

func TestMemoryStoreCopiesValues(t *testing.T) {
	t.Parallel()

	t.Run("doesn't mutate value after SET", func(t *testing.T) {
		t.Parallel()

		store := NewMemoryStore()
		key := "rates"
		valueToModify := []byte{1, 2, 3}
		expectedValue := bytes.Clone(valueToModify)

		store.Set(key, valueToModify)
		valueToModify[0] = 4

		storedValue, err := store.Get(key)
		if err != nil {
			t.Fatalf("Get(%q) error = %v, want nil", key, err)
		}

		if !bytes.Equal(expectedValue, storedValue) {
			t.Errorf("Get(%q) = %v, want %v", key, storedValue, expectedValue)
		}
	})

	t.Run("doesn't mutate value after GET", func(t *testing.T) {
		t.Parallel()

		store := NewMemoryStore()
		key := "rates"
		value := []byte{1, 2, 3}
		expectedValue := bytes.Clone(value)

		store.Set(key, value)
		valueToModify, err := store.Get(key)
		if err != nil {
			t.Fatalf("Get(%q) error = %v, want nil", key, err)
		}

		valueToModify[0] = 4

		storedValue, err := store.Get(key)
		if err != nil {
			t.Fatalf("Get(%q) error = %v, want nil", key, err)
		}

		if !bytes.Equal(expectedValue, storedValue) {
			t.Errorf("Get(%q) = %v, want %v", key, storedValue, expectedValue)
		}
	})
}
