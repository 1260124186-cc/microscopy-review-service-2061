package model

import (
	"testing"
	"time"
)

func TestSlideCannotArchiveWithOpenSession(t *testing.T) {
	slide := Slide{ID: "s", Label: "sample", Instrument: "scope", CapturedAt: time.Now(), State: SlideAvailable}
	if slide.CanArchive(1) {
		t.Fatal("slide with an open session was considered safe to archive")
	}
	if !slide.CanArchive(0) {
		t.Fatal("slide without open sessions was not archivable")
	}
}
