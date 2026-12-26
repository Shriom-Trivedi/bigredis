package main

import (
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
func dispatch(s Storer, c Command) {
	// dispatcher recieves a cmd and
	// parses it to call the appropriate store method.
	// ex:
	// Command -> {Op: "SET", key: "env", Value: "prod"}
	// will turn into s.Set("env", "production")

	switch c.Op {
	case "SET":
		log.Printf("SET key %s", c.Key)
		s.Set(c.Key, c.Value)
	case "GET":
		s.Get(c.Key)
	case "KEYS":
		s.Keys()
	case "LEN":
		s.Len()
	case "DELETE":
		s.Delete(c.Key)
	case "INCR":
		s.Incr(c.Key)
		// case "CLONE": TODO: Add an cmd support for CLONE cmd.
		// 	s.Clone()
	}

}

// RestoreOnBoot replays a slice of cmds against the store.
func RestoreOnBoot(s Storer, cmds []Command) {
	var wg sync.WaitGroup

	for _, c := range cmds {
		wg.Go(func() {
			dispatch(s, c)
		})
	}

	wg.Wait()
}
