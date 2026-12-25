package project

import "math"

// DefaultDialogueStyle returns the warm-paper dialogue overlay geometry for a
// canvas resolution: 6% inset, 68% top, 88% width, 26% height.
func DefaultDialogueStyle(resolution Resolution) DialogueStyle {
	width := float64(resolution.Width)
	height := float64(resolution.Height)
	return DialogueStyle{
		X:          math.Round(width * 0.06),
		Y:          math.Round(height * 0.68),
		Width:      math.Round(width * 0.88),
		Height:     math.Round(height * 0.26),
		Opacity:    0.96,
		Visible:    true,
		Entrance:   EntranceRise,
		DurationMs: 450,
	}
}

// EffectiveDialogueStyle returns the project's stored dialogue style or the
// default for the project canvas.
func EffectiveDialogueStyle(project Project) DialogueStyle {
	if project.DialogueStyle != nil {
		return *project.DialogueStyle
	}
	return DefaultDialogueStyle(project.Resolution)
}
