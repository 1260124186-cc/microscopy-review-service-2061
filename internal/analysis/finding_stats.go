package analysis

import (
	"example.com/microscopy-review-service/internal/model"
	"sort"
	"strings"
)

type FindingStats struct {
	Count             int            `json:"count"`
	Categories        map[string]int `json:"categories"`
	Notes             []string       `json:"notes"`
	HasQualityConcern bool           `json:"has_quality_concern"`
}

func DescribeFindings(findings []model.Finding) FindingStats {
	result := FindingStats{Count: len(findings), Categories: map[string]int{}, Notes: make([]string, 0, len(findings))}
	for _, finding := range findings {
		result.Categories[finding.Category]++
		note := strings.TrimSpace(finding.Note)
		if note != "" {
			result.Notes = append(result.Notes, note)
		}
		if finding.Category == "quality" {
			result.HasQualityConcern = true
		}
	}
	sort.Strings(result.Notes)
	return result
}
func Categories(findings []model.Finding) []string {
	seen := map[string]bool{}
	for _, finding := range findings {
		seen[finding.Category] = true
	}
	result := make([]string, 0, len(seen))
	for category := range seen {
		result = append(result, category)
	}
	sort.Strings(result)
	return result
}
func ContainsCategory(findings []model.Finding, category string) bool {
	for _, finding := range findings {
		if finding.Category == category {
			return true
		}
	}
	return false
}
func NotesLength(findings []model.Finding) int {
	total := 0
	for _, finding := range findings {
		total += len([]rune(finding.Note))
	}
	return total
}
func LatestFinding(findings []model.Finding) (model.Finding, bool) {
	if len(findings) == 0 {
		return model.Finding{}, false
	}
	latest := findings[0]
	for _, finding := range findings[1:] {
		if finding.CreatedAt.After(latest.CreatedAt) {
			latest = finding
		}
	}
	return latest, true
}
