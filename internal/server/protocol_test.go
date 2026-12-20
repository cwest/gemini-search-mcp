// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package server

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// connect wires a client to a fresh server over in-memory transports,
// requesting the given protocol version.
func connect(t *testing.T, protocolVersion string) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	clientT, serverT := mcp.NewInMemoryTransports()
	if _, err := New(stubSearcher{}).Connect(ctx, serverT, nil); err != nil {
		t.Fatalf("server connect: %v", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	sess, err := client.Connect(ctx, clientT, &mcp.ClientSessionOptions{ProtocolVersion: protocolVersion})
	if err != nil {
		t.Fatalf("client connect (%s): %v", protocolVersion, err)
	}
	t.Cleanup(func() { _ = sess.Close() })
	return sess
}

func assertCapabilities(t *testing.T, caps *mcp.ServerCapabilities) {
	t.Helper()
	if caps == nil {
		t.Fatal("capabilities missing")
	}
	// Check the wire form: it is what clients see, and it avoids reading
	// the deprecated Logging field.
	raw, err := json.Marshal(caps)
	if err != nil {
		t.Fatalf("marshal capabilities: %v", err)
	}
	var wire map[string]json.RawMessage
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatalf("unmarshal capabilities: %v", err)
	}
	if v, ok := wire["logging"]; ok {
		t.Errorf("logging capability advertised: %s", v)
	}
	if caps.Tools == nil {
		t.Fatal("tools capability missing")
	}
	if caps.Tools.ListChanged {
		t.Error("tools.listChanged advertised for a static tool list")
	}
}

func assertWebSearchTool(t *testing.T, res *mcp.ListToolsResult) {
	t.Helper()
	i := slices.IndexFunc(res.Tools, func(tool *mcp.Tool) bool { return tool.Name == "web_search" })
	if i < 0 {
		t.Fatal("web_search not listed")
	}
	a := res.Tools[i].Annotations
	if a == nil {
		t.Fatal("web_search has no annotations")
	}
	if a.Title != "Web search" {
		t.Errorf("title = %q, want %q", a.Title, "Web search")
	}
	if !a.ReadOnlyHint {
		t.Error("readOnlyHint = false, want true")
	}
	if a.OpenWorldHint == nil || !*a.OpenWorldHint {
		t.Errorf("openWorldHint = %v, want true", a.OpenWorldHint)
	}
	if a.DestructiveHint == nil || *a.DestructiveHint {
		t.Errorf("destructiveHint = %v, want false", a.DestructiveHint)
	}
	if a.IdempotentHint {
		t.Error("idempotentHint = true, want false")
	}
}

func TestDiscover20260728(t *testing.T) {
	ctx := context.Background()
	sess := connect(t, "2026-07-28")

	disc, err := sess.Discover(ctx, nil)
	if err != nil {
		t.Fatalf("server/discover: %v", err)
	}
	if !slices.Contains(disc.SupportedVersions, "2026-07-28") {
		t.Errorf("supportedVersions %v lacks 2026-07-28", disc.SupportedVersions)
	}
	if !slices.Contains(disc.SupportedVersions, "2024-11-05") {
		t.Errorf("supportedVersions %v lacks 2024-11-05", disc.SupportedVersions)
	}
	assertCapabilities(t, disc.Capabilities)
	if disc.TTLMs <= 0 {
		t.Errorf("server/discover ttlMs = %d, want > 0", disc.TTLMs)
	}
	if disc.CacheScope != "public" {
		t.Errorf("server/discover cacheScope = %q, want public", disc.CacheScope)
	}

	tools, err := sess.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	if tools.TTLMs <= 0 {
		t.Errorf("tools/list ttlMs = %d, want > 0", tools.TTLMs)
	}
	if tools.CacheScope != "public" {
		t.Errorf("tools/list cacheScope = %q, want public", tools.CacheScope)
	}
	assertWebSearchTool(t, tools)
}

func TestLegacyInitialize20251125(t *testing.T) {
	ctx := context.Background()
	sess := connect(t, "2025-11-25")

	init := sess.InitializeResult()
	if init == nil {
		t.Fatal("no initialize result on a legacy session")
	}
	if init.ProtocolVersion != "2025-11-25" {
		t.Errorf("negotiated %q, want 2025-11-25", init.ProtocolVersion)
	}
	assertCapabilities(t, init.Capabilities)

	tools, err := sess.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	assertWebSearchTool(t, tools)

	res, err := sess.CallTool(ctx, &mcp.CallToolParams{
		Name:      "web_search",
		Arguments: map[string]any{"query": "hello"},
	})
	if err != nil {
		t.Fatalf("tools/call: %v", err)
	}
	if res.IsError {
		t.Fatal("tool returned error result")
	}
}
