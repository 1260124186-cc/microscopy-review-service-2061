package model

type SlideState string

const (
	SlideAvailable SlideState = "available"
	SlideArchived  SlideState = "archived"
)

type SessionState string

const (
	SessionOpen      SessionState = "open"
	SessionFinalized SessionState = "finalized"
)

func (s SlideState) Valid() bool   { return s == SlideAvailable || s == SlideArchived }
func (s SessionState) Valid() bool { return s == SessionOpen || s == SessionFinalized }
