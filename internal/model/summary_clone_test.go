package model

import "testing"

func TestCloneSummaryOwnsCategoryMap(t *testing.T) {
	original := Summary{Categories: map[string]int{"quality": 1}}
	copy := CloneSummary(original)
	copy.Categories["artifact"] = 0
	if _, changed := original.Categories["artifact"]; changed {
		t.Fatalf("summary clone exposed category map: %#v", original.Categories)
	}
}
