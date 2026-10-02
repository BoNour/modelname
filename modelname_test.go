package modelname

import (
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		in                                      string
		vendor, family, version, size, snapshot string
		date                                    string
		tags                                    []string
	}{
		// API IDs
		{in: "claude-3-5-sonnet-20241022", vendor: "anthropic", family: "claude-sonnet", version: "3.5", date: "2024-10-22"},
		{in: "claude-sonnet-4-5", vendor: "anthropic", family: "claude-sonnet", version: "4.5"},
		{in: "claude-opus-4-1-20250805", vendor: "anthropic", family: "claude-opus", version: "4.1", date: "2025-08-05"},
		{in: "anthropic/claude-haiku-4.5", vendor: "anthropic", family: "claude-haiku", version: "4.5"},
		{in: "gpt-4o-2024-08-06", vendor: "openai", family: "gpt", version: "4o", date: "2024-08-06"},
		{in: "gpt-4.1-mini", vendor: "openai", family: "gpt-mini", version: "4.1"},
		{in: "gpt-4-0613", vendor: "openai", family: "gpt", version: "4", snapshot: "0613"},
		{in: "chatgpt-4o-latest", vendor: "openai", family: "chatgpt", version: "4o", tags: []string{"latest"}},
		{in: "o3-mini", vendor: "openai", family: "o3-mini"},
		{in: "gemini-2.0-flash-001", vendor: "google", family: "gemini-flash", version: "2.0", snapshot: "001"},
		{in: "gemini-2.5-pro-exp-03-25", vendor: "google", family: "gemini-pro", version: "2.5", snapshot: "03-25", tags: []string{"exp"}},
		{in: "x-ai/grok-4", vendor: "xai", family: "grok", version: "4"},
		{in: "meta-llama/llama-3.3-70b-instruct:free", vendor: "meta", family: "llama", version: "3.3", size: "70b", tags: []string{"free", "instruct"}},
		{in: "mistral-large-2411", vendor: "mistral", family: "mistral-large", snapshot: "2411"},
		{in: "mistral-7b-instruct-v0.2", vendor: "mistral", family: "mistral", version: "0.2", size: "7b", tags: []string{"instruct"}},
		{in: "deepseek/deepseek-v3.2", vendor: "deepseek", family: "deepseek", version: "3.2"},
		{in: "deepseek-chat-v3-1", vendor: "deepseek", family: "deepseek-chat", version: "3.1"},
		{in: "qwen/qwen3-235b-a22b", vendor: "alibaba", family: "qwen", version: "3", size: "235b-a22b"},
		{in: "moonshotai/kimi-k2", vendor: "moonshot", family: "kimi", version: "k2"},
		{in: "glm-4-6", vendor: "zhipu", family: "glm", version: "4.6"},

		// Display names, from https://whizi.io/models/
		{in: "Claude Opus 4.8", vendor: "anthropic", family: "claude-opus", version: "4.8"},
		{in: "Claude Fable 5", vendor: "anthropic", family: "claude-fable", version: "5"},
		{in: "GPT-5.4 Nano", vendor: "openai", family: "gpt-nano", version: "5.4"},
		{in: "GPT-6.1 Sol", vendor: "openai", family: "gpt-sol", version: "6.1"},
		{in: "GPT Chat Latest", vendor: "openai", family: "gpt-chat", tags: []string{"latest"}},
		{in: "Gemini 3.1 Pro Preview", vendor: "google", family: "gemini-pro", version: "3.1", tags: []string{"preview"}},
		{in: "Gemini 3.5 Flash Lite", vendor: "google", family: "gemini-flash-lite", version: "3.5"},
		{in: "Grok Build 0.1", vendor: "xai", family: "grok-build", version: "0.1"},
		{in: "DeepSeek V4 Pro 0813", vendor: "deepseek", family: "deepseek-pro", version: "4", snapshot: "0813"},
		{in: "DeepSeek V4.1 Flash", vendor: "deepseek", family: "deepseek-flash", version: "4.1"},
		{in: "R1", vendor: "deepseek", family: "r1"},
		{in: "Qwen3.5 Plus 2026-04-20", vendor: "alibaba", family: "qwen-plus", version: "3.5", date: "2026-04-20"},
		{in: "Qwen3.6 35B A3B", vendor: "alibaba", family: "qwen", version: "3.6", size: "35b-a3b"},
		{in: "Qwen3.8 2.4T A95B", vendor: "alibaba", family: "qwen", version: "3.8", size: "2.4t-a95b"},
		{in: "Qwen3 Coder Next", vendor: "alibaba", family: "qwen-coder-next", version: "3"},
		{in: "Kimi K2 0711", vendor: "moonshot", family: "kimi", version: "k2", snapshot: "0711"},
		{in: "Kimi K2.7 Code", vendor: "moonshot", family: "kimi-code", version: "k2.7"},
		{in: "Kimi K2 Thinking", vendor: "moonshot", family: "kimi", version: "k2", tags: []string{"thinking"}},
		{in: "MiniMax M3", vendor: "minimax", family: "minimax", version: "m3"},
		{in: "MiMo-V2.6-Pro-UltraSpeed", vendor: "xiaomi", family: "mimo-pro-ultraspeed", version: "2.6"},
		{in: "Mistral Large 3 2512", vendor: "mistral", family: "mistral-large", version: "3", snapshot: "2512"},
		{in: "Codestral 2508", vendor: "mistral", family: "codestral", snapshot: "2508"},
		{in: "Llama 3.3 70B Instruct", vendor: "meta", family: "llama", version: "3.3", size: "70b", tags: []string{"instruct"}},
		{in: "Llama 4 Maverick", vendor: "meta", family: "llama-maverick", version: "4"},
		{in: "Granite 4.2 8B", vendor: "ibm", family: "granite", version: "4.2", size: "8b"},
		{in: "Nemotron 3 Ultra", vendor: "nvidia", family: "nemotron-ultra", version: "3"},
		{in: "Command A+", vendor: "cohere", family: "command-a+"},
		{in: "Hy4 preview", vendor: "tencent", family: "hy", version: "4", tags: []string{"preview"}},
		{in: "Ring-2.6-1T", vendor: "inclusionai", family: "ring", version: "2.6", size: "1t"},
		{in: "KAT-Coder-Pro V2.5", family: "kat-coder-pro", version: "2.5"},
		{in: "Nova Pro 1.0", vendor: "amazon", family: "nova-pro", version: "1.0"},
		{in: "Phi 4", vendor: "microsoft", family: "phi", version: "4"},
		{in: "Solar Pro 4", vendor: "upstage", family: "solar-pro", version: "4"},
		{in: "Perceptron Mk1", family: "perceptron", version: "mk1"},
		{in: "Inkling Small", family: "inkling-small"},
	}

	for _, tt := range tests {
		m := Parse(tt.in)
		date := ""
		if !m.Date.IsZero() {
			date = m.Date.Format("2006-01-02")
		}
		tags := slices.Sorted(slices.Values(m.Tags))
		if m.Vendor != tt.vendor || m.Family != tt.family || m.Version != tt.version ||
			m.Size != tt.size || m.Snapshot != tt.snapshot || date != tt.date ||
			!slices.Equal(tags, tt.tags) {
			t.Errorf("Parse(%q)\n got vendor=%q family=%q version=%q size=%q snapshot=%q date=%q tags=%v\nwant vendor=%q family=%q version=%q size=%q snapshot=%q date=%q tags=%v",
				tt.in, m.Vendor, m.Family, m.Version, m.Size, m.Snapshot, date, tags,
				tt.vendor, tt.family, tt.version, tt.size, tt.snapshot, tt.date, tt.tags)
		}
	}
}

