package fungus

import (
	"testing"

	"github.com/robdevops/storyengine/internal/unity"
)

func TestSharedBackdropIsSkippedAcrossScenes(t *testing.T) {
	original := unity.PPtr{FileID: 1, PathID: 80}
	alias := unity.PPtr{FileID: 2, PathID: 80}
	first := &Scene{
		UISprites:       map[int64]unity.PPtr{10: original},
		RevealBackdrops: map[int64]bool{10: true},
	}
	second := &Scene{
		UISprites:         map[int64]unity.PPtr{20: alias, 21: original},
		RevealBackdrops:   map[int64]bool{},
		openingCandidates: []int64{20, 21},
	}
	classifyBackdrops([]*Scene{second, first}, func(scene *Scene, sprite unity.PPtr) spriteAsset {
		if scene == first || sprite == alias {
			return spriteAsset{file: "shared.assets", pathID: 80}
		}
		return spriteAsset{file: "other.assets", pathID: 80}
	})
	if !second.RevealBackdrops[20] || second.RevealBackdrops[21] || second.OpeningArt != original {
		t.Fatalf("backdrops %v, opening art %v", second.RevealBackdrops, second.OpeningArt)
	}
}
