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

package search

import (
	"context"
	"testing"

	"github.com/cenkalti/backoff/v5"
	"google.golang.org/genai"

	"github.com/cwest/gemini-search-mcp/internal/config"
)

// TestThinkingConfigForModel pins the per-model "thinking as close to off as the
// model allows" setting. Gemini 3.x and older accept ThinkingBudget=0; the
// Gemini 4 family (and gemini-helium) reject a budget with HTTP 400 and only
// accept a thinking level, so they get the lowest level each one accepts.
func TestThinkingConfigForModel(t *testing.T) {
	cases := []struct {
		model      string
		wantBudget bool // true => ThinkingBudget=0, no level
		wantLevel  genai.ThinkingLevel
	}{
		{"gemini-3.1-flash-lite", true, ""},
		{"gemini-3.5-flash-lite", true, ""},
		{"gemini-3.6-flash", true, ""},
		{"gemini-3.8-flash", true, ""},
		{"gemini-3.1-pro-preview", true, ""},
		{"gemini-2.5-flash", true, ""},
		{"gemini-helium", false, genai.ThinkingLevelMinimal},
		{"gemini-4-hydrogen", false, genai.ThinkingLevelMinimal},
		{"gemini-4-neon", false, genai.ThinkingLevelLow},
		{"gemini-4-carbon", false, genai.ThinkingLevelLow},
	}
	for _, c := range cases {
		t.Run(c.model, func(t *testing.T) {
			got := thinkingConfig(c.model)
			if got == nil {
				t.Fatal("thinkingConfig returned nil")
			}
			if c.wantBudget {
				if got.ThinkingBudget == nil || *got.ThinkingBudget != 0 {
					t.Errorf("ThinkingBudget = %v, want pointer to 0", got.ThinkingBudget)
				}
				if got.ThinkingLevel != "" {
					t.Errorf("ThinkingLevel = %q, want empty (a budget model must not also set a level)", got.ThinkingLevel)
				}
				return
			}
			if got.ThinkingBudget != nil {
				t.Errorf("ThinkingBudget = %d, want nil (this model rejects a budget with HTTP 400)", *got.ThinkingBudget)
			}
			if got.ThinkingLevel != c.wantLevel {
				t.Errorf("ThinkingLevel = %q, want %q", got.ThinkingLevel, c.wantLevel)
			}
		})
	}
}

// TestSearchSendsModelThinkingConfig verifies Search wires the per-model
// thinking config into the request, not a hard-coded budget.
func TestSearchSendsModelThinkingConfig(t *testing.T) {
	var got genai.GenerateContentConfig
	c := &Client{
		model:         "gemini-helium",
		groundingMode: config.GroundingGoogleSearch,
		generate: func(ctx context.Context, model string, contents []*genai.Content, cfg *genai.GenerateContentConfig) (*genai.GenerateContentResponse, error) {
			got = *cfg
			return okResponse(), nil
		},
		newBackOff: func() backoff.BackOff { return &backoff.ZeroBackOff{} },
		maxTries:   1,
	}
	if _, err := c.Search(context.Background(), "q"); err != nil {
		t.Fatalf("Search: %v", err)
	}
	if got.ThinkingConfig == nil {
		t.Fatal("ThinkingConfig not set")
	}
	if got.ThinkingConfig.ThinkingBudget != nil {
		t.Errorf("ThinkingBudget = %d, want nil for gemini-helium", *got.ThinkingConfig.ThinkingBudget)
	}
	if got.ThinkingConfig.ThinkingLevel != genai.ThinkingLevelMinimal {
		t.Errorf("ThinkingLevel = %q, want MINIMAL", got.ThinkingConfig.ThinkingLevel)
	}
}
