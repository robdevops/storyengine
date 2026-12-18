package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/robdevops/storyengine/story"
)

const ifHeading = "interactive fiction (IF)"

func isIF(ext string) bool {
	switch strings.ToLower(ext) {
	case ".ulx", ".gblorb", ".glb", ".blorb", ".zblorb", ".zlb",
		".z1", ".z2", ".z3", ".z4", ".z5", ".z6", ".z7", ".z8":
		return true
	}
	return false
}

func readIF(path, id string) (*story.Story, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	var header [12]byte
	if _, err := io.ReadFull(file, header[:]); err != nil {
		return nil, err
	}
	title := filepath.Base(path)
	title = strings.TrimSuffix(title, filepath.Ext(title))
	zcode := header[0] >= 1 && header[0] <= 8
	if !zcode && string(header[:4]) != "Glul" {
		end := int64(binary.BigEndian.Uint32(header[4:8])) + 8
		if string(header[:4]) != "FORM" || string(header[8:]) != "IFRS" || end < 12 || end > info.Size() {
			return nil, errors.New("invalid interactive fiction container")
		}
		found := false
		for pos := int64(12); pos+8 <= end; {
			if _, err := file.ReadAt(header[:8], pos); err != nil {
				return nil, err
			}
			size := int64(binary.BigEndian.Uint32(header[4:8]))
			start := pos + 8
			pos = start + size + size%2
			if pos > end {
				return nil, errors.New("invalid Blorb chunk size")
			}
			switch string(header[:4]) {
			case "GLUL":
				if size >= 36 {
					if _, err := file.ReadAt(header[:4], start); err != nil {
						return nil, err
					}
					found = string(header[:4]) == "Glul"
				}
			case "ZCOD":
				if size >= 64 {
					if _, err := file.ReadAt(header[:1], start); err != nil {
						return nil, err
					}
					zcode = header[0] >= 1 && header[0] <= 8
					found = found || zcode
				}
			case "IFmd":
				var metadata struct {
					Title string `xml:"story>bibliographic>title"`
				}
				if size <= 1<<20 && xml.NewDecoder(io.NewSectionReader(file, start, size)).Decode(&metadata) == nil {
					if name := strings.Join(strings.Fields(metadata.Title), " "); name != "" {
						title = name
					}
				}
			}
		}
		if !found {
			return nil, errors.New("Blorb contains no supported program")
		}
	} else if zcode && info.Size() < 64 {
		return nil, errors.New("truncated Z-code header")
	} else if info.Size() < 36 {
		return nil, errors.New("truncated Glulx header")
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	st, err := story.Parse(strings.NewReader(":: Start\n<<textinput $command \"[[Command|Start]]\">>\n"), id)
	if err != nil {
		return nil, err
	}
	st.Title, st.Category, st.IFPath = title, ifHeading, path
	st.IFZCode = zcode
	return st, nil
}

type glkUpdate struct {
	Type  string
	Gen   int
	Input []struct {
		ID   int
		Type string
	}
	Content []struct {
		Text []struct {
			Content []struct {
				Text  string
				Style string
			}
		}
	}
	SpecialInput json.RawMessage
}

func (u glkUpdate) result() story.Result {
	var output strings.Builder
	for _, window := range u.Content {
		for _, paragraph := range window.Text {
			for _, span := range paragraph.Content {
				if span.Style != "input" {
					output.WriteString(strings.Map(func(r rune) rune {
						if unicode.IsControl(r) && r != '\n' && r != '\t' {
							return -1
						}
						return r
					}, span.Text))
				}
			}
			output.WriteByte('\n')
		}
	}
	var result story.Result
	for message := strings.TrimSpace(output.String()); message != ""; {
		const maxPostBytes = 1800
		if len(message) <= maxPostBytes {
			result.Lines = append(result.Lines, message)
			break
		}
		cut := strings.LastIndexByte(message[:maxPostBytes], '\n')
		if cut <= 0 {
			cut = maxPostBytes
			for message[cut]&0xc0 == 0x80 {
				cut--
			}
		}
		result.Lines = append(result.Lines, message[:cut])
		message = strings.TrimSpace(message[cut:])
	}
	if len(u.Input) > 0 {
		result.Input = &story.Input{Var: "command", Target: "Start", Text: "Enter a command"}
	} else {
		result.End = true
	}
	return result
}

// Run each turn from the saved command history. A fixed initial seed preserves
// replay for games whose state depends only on input and the interpreter RNG.
func ifTurn(path string, zcode bool, commands []string) (story.Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	program, variable, seed := "glulxe-remglk", "STORY_GLULXE", "--rngseed"
	if zcode {
		program, variable, seed = "bocfel-remglk", "STORY_BOCFEL", "-z"
	}
	if override := os.Getenv(variable); override != "" {
		program = override
	}
	work, err := os.MkdirTemp("", "storyengine-glulx-")
	if err != nil {
		return story.Result{}, err
	}
	defer os.RemoveAll(work)
	cmd := exec.CommandContext(ctx, program, seed, "1", path)
	cmd.Dir = work
	input, err := cmd.StdinPipe()
	if err != nil {
		return story.Result{}, err
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		input.Close()
		return story.Result{}, err
	}
	if err := cmd.Start(); err != nil {
		input.Close()
		output.Close()
		return story.Result{}, err
	}
	defer func() {
		cancel()
		input.Close()
		cmd.Wait()
	}()
	send := json.NewEncoder(input)
	if err := send.Encode(map[string]any{"type": "init", "gen": 0, "metrics": map[string]int{"width": 80, "height": 24}}); err != nil {
		return story.Result{}, err
	}
	receive := json.NewDecoder(io.LimitReader(output, 16<<20))
	for i := 0; ; {
		var update glkUpdate
		if err := receive.Decode(&update); err != nil {
			return story.Result{}, err
		}
		if update.Type != "update" || len(update.SpecialInput) != 0 {
			return story.Result{}, errors.New("unsupported Glk event")
		}
		if len(update.Input) == 0 {
			if i == len(commands) {
				return update.result(), nil
			}
			return story.Result{}, errors.New("game ended during replay")
		}
		request := update.Input[0]
		if request.Type != "line" && request.Type != "char" {
			return story.Result{}, errors.New("unsupported Glk input")
		}
		if i == len(commands) {
			return update.result(), nil
		}
		value := commands[i]
		if request.Type == "char" {
			if strings.EqualFold(value, "enter") {
				value = "return"
			} else {
				for _, key := range value {
					value = string(key)
					break
				}
			}
		}
		if err := send.Encode(map[string]any{"type": request.Type, "gen": update.Gen, "window": request.ID, "value": value}); err != nil {
			return story.Result{}, err
		}
		i++
	}
}
