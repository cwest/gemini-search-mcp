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
	"strings"

	"google.golang.org/genai"
)

// minimalLevelModels are level-only models that accept THINKING_LEVEL_MINIMAL.
// Verified against Vertex AI generateContent + google_search on 2026-12-28:
// gemini-helium and gemini-4-hydrogen return 200 with zero thought tokens at
// MINIMAL; gemini-4-neon returns 400 "Thinking level is unsupported:
// THINKING_LEVEL_MINIMAL", so it (and carbon) fall back to LOW.
var minimalLevelModels = map[string]bool{
	"gemini-helium":     true,
	"gemini-4-hydrogen": true,
}

// usesThinkingLevel reports whether model rejects ThinkingBudget and only
// accepts a thinking level. The Gemini 4 family and gemini-helium return HTTP
// 400 "Thinking budget is not supported for this model" for any budget.
func usesThinkingLevel(model string) bool {
	return strings.HasPrefix(model, "gemini-4-") || model == "gemini-helium"
}

// thinkingConfig returns the request's thinking setting: as close to off as the
// model allows. Grounded search runs thinking-off for latency and cost, so
// budget-capable models get ThinkingBudget=0 and level-only models get the
// lowest level they accept.
func thinkingConfig(model string) *genai.ThinkingConfig {
	if !usesThinkingLevel(model) {
		zero := int32(0)
		return &genai.ThinkingConfig{ThinkingBudget: &zero}
	}
	if minimalLevelModels[model] {
		return &genai.ThinkingConfig{ThinkingLevel: genai.ThinkingLevelMinimal}
	}
	return &genai.ThinkingConfig{ThinkingLevel: genai.ThinkingLevelLow}
}
