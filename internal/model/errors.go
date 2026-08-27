package model

import "errors"

var (
	ErrNotFound      = errors.New("not_found")
	ErrConflict      = errors.New("conflict")
	ErrInvalid       = errors.New("invalid_input")
	ErrClosed        = errors.New("session_closed")
	ErrEmpty         = errors.New("empty_session")
	ErrArchivedSlide = errors.New("archived_slide")
)
