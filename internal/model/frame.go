package model

import "time"

type Frame struct {
	ID         string    `json:"id"`
	Source     string    `json:"source"`
	Quality    float64   `json:"quality"`
	Sequence   int       `json:"sequence"`
	CapturedAt time.Time `json:"captured_at"`
}

func (f Frame) ValidQuality() bool { return f.Quality >= 0 && f.Quality <= 1 }
func (f Frame) IsUsable() bool     { return f.ID != "" && f.Source != "" && f.ValidQuality() }
