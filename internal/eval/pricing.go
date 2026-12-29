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

package eval

import "github.com/cwest/gemini-search-mcp/internal/search"

// modelPrice is the per-million-token price of a model, in USD.
type modelPrice struct {
	InPerM  float64 // USD per 1M input tokens
	OutPerM float64 // USD per 1M output tokens
}

// pricing holds Gemini list prices, in USD per 1M tokens. Values are the Vertex
// AI Standard-tier, Global-region rate card; they may drift from the live rate
// card, so update as needed. Unknown models are treated as $0 by CostUSD (see
// the caveat there).
var pricing = map[string]modelPrice{
	// Original committed-run models (captured 2026-07-22). gemini-3.5-flash
	// Global text output is $9.00/1M; gemini-3.1-pro-preview Global input is
	// $2.00/1M (the 2.5 Pro rate was $1.25).
	"gemini-3.1-pro-preview": {InPerM: 2.00, OutPerM: 12.00},
	"gemini-3.5-flash":       {InPerM: 1.50, OutPerM: 9.00},
	// 2026-07 default-model-sweep candidate set; unchanged on the 2026-12-28
	// rate card. gemini-3.6-flash is the standard rate that applies from
	// 2027-01-01 (the introductory $0.75/$3.75 ends 2026-12-31).
	"gemini-3.1-flash-lite": {InPerM: 0.25, OutPerM: 1.50},
	"gemini-3.6-flash":      {InPerM: 1.50, OutPerM: 7.50},
	"gemini-3.5-flash-lite": {InPerM: 0.30, OutPerM: 2.50},
	// 2026-12 re-sweep lineup, read 2026-12-28. gemini-3.8-flash is likewise
	// the post-2026-12-31 standard rate.
	"gemini-3.8-flash":  {InPerM: 1.50, OutPerM: 7.50},
	"gemini-helium":     {InPerM: 1.50, OutPerM: 7.50},
	"gemini-4-hydrogen": {InPerM: 1.50, OutPerM: 7.50},
	"gemini-4-neon":     {InPerM: 3.00, OutPerM: 15.00},
	"gemini-4-carbon":   {InPerM: 4.00, OutPerM: 20.00},
}

// groundingPerQueryUSD is the Gemini 3+ Grounding with Google Search charge:
// $14 per 1,000 grounding queries beyond the 5,000/month free allowance
// (Vertex AI pricing page, read 2026-12-28). Gemini 3 and later bill each
// search query the model runs, not each prompt, so a model that fans one prompt
// out into three searches pays three times.
const groundingPerQueryUSD = 14.0 / 1000

// GroundingCostUSD returns the grounding charge for one call that ran queries
// Google searches, at the paid (post-free-tier) rate. The reported search
// queries are a lower bound on billed queries: Google notes the billed count
// can be higher than webSearchQueries.
func GroundingCostUSD(queries int) float64 {
	return float64(queries) * groundingPerQueryUSD
}

// CostUSD returns the token cost of one grounded call given its token usage.
// Thought tokens are billed at the output rate. An unknown model or nil usage
// yields 0 — callers reporting cost should note that 0 may mean "unpriced".
// The per-query grounding charge is separate; see GroundingCostUSD.
func CostUSD(model string, u *search.Usage) float64 {
	if u == nil {
		return 0
	}
	p, ok := pricing[model]
	if !ok {
		return 0
	}
	in := float64(u.InputTokens) / 1_000_000 * p.InPerM
	out := float64(u.OutputTokens+u.ThoughtTokens) / 1_000_000 * p.OutPerM
	return in + out
}
