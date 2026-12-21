package errorUtils

import "errors"

var ErrKeyNotFound = errors.New("Key not found.")
var ErrEmptyKey = errors.New("Key is mandatory.")

var ErrStoreFull = errors.New("Store is full.")
