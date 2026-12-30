package c_error

import "errors"


var ErrRedisKeyNotFound = errors.New("redis key not found")