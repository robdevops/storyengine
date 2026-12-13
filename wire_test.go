package main

import (
	"encoding/json"

	"github.com/robdevops/signalbot/addon"
)

// The protocol as the tests, playing the bot, read and write it. The
// server's side is github.com/robdevops/signalbot/addon.
type (
	callContext = addon.Context
	toolResult  = addon.Result
	outboxPage  = addon.Page
	outboxOp    = addon.Op
)

const (
	protocolVersion = addon.Protocol
	vendor          = addon.Vendor
	outboxURI       = addon.OutboxURI
)

// response is the answer to one request: its result or an error.
type response struct {
	ID     json.RawMessage
	Result any
	Error  *rpcError
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type (
	initializeResult struct {
		ProtocolVersion string `json:"protocolVersion"`
		ServerInfo      struct {
			Name string `json:"name"`
		} `json:"serverInfo"`
	}
	readResult struct {
		Contents []struct {
			URI      string `json:"uri"`
			MimeType string `json:"mimeType"`
			Text     string `json:"text"`
		} `json:"contents"`
	}
	uriParams struct {
		URI string `json:"uri"`
	}
)
