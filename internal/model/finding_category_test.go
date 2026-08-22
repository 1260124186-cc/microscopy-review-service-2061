package model
import "testing"
func TestFindingIsUsableRejectsUnknownCategory(t *testing.T) { if (Finding{ID:"f",Category:"bogus",Note:"bad category"}).IsUsable() { t.Fatal("unknown category considered usable") } }
