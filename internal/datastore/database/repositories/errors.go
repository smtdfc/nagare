package repositories

import "errors"

var ErrNotFound = errors.New("repository: record not found")
var ErrMessageCursorNotFound = errors.New("message cursor not found")
