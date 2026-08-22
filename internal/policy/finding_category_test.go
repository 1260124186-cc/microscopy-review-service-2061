package policy
import (
 "example.com/microscopy-review-service/internal/model"
 "testing"
)
func TestUnsupportedFindingCategoryRejectedByPolicy(t *testing.T) {
 d := DecideFinding(model.ReviewSession{State:model.SessionOpen}, "bogus", "a valid note")
 if d.Allowed || d.Code != "invalid_input" { t.Fatalf("want invalid_input rejection, got %#v", d) }
}
