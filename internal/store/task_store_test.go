package store_test

import (
	"testing"

	"go-practice/internal/store"
)

func TestMemoryUserStore_CreateAndGet(t *testing.T) {
	s := store.NewMemoryUserStore()

	// 1. Create a user
	user, err := s.Create("alice", "hashed_password")
	if err != nil {
		t.Fatalf("unexpected error creating user: %v", err)
	}
	if user.ID != 1 || user.Username != "alice" {
		t.Errorf("unexpected user values: %+v", user)
	}

	// 2. Prevent duplicate usernames
	_, err = s.Create("alice", "another_hash")
	if err != store.ErrUserAlreadyExists {
		t.Errorf("expected ErrUserAlreadyExists, got %v", err)
	}

	// 3. Lookup by username
	found, err := s.GetByUsername("alice")
	if err != nil || found.ID != user.ID {
		t.Errorf("failed to retrieve user by username: %v", err)
	}

	// 4. Lookup non-existent
	_, err = s.GetByUsername("bob")
	if err != store.ErrUserNotFound {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}

func TestMemoryTaskStore_ScopedToUser(t *testing.T) {
	s := store.NewMemoryTaskStore()

	// User 1 creates a task
	t1 := s.Create(1, "Alice's Task")
	// User 2 creates a task
	t2 := s.Create(2, "Bob's Task")

	// Verify User 1 only sees Alice's Task
	aliceTasks := s.GetAllByUserID(1)
	if len(aliceTasks) != 1 || aliceTasks[0].ID != t1.ID {
		t.Errorf("expected Alice to have 1 task, got %+v", aliceTasks)
	}

	// Verify User 2 cannot access Alice's Task
	_, found := s.GetByID(2, t1.ID)
	if found {
		t.Errorf("Bob should not be able to access Alice's task")
	}

	// Verify User 2 cannot update Alice's Task
	_, updated := s.Update(2, t1.ID, "Tampered", true)
	if updated {
		t.Errorf("Bob should not be able to update Alice's task")
	}

	// Verify User 2 cannot delete Alice's Task
	deleted := s.Delete(2, t1.ID)
	if deleted {
		t.Errorf("Bob should not be able to delete Alice's task")
	}

	// Verify Alice can delete her own task
	deleted = s.Delete(1, t1.ID)
	if !deleted {
		t.Errorf("Alice should be able to delete her task")
	}

	_ = t2
}
