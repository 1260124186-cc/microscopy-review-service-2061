package store

import (
	"example.com/microscopy-review-service/internal/model"
	"testing"
	"time"
)

func TestRepositoryCopiesData(t *testing.T) {
	r := NewMemoryRepository()
	s := model.Slide{ID: "s", Label: "x", Instrument: "i", CapturedAt: time.Now(), State: model.SlideAvailable}
	if err := r.PutSlide(s); err != nil {
		t.Fatal(err)
	}
	got, err := r.GetSlide("s")
	if err != nil {
		t.Fatal(err)
	}
	got.Label = "changed"
	again, _ := r.GetSlide("s")
	if again.Label != "x" {
		t.Fatal("repository exposed mutable data")
	}
}
