// SPDX-License-Identifier: MIT
package main

import (
	"reflect"
	"testing"
	"time"
)

func TestVoiceTransport(t *testing.T) {
	const prefix = "Nov 30 17:28:37 speaker user.info voice-agent: "
	const wake = prefix + "[voice_agent.cpp:4441] OnPhraseStart  type: voice"
	const end = prefix + "[voice_engine_impl.cpp:606] PHRASE_RESULT_PENDING => WAITING_FOR_KEYWORD"
	const parser = prefix + "[command_queue_parser.cpp:859] "
	const next = parser + `{  "type": "next_control" }`
	const envelope = prefix + `[phrase_result_getter.cpp:192] {"commands":[{"type":"next_control"}]}`
	for _, tc := range []struct {
		name  string
		owner string
		lines []string
		want  []string
	}{
		{"single skip from two journal records", "v20:3", []string{wake, envelope, next, next}, []string{"next@v20:3"}},
		{"two separate commands", "v20:3", []string{wake, next, end, wake, next}, []string{"next@v20:3", "next@v20:3"}},
		{"pause", "v20:3", []string{wake, parser + `{"type":"pause_control"}`}, []string{"pause@v20:3"}},
		{"stop can resume", "v20:3", []string{wake, parser + `{"type":"stop_control"}`, end, wake, parser + `{"type":"resume_control"}`}, []string{"pause@v20:3", "play@v20:3"}},
		{"previous", "v20:3", []string{wake, parser + `{"type":"previous_control"}`}, []string{"previous@v20:3"}},
		{"no active channel at wake-up", "idle", []string{wake, next}, nil},
		{"no wake-up or phrase already ended", "v20:3", []string{next, wake, end, next}, nil},
		{"volume native only", "v20:3", []string{wake, parser + `{"type": "volume_control", "level": 5}`}, nil},
		{"wrong source or nested/conditional", "v20:3", []string{wake, envelope, parser + `{"title":"next_control"}`, parser + `{"type":"next_control","when":2}`, "syslog other: " + next}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var v voiceTransport
			var actions []string
			now := time.Now()
			for _, line := range tc.lines {
				v.observe(line, now, func(cmd string) string {
					if cmd == "voice-session" {
						return tc.owner
					}
					actions = append(actions, cmd)
					return "failed"
				})
			}
			if !reflect.DeepEqual(actions, tc.want) {
				t.Fatalf("sent %v; want %v", actions, tc.want)
			}
		})
	}
	t.Run("expired", func(t *testing.T) {
		var v voiceTransport
		now := time.Now()
		v.observe(wake, now, func(string) string { return "v20:3" })
		v.observe(next, now.Add(time.Minute), func(cmd string) string { t.Fatalf("sent stale %s", cmd); return "" })
	})
}
