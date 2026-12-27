package main

import (
	"errors"
	"testing"

	"github.com/Shriom-Trivedi/bigredis/errorUtils"
	"github.com/Shriom-Trivedi/bigredis/store/kv"
)

func TestRestoreOnBoot_PreservesOrder(t *testing.T) {
	cmds := []Command{
		{Op: "SET", Key: "k", Value: "1"},
		{Op: "SET", Key: "k", Value: "2"},
		{Op: "SET", Key: "k", Value: "3"},
	}

	// Repeated because an unordered replay can still get it right by luck.
	for i := range 200 {
		s := kv.NewStore(0)

		if err := RestoreOnBoot(s, cmds); err != nil {
			t.Fatalf("run %d: RestoreOnBoot() error = %v", i, err)
		}

		if got, err := s.Get("k"); err != nil || got != "3" {
			t.Fatalf("run %d: Get(k) = %q, %v, want \"3\"", i, got, err)
		}
	}
}

func TestRestoreOnBoot_StopsAtFirstError(t *testing.T) {
	s := kv.NewStore(0)

	err := RestoreOnBoot(s, []Command{
		{Op: "SET", Key: "before", Value: "1"},
		{Op: "SET", Key: "", Value: "bad"},
		{Op: "SET", Key: "after", Value: "1"},
	})

	if !errors.Is(err, errorUtils.ErrEmptyKey) {
		t.Fatalf("RestoreOnBoot() error = %v, want ErrEmptyKey", err)
	}

	if _, err := s.Get("before"); err != nil {
		t.Errorf("command before the failure was not applied: %v", err)
	}

	if _, err := s.Get("after"); !errors.Is(err, errorUtils.ErrKeyNotFound) {
		t.Errorf("command after the failure was applied, Get() error = %v", err)
	}
}
