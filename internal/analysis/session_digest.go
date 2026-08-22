package analysis

import (
	"example.com/microscopy-review-service/internal/model"
	"fmt"
	"strings"
)

type Digest struct {
	SessionID    string       `json:"session_id"`
	State        string       `json:"state"`
	FrameStats   FrameStats   `json:"frame_stats"`
	FindingStats FindingStats `json:"finding_stats"`
	Text         string       `json:"text"`
}

func BuildDigest(session model.ReviewSession) Digest {
	catalogUse(session)
	frames := DescribeFrames(session.Frames)
	findings := DescribeFindings(session.Findings)
	parts := []string{session.ID, string(session.State), fmt.Sprintf("%d frames", frames.Count), fmt.Sprintf("%d findings", findings.Count)}
	if findings.HasQualityConcern {
		parts = append(parts, "quality concern")
	}
	return Digest{SessionID: session.ID, State: string(session.State), FrameStats: frames, FindingStats: findings, Text: strings.Join(parts, " | ")}
}
func DigestText(session model.ReviewSession) string { return BuildDigest(session).Text }
func IsReady(session model.ReviewSession) bool {
	return session.State == model.SessionFinalized && len(session.Frames) > 0
}
func CompletionPercent(session model.ReviewSession) int {
	if session.State == model.SessionFinalized {
		return 100
	}
	if len(session.Frames) > 0 {
		return 50
	}
	return 0
}
func FrameIDs(session model.ReviewSession) []string {
	ids := make([]string, 0, len(session.Frames))
	for _, frame := range session.Frames {
		ids = append(ids, frame.ID)
	}
	return ids
}

func BuildFinalizationDigest(session model.ReviewSession) Digest {
	return BuildDigest(session)
}
