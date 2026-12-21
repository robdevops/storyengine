package story

// Snapshot holds the data needed to play a checked story after a restart.
// Shadow the live functions and app-specific Map in the JSON representation.
// The package loader rebinds these resources from the original archive.
type Snapshot struct {
	*Story
	Macros, Picture, Sound, Map bool
	Voices                      *VoiceSnapshot
	Continuations               map[string]string
}

type VoiceSnapshot struct {
	*Voices
	Open bool
}

func (s *Story) Snapshot() Snapshot {
	x := Snapshot{Story: s, Macros: len(s.Macros) > 0, Picture: s.Picture != nil, Sound: s.Sound != nil, Map: s.Map != nil, Continuations: s.cont}
	if s.Voices != nil {
		x.Voices = &VoiceSnapshot{Voices: s.Voices, Open: s.Voices.Open != nil}
	}
	return x
}

// Restore reconnects the private continuation table used for split delays.
// Fields used only by Check are omitted. The CLI always checks fresh sources.
func (x Snapshot) Restore() *Story {
	x.Story.cont = x.Continuations
	if x.Voices != nil {
		x.Story.Voices = x.Voices.Voices
	}
	return x.Story
}
