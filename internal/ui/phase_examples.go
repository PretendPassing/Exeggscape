package ui

import (
	"embed"
	"image"
	"strings"
)

//go:embed assets/phases/*.png
var phaseFiles embed.FS

const phaseScreenWidth, phaseScreenHeight = 240, 160

// The same in-game command ends Ball only and the last Bait + Rock phase.
func illustratedPhase(hint string) string {
	switch hint {
	case "action_text", "copy_text_a":
		return "text_a"
	case "untimed_rock":
		return "rock"
	case "action_bait", "copy_bait_a":
		return "bait_a"
	case "sequence_ball_only", "sequence_bait_rock", "copy_ball_a", "copy_ball_after_bait":
		return "ball_a"
	}
	return ""
}

type phaseReference struct {
	file   string
	target image.Rectangle // coordinates in the full English game frame
}

func referenceForPhase(phase string) phaseReference {
	switch phase {
	case "text_a":
		return phaseReference{"text-en", image.Rect(1, 113, 239, 159)}
	case "bait_a":
		return phaseReference{"bait-en", image.Rect(181, 119, 222, 136)}
	case "rock":
		return phaseReference{"rock-en", image.Rect(126, 136, 169, 153)}
	case "ball_a":
		return phaseReference{"ball-en", image.Rect(126, 119, 169, 136)}
	}
	return phaseReference{}
}

func loadPhasePictures() map[string]guideBitmap {
	pictures := make(map[string]guideBitmap)
	files, _ := phaseFiles.ReadDir("assets/phases")
	for _, file := range files {
		data, err := phaseFiles.ReadFile("assets/phases/" + file.Name())
		if err != nil {
			continue
		}
		if pic, err := readGuideBitmap(data); err == nil {
			pictures[strings.TrimSuffix(file.Name(), ".png")] = pic
		}
	}
	return pictures
}
