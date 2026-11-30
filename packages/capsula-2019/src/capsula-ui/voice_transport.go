// SPDX-License-Identifier: MIT
package main

import (
	"encoding/json"
	"strings"
	"time"
)

// One parsed transport action per local wake-up. A newly started log follower
// has no pending phrase (logread -f does not replay the syslog ring).
type voiceTransport struct {
	owner   string
	expires time.Time
}

func (v *voiceTransport) observe(line string, now time.Time, control func(string) string) {
	prefix, message, ok := strings.Cut(line, ": ")
	if !ok || !strings.HasSuffix(prefix, " voice-agent") {
		return
	}
	source, body, ok := strings.Cut(message, "] ")
	if !ok {
		return
	}
	file, _, ok := strings.Cut(source, ":")
	if !ok {
		return
	}
	switch file {
	case "[voice_agent.cpp":
		if field, _, _ := strings.Cut(body, " "); field == "OnPhraseStart" {
			v.owner = control("voice-session")
			v.expires = now.Add(20 * time.Second)
		}
	case "[voice_engine_impl.cpp":
		if strings.Contains(body, "=> WAITING_FOR_KEYWORD") {
			v.owner = ""
		}
	case "[command_queue_parser.cpp":
		if !strings.HasPrefix(v.owner, "v") || !now.Before(v.expires) {
			return
		}
		// Ignore result envelopes, targets/conditions, and unrelated actions;
		// only the parser's standalone, unconditional media directive counts.
		var fields map[string]json.RawMessage
		if json.Unmarshal([]byte(body), &fields) != nil || len(fields) != 1 {
			return
		}
		var kind string
		if json.Unmarshal(fields["type"], &kind) != nil {
			return
		}
		var action string
		switch kind {
		case "pause_control", "stop_control":
			action = "pause"
		case "resume_control":
			action = "play"
		case "next_control":
			action = "next"
		case "previous_control":
			action = "previous"
		default:
			return // volume already follows stereoctl
		}
		owner := v.owner
		v.owner = "" // never retry an ambiguous send or skip twice
		control(action + "@" + owner)
	}
}
