package lsp

import (
	"testing"

	"github.com/charmbracelet/x/powernap/pkg/lsp/protocol"
)

func TestApplyIncrementalChangePositionEncoding(t *testing.T) {
	tests := []struct {
		name     string
		encoding OffsetEncoding
		content  string
		start    protocol.Position
		end      protocol.Position
		text     string
		want     string
	}{
		{"ascii", UTF16, "hello world\n", protocol.Position{Line: 0, Character: 6}, protocol.Position{Line: 0, Character: 11}, "there", "hello there\n"},
		{"accented utf-16", UTF16, "héllo wörld\n", protocol.Position{Line: 0, Character: 6}, protocol.Position{Line: 0, Character: 11}, "there", "héllo there\n"},
		{"cjk utf-16", UTF16, "名前 = 1\nx = 2", protocol.Position{Line: 0, Character: 5}, protocol.Position{Line: 0, Character: 6}, "3", "名前 = 3\nx = 2"},
		{"emoji utf-16", UTF16, "// \U0001F680 launch\nrun()", protocol.Position{Line: 0, Character: 6}, protocol.Position{Line: 0, Character: 12}, "start", "// \U0001F680 start\nrun()"},
		{"across lines utf-16", UTF16, "über\nnaïve text", protocol.Position{Line: 0, Character: 1}, protocol.Position{Line: 1, Character: 6}, "-", "ü-text"},
		{"accented utf-8", UTF8, "héllo wörld\n", protocol.Position{Line: 0, Character: 7}, protocol.Position{Line: 0, Character: 13}, "there", "héllo there\n"},
		{"accented utf-32", UTF32, "héllo wörld\n", protocol.Position{Line: 0, Character: 6}, protocol.Position{Line: 0, Character: 11}, "there", "héllo there\n"},
		{"emoji utf-32", UTF32, "// \U0001F680 launch\nrun()", protocol.Position{Line: 0, Character: 5}, protocol.Position{Line: 0, Character: 11}, "start", "// \U0001F680 start\nrun()"},
		{"past end of line utf-8", UTF8, "ab\ncd", protocol.Position{Line: 0, Character: 9}, protocol.Position{Line: 0, Character: 9}, "!", "ab!\ncd"},
		{"across crlf lines", UTF16, "née\r\nfin\r\nend", protocol.Position{Line: 0, Character: 2}, protocol.Position{Line: 1, Character: 1}, "-", "né-in\r\nend"},
		{"crlf line", UTF16, "née\r\nfin", protocol.Position{Line: 0, Character: 3}, protocol.Position{Line: 0, Character: 3}, "s", "nées\r\nfin"},
		{"past end of line clamps", UTF16, "ab\ncd", protocol.Position{Line: 0, Character: 9}, protocol.Position{Line: 0, Character: 9}, "!", "ab!\ncd"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &TextDocumentSyncManager{client: &Client{offsetEncoding: tt.encoding}, syncKind: protocol.Incremental}
			doc := &Document{Content: tt.content}
			rng := protocol.Range{Start: tt.start, End: tt.end}
			err := m.applyIncrementalChange(doc, protocol.TextDocumentContentChangeEvent{
				Value: protocol.TextDocumentContentChangePartial{Range: &rng, Text: tt.text},
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if doc.Content != tt.want {
				t.Errorf("got %q, want %q", doc.Content, tt.want)
			}
		})
	}
}
