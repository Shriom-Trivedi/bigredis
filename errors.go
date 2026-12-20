package main

import "errors"

var ErrKeyDoesNotExist = errors.New("Key does not exist")
var ErrEmptyKey = errors.New("Key is mandatory.")

var ErrStoreFull = errors.New("Store is full.")
