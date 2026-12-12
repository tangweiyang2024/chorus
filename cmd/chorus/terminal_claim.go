// This file supplies the terminal identity on local Chorus requests.
package main

import (
	"net/http"
	"os"

	"github.com/goadesign/chorus/chorus"
)

// terminalClaimTransport adds a terminal claim only to the request that
// actually reaches a loopback server. The client never copies the claim to a
// redirect because the original request's headers remain unmodified.
type terminalClaimTransport struct {
	// next sends the request after the terminal claim is applied.
	next http.RoundTripper
	// watchInstance identifies this watch invocation across proxy reconnects.
	watchInstance string
}

// terminalIDEnv is set by Herdr to the address of the program's terminal.
const terminalIDEnv = "HC_TERMINAL_ID"

// RoundTrip forwards the request with this program's Herdr terminal address
// when the server is local and the program runs in a Herdr terminal.
func (t terminalClaimTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	hasTerminal := os.Getenv(terminalIDEnv) != "" && chorus.IsLoopbackHost(req.URL.Host)
	if hasTerminal || t.watchInstance != "" {
		req = req.Clone(req.Context())
		if hasTerminal {
			req.Header.Set(chorus.TerminalHeader, os.Getenv(terminalIDEnv))
		}
		if t.watchInstance != "" {
			req.Header.Set(chorus.WatchInstanceHeader, t.watchInstance)
		}
	}
	return t.next.RoundTrip(req)
}
