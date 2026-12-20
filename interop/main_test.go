package main

import (
	"fmt"
	"testing"
)

func TestLegacyInitializeProfiles(t *testing.T) {
	for _, impl := range []implementation{{name: "FacetSieve"}, {name: "facetsieve", node: true}} {
		var want any
		for _, s := range script(impl, legacy, "1") {
			if s.method == "initialize" {
				want = s.want
			}
		}
		for _, tc := range []struct {
			extra string
			pass  bool
		}{
			{"", true},
			{`,"extensions":{"io.modelcontextprotocol/ui":{}}`, !impl.node},
			{`,"extensions":{"io.modelcontextprotocol/ui":{"extra":true}}`, false},
			{`,"extensions":{"io.modelcontextprotocol/ui":null}`, false},
			{`,"extensions":{"io.modelcontextprotocol/ui":{},"other":{}}`, false},
			{`,"extensions":{"io.modelcontextprotocol/ui":{}},"resources":{}`, false},
			{`,"extensions":{},"extensions":{"io.modelcontextprotocol/ui":{}}`, false},
		} {
			frame := fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"result":{"protocolVersion":"2025-11-25","serverInfo":{"name":%q,"version":"1"},"capabilities":{"tools":{"listChanged":true}%s}}}`, impl.name, tc.extra)
			if matches([]byte(frame), 2, want) != tc.pass {
				t.Errorf("%s legacy initialization with %q: expected match=%t", impl.name, tc.extra, tc.pass)
			}
		}
	}
}

func TestStrictReply(t *testing.T) {
	want := object{"ok": true}
	cases := []struct {
		frame string
		pass  bool
	}{
		{`{"jsonrpc":"2.0","id":7,"result":{"ok":true}}`, true},
		{`{"jsonrpc":"2.0","id":8,"result":{"ok":true}}`, false},
		{`{"jsonrpc":"2.0","id":7,"result":{"ok":false,"\u006fk":true}}`, false},
		{`{"jsonrpc":"2.0","id":7,"result":{"ok":true,"extra":true}}`, false},
		{`{"jsonrpc":"2.0","id":7,"result":{"ok":true},"extra":null}`, false},
		{`{"jsonrpc":"2.0","id":7,"result":{"ok":true}}{}`, false},
	}
	for i, tc := range cases {
		if matches([]byte(tc.frame), 7, want) != tc.pass {
			t.Fatalf("case %d", i)
		}
	}
}

func TestProtocolErrors(t *testing.T) {
	for i, frame := range []string{
		`{"jsonrpc":"2.0","id":1,"error":{"code":-32602,"message":"Unknown tool"}}`,
		`{"jsonrpc":"2.0","id":1,"error":{"code":-32602,"message":"CREDENTIAL_SENTINEL"}}`,
		`{"jsonrpc":"2.0","id":1,"error":{"code":-32602,"message":"Unknown tool","data":"INPUT_\u0053ENTINEL"}}`,
		`{"jsonrpc":"2.0","id":1,"error":{"code":-32600,"message":"Unknown tool"}}`,
	} {
		if matches([]byte(frame), 1, -32602) != (i == 0) {
			t.Fatalf("case %d", i)
		}
	}
}
