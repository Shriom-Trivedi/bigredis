package main

import (
	"fmt"
	"log"
	"sync"

	. "github.com/Shriom-Trivedi/bigredis/store"
)

// Command is a parsed Redis-sh operation: opcode plus its arguments.
type Command struct {
	Op    string
	Key   string
	Value string
}

// dispatch is a tiny switch that turns a command into a store call.
func dispatch(s Storer, c Command) error {
	// dispatcher recieves a cmd and
	// parses it to call the appropriate store method.
	// ex:
	// Command -> {Op: "SET", key: "env", Value: "prod"}
	// will turn into s.Set("env", "production")

	switch c.Op {
	case "SET":
		log.Printf("SET key %s", c.Key)
		return s.Set(c.Key, c.Value)
	case "GET":
		_, err := s.Get(c.Key)
		return err
	case "KEYS":
		s.Keys()
	case "LEN":
		s.Len()
	case "DELETE":
		s.Delete(c.Key)
	case "INCR":
		_, err := s.Incr(c.Key)
		return err
	// case "CLONE": TODO: Add an cmd support for CLONE cmd.
	// 	s.Clone()
	default:
		return fmt.Errorf("unknown op %q", c.Op)
	}

	return nil
}

// RestoreOnBoot replays a slice of cmds against the store.
func RestoreOnBoot(s Storer, cmds []Command) {
	var wg sync.WaitGroup
	errs := make(chan error, len(cmds))

	for _, c := range cmds {
		wg.Go(func() {
			errs <- dispatch(s, c)
		})
	}

	go func() {
		wg.Wait()
		close(errs)
	}()

	for err := range errs {
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	}
}
