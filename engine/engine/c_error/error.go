package c_error

import "errors"


var ErrRedisKeyNotFound = errors.New("redis key not found")

var ErrUpstreamNotFound = errors.New("upstream not found")
var ErrDestinationNotFound = errors.New("destination not found")