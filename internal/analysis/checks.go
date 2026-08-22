package analysis

import (
	"example.com/microscopy-review-service/internal/model"
	"fmt"
)

type CheckResult struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail"`
}

func CheckSession(session model.ReviewSession) []CheckResult {
	result := make([]CheckResult, 0, 6)
	result = append(result, CheckResult{"state", session.State.Valid(), fmt.Sprintf("state=%s", session.State)})
	result = append(result, CheckResult{"frames", len(session.Frames) > 0, fmt.Sprintf("frames=%d", len(session.Frames))})
	result = append(result, CheckResult{"sequence", Continuous(session.Frames), "frame sequence is continuous"})
	result = append(result, CheckResult{"quality", DescribeFrames(session.Frames).Mean >= .4, fmt.Sprintf("mean=%.2f", DescribeFrames(session.Frames).Mean)})
	result = append(result, CheckResult{"finding-categories", findingCategoriesKnown(session.Findings), "all finding categories are recognized"})
	result = append(result, CheckResult{"size", len(session.Frames) <= 200 && len(session.Findings) <= 500, "within session limits"})
	return result
}
func findingCategoriesKnown(findings []model.Finding) bool {
	for _, finding := range findings {
		if !model.ValidFindingCategory(finding.Category) {
			return false
		}
	}
	return true
}
func AllPassed(results []CheckResult) bool {
	for _, result := range results {
		if !result.Passed {
			return false
		}
	}
	return true
}
func FailedNames(results []CheckResult) []string {
	names := make([]string, 0)
	for _, result := range results {
		if !result.Passed {
			names = append(names, result.Name)
		}
	}
	return names
}
func CheckText(results []CheckResult) string {
	if AllPassed(results) {
		return "all checks passed"
	}
	return fmt.Sprintf("failed checks: %v", FailedNames(results))
}
func CountPassed(results []CheckResult) int {
	count := 0
	for _, result := range results {
		if result.Passed {
			count++
		}
	}
	return count
}
func CountFailed(results []CheckResult) int           { return len(results) - CountPassed(results) }
func SessionHealthy(session model.ReviewSession) bool { return AllPassed(CheckSession(session)) }
