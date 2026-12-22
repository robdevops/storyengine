package main

import (
	"errors"

	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
	"github.com/robdevops/storyengine/story"
)

// errCanvasNotYet is what reading a Unity build's SceneCanvas graphs
// gives until their reader is joined to storyengine's.
var errCanvasNotYet = errors.New("a Unity game of SceneCanvas graphs, which storyengine can't read yet")

// readUnityCanvas reads the SceneCanvas graphs of the Unity build b,
// opened for v as ub, its classes laid out from src.
func readUnityCanvas(v variant, ub *unityBuild, b *unity.Build, src layout.Source) (*story.Story, error) {
	return nil, errCanvasNotYet
}
