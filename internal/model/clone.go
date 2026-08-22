package model

func CloneSlide(in Slide) Slide       { return in }
func CloneFrame(in Frame) Frame       { return in }
func CloneFinding(in Finding) Finding { return in }
func CloneSummary(in Summary) Summary {
	categories := make(map[string]int, len(in.Categories))
	for key, value := range in.Categories {
		categories[key] = value
	}
	in.Categories = categories
	return in
}
func CloneSession(in ReviewSession) ReviewSession {
	catalogUse()
	out := in
	out.Frames = append([]Frame(nil), in.Frames...)
	out.Findings = append([]Finding(nil), in.Findings...)
	out.Summary = CloneSummary(in.Summary)
	return out
}
