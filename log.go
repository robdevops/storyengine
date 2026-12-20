package main

import (
	"fmt"
	"log"

	"github.com/robdevops/signalbot/addon"
)

// engineLogger sends operational messages only to signalbot. Tests may
// capture the messages instead of writing to the MCP wire.
type engineLogger struct {
	srv     *addon.Server
	capture *log.Logger
}

func (l engineLogger) Print(v ...any)            { l.Log("info", fmt.Sprint(v...)) }
func (l engineLogger) Printf(f string, v ...any) { l.Log("info", fmt.Sprintf(f, v...)) }

func (l engineLogger) Log(level, text string) {
	if l.capture != nil {
		l.capture.Print(text)
	}
	if l.srv != nil {
		l.srv.Log(level, text)
	}
}
