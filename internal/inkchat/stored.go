package inkchat

import "encoding/json"

// Days reports whether the engine found a day counter, so that its plays
// pass Day N checkpoints.
func (e *Engine) Days() bool { return e.dayVar != "" }

// ConfOK reports whether b, a stored Engine.Conf, reads as one of
// this build's rules, so a loader can rebuild an engine from it later
// without learning again. It does not check that b is for given
// parts: New does, once they are loaded.
func ConfOK(b []byte) bool {
	var c conf
	return json.Unmarshal(b, &c) == nil && c.Rev == Rev && c.Parts != "" && c.Host != nil
}
