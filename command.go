package main

import (
	"fmt"
	"log"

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

// RestoreOnBoot replays cmds against the store one at a time, in order.
// Order matters: "SET k 1" then "SET k 2" must always leave k as "2".
// It stops at the first failing command and returns its error, so a
// half-restored store is never mistaken for a complete one.
func RestoreOnBoot(s Storer, cmds []Command) error {
	for i, c := range cmds {
		if err := dispatch(s, c); err != nil {
			return fmt.Errorf("replay command %d (%s %q): %w", i, c.Op, c.Key, err)
		}
	}

	return nil
}
