package core

import (
	"errors"
	"example.com/pz12/internal/api"
)

var ErrNotFound = errors.New("not_found")
var ErrInvalid = errors.New("invalid_input")

type Note = api.Note
type Update = api.NoteUpdate
