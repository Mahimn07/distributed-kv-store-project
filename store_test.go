package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestPutAndGet(t *testing.T) {
	store := NewStore()
	store.Put("color", "blue")

	value, found := store.Get("color")
	if !found {
		t.Fatal("Get reported that the saved key was missing")
	}
	if value != "blue" {
		t.Fatalf("Get returned %q, want %q", value, "blue")
	}
}

func TestGetMissingKey(t *testing.T) {
	store := NewStore()

	value, found := store.Get("unknown")
	if found {
		t.Fatal("Get reported that a missing key exists")
	}
	if value != "" {
		t.Fatalf("Get returned %q for a missing key, want an empty string", value)
	}
}

func TestPutReplacesExistingValue(t *testing.T) {
	store := NewStore()
	store.Put("color", "blue")
	store.Put("color", "green")

	value, found := store.Get("color")
	if !found {
		t.Fatal("Get reported that the replaced key was missing")
	}
	if value != "green" {
		t.Fatalf("Get returned %q after replacement, want %q", value, "green")
	}
}

func TestDeleteRemovesKey(t *testing.T) {
	store := NewStore()
	store.Put("color", "blue")

	store.Delete("color")
	if _, found := store.Get("color"); found {
		t.Fatal("Get found a key after it was deleted")
	}
}

func TestDeleteMissingKeyIsSafe(t *testing.T) {
	store := NewStore()
	store.Delete("unknown")
}

func TestCountKeysifMapisEmpty(t *testing.T) {
	store := NewStore()
	cnt := store.Count()

	if cnt != 0 {
		t.Fatal("Did not count correctly presence of unkown key, instead it should be 0")

	}
}

func TestCountKeysifMapisnotEmpty(t *testing.T) {
	store := NewStore()
	store.Put("name", "mahimn")
	store.Put("color", "green")

	if cnt := store.Count(); cnt != 2 {
		t.Fatalf("Did not count correctly presence of unkown key, instead it should be 2 but showed %d", cnt)

	}
}

func TestConcurrentPutsAndGets(t *testing.T) {
	store := NewStore()
	const workers = 50

	var waitGroup sync.WaitGroup
	waitGroup.Add(workers)

	for i := 0; i < workers; i++ {
		go func(workerID int) {
			defer waitGroup.Done()

			key := fmt.Sprintf("key-%d", workerID)
			store.Put(key, key)

			value, found := store.Get(key)
			if !found || value != key {
				t.Errorf("Get(%q) = (%q, %t), want (%q, true)", key, value, found, key)
			}
		}(i)
	}

	waitGroup.Wait()

	if got := store.Count(); got != workers {
		t.Errorf("Count() = %d, want %d", got, workers)
	}
}