func TestSameFamilyAcrossNamingStyles(t *testing.T) {
	a := Parse("claude-3-5-sonnet-20241022")
	b := Parse("Claude Sonnet 4.5")
	if a.Family != b.Family {
		t.Fatalf("families differ: %q vs %q", a.Family, b.Family)
	}
	if Compare(a, b) >= 0 {
		t.Errorf("expected 3.5 to be older than 4.5")
	}
}

func TestCompare(t *testing.T) {
	older := []string{
		"gemini-2.5-flash", "gemini-3.9-flash", "kimi-k2-0711", "kimi-k2-0905",
		"claude-opus-4-1-20250805", "claude-3-5-sonnet-20240620",
	}
	newer := []string{
		"gemini-3.10-flash", "gemini-3.10-flash", "kimi-k2.7-code", "kimi-k3",
		"claude-opus-4-1-20250901", "claude-3-5-sonnet-20241022",
	}
	for i := range older {
		a, b := Parse(older[i]), Parse(newer[i])
		if Compare(a, b) != -1 || Compare(b, a) != 1 {
			t.Errorf("want %s < %s", older[i], newer[i])
		}
	}
	if Compare(Parse("gpt-5"), Parse("GPT-5")) != 0 {
		t.Error("same model in different case should compare equal")
	}
}

func TestLatest(t *testing.T) {
	ids := []string{
		"gpt-4o", "claude-sonnet-4-5", "claude-3-7-sonnet-20250219",
		"claude-sonnet-4-6", "claude-opus-5", "gemini-2.5-flash",
	}
	got, ok := Latest(ids, "claude-sonnet")
	if !ok || got != "claude-sonnet-4-6" {
		t.Errorf("Latest = %q, %v", got, ok)
	}
	if _, ok := Latest(ids, "llama"); ok {
		t.Error("found a llama that isn't there")
	}
}
