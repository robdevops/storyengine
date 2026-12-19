package main

import (
	"fmt"
	"strings"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

func splitPictureRequest(line string) (key, rest string) {
	if tail, ok := strings.CutPrefix(line, pictureRequestMark); ok {
		if key, rest, ok := strings.Cut(tail, pictureRequestMark); ok {
			return key, rest
		}
	}
	return "", line
}

// hasQueuedPictureDecision reports whether the next offer belongs to an
// already posted button prompt. Its preceding dialogue should go out
// immediately so the player can use those buttons.
func (p *play) hasQueuedPictureDecision() bool {
	if len(p.PictureNotices) == 0 {
		return false
	}
	for _, line := range p.Lines {
		if offer, ok := strings.CutPrefix(line, pictureOfferMark); ok {
			key, _ := splitPictureRequest(strings.TrimPrefix(offer, pictureDecisionMark))
			return p.PictureNotices[key].Post != ""
		}
	}
	return false
}

func pictureNoticeData(run, number, choice int) string {
	return fmt.Sprintf("picture.%d.%d.%d", run, number, choice)
}

// pictureNoticeLocked posts the controls immediately. The later offer
// reuses this post when the story is ready to wait for the decision.
func (s *server) pictureNoticeLocked(chat string, p *play, key, prompt string) {
	if prompt == "" {
		prompt = statusLine(story.IncomingPicturePrompt)
	}
	op := addon.Op{Op: "post", Chat: chat, Text: prompt}
	if !p.Buttons {
		s.postLocked(p, op)
		return
	}
	p.PictureSerial++
	n := p.PictureSerial
	op.OnPress = pressTool
	op.Buttons = [][]addon.Button{
		{{Label: "Accept", Style: addon.ButtonSuccess, Data: pictureNoticeData(p.Run, n, 1)}},
		{{Label: "Decline", Style: addon.ButtonDanger, Data: pictureNoticeData(p.Run, n, 2)}},
	}
	if p.PictureNotices == nil {
		p.PictureNotices = map[string]pictureNotice{}
	}
	p.PictureNotices[key] = pictureNotice{Number: n, Post: s.postLocked(p, op), Prompt: prompt}
}

func pictureButtonStyle(choice int) addon.ButtonStyle {
	if choice == 1 {
		return addon.ButtonSuccess
	}
	return addon.ButtonDanger
}

func (s *server) pictureNoticePress(c *addon.Context, data string) addon.Result {
	var run, number, choice int
	if n, err := fmt.Sscanf(data, "picture.%d.%d.%d", &run, &number, &choice); err != nil || n != 3 ||
		data != pictureNoticeData(run, number, choice) || choice < 1 || choice > 2 {
		return addon.Text("That button is out of date.")
	}
	s.mu.Lock()
	ch := s.chats[c.Chat]
	why := "That request has passed."
	if ch != nil && ch.Play != nil && ch.Play.Run == run {
		p := ch.Play
		for key, notice := range p.PictureNotices {
			if notice.Number != number {
				continue
			}
			if p.Open && p.PictureOffer != nil && p.PictureOffer.Notice == key {
				_, why = s.chooseLocked(c, p.Step, choice, true)
			} else {
				why = "Wait for the story to finish this line."
			}
			break
		}
	}
	watch := s.watchLocked(c.Chat)
	s.mu.Unlock()
	if why != "" {
		return addon.Text(why)
	}
	s.save()
	return s.renew(watch, addon.Result{})
}
