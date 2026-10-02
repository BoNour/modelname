// Package modelname parses AI model IDs and display names into parts you
// can compare.
//
// Every lab names things a little differently. Anthropic used to write
// claude-3-5-sonnet and now writes claude-sonnet-4-5. OpenAI uses dots,
// OpenRouter puts the vendor in front, Mistral and DeepSeek tack a date
// code on the end. Parse reads all of those and gives back the same
// shape, so "claude-3-5-sonnet-20241022" and "Claude Sonnet 4.5" both
// land in the claude-sonnet family.
//
//	m := modelname.Parse("anthropic/claude-sonnet-4-5")
//	m.Vendor  // "anthropic"
//	m.Family  // "claude-sonnet"
//	m.Version // "4.5"
//
// It's heuristic, not a registry. Most of the test cases are names listed
// at https://whizi.io/models/, which is a handy place to see what's out
// there right now.
package modelname

import (
	"strings"
	"time"
)

// Model is a parsed model name. Fields that weren't in the name are empty.
type Model struct {
	ID       string    // the input, unchanged
	Vendor   string    // "anthropic", "openai", ... or "" if unknown
	Family   string    // name words joined with "-", e.g. "gemini-flash-lite"
	Version  string    // "4.5", "4o", "k2.7"
	Size     string    // parameter count if given: "70b", "35b-a3b"
	Date     time.Time // only set for full dates like 20241022
	Snapshot string    // short date codes like "0731" or "2512"
	Tags     []string  // "preview", "latest", "thinking", ...
}

var tagWords = map[string]bool{
	"preview": true, "latest": true, "exp": true, "experimental": true,
	"instruct": true, "thinking": true, "beta": true, "free": true,
}

// Parse splits a model ID or display name into its parts. It never fails;
// anything it doesn't recognise ends up in Family.
func Parse(id string) Model {
	m := Model{ID: id}
	s := strings.ToLower(strings.TrimSpace(id))

	// OpenRouter style suffixes, e.g. ":free" or ":thinking".
	if i := strings.IndexByte(s, ':'); i >= 0 {
		for _, t := range strings.Split(s[i+1:], ":") {
			if t != "" {
				m.Tags = append(m.Tags, t)
			}
		}
		s = s[:i]
	}

	prefix := ""
	if i := strings.LastIndexByte(s, '/'); i >= 0 {
		prefix, s = s[:i], s[i+1:]
	}

	toks := tokenize(s)
	var words []string
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		switch {
		case i+2 < len(toks) && isYear(t) && isDigits(toks[i+1], 2) && isDigits(toks[i+2], 2):
			if d, err := time.Parse("20060102", t+toks[i+1]+toks[i+2]); err == nil {
				m.Date = d
				i += 2
				continue
			}
			m.Snapshot = t
		case isDigits(t, 8):
			if d, err := time.Parse("20060102", t); err == nil {
				m.Date = d
			} else {
				m.Snapshot = t
			}
		case isSize(t):
			m.Size = t
			if i+1 < len(toks) && isActive(toks[i+1]) {
				m.Size += "-" + toks[i+1]
				i++
			}
		case tagWords[t]:
			m.Tags = append(m.Tags, t)
		case m.Version == "" && startsWithDigit(t) && !isLongNumber(t):
			m.Version = t
			i = absorb(&m, toks, i)
		case m.Version == "" && i == 0 && splitGlued(t) != "":
			// qwen3.5, hy3
			v := splitGlued(t)
			words = append(words, t[:len(t)-len(v)])
			m.Version = v
			i = absorb(&m, toks, i)
		case m.Version == "" && i > 0 && isLetterVersion(t):
			// v3.2, k2, m2, mk1
			m.Version = t
			if t[0] == 'v' && startsWithDigit(t[1:]) {
				m.Version = t[1:]
			}
			i = absorb(&m, toks, i)
		case isLongNumber(t):
			m.Snapshot = t
		case m.Version != "" && isDigits(t, 1, 2):
			// stray numbers after the name, like the 03-25 in gemini-2.5-pro-exp-03-25
			if m.Snapshot != "" {
				m.Snapshot += "-"
			}
			m.Snapshot += t
		default:
			words = append(words, t)
		}
	}

	m.Family = strings.Join(words, "-")
	m.Vendor = vendorFor(prefix, words)
	return m
}

// absorb joins dash-separated version parts, so claude-opus-4-1 reads as 4.1.
func absorb(m *Model, toks []string, i int) int {
	for i+1 < len(toks) && isDigits(toks[i+1], 1, 2) {
		m.Version += "." + toks[i+1]
		i++
	}
	return i
}

func tokenize(s string) []string {
	f := strings.FieldsFunc(s, func(r rune) bool {
		return r == '-' || r == '_' || r == ' ' || r == '(' || r == ')'
	})
	out := f[:0]
	for _, t := range f {
		t = strings.Trim(t, ".,")
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

// isDigits reports whether t is all digits and has one of the given lengths.
func isDigits(t string, lengths ...int) bool {
	if t == "" {
		return false
	}
	for _, r := range t {
		if r < '0' || r > '9' {
			return false
		}
	}
	for _, n := range lengths {
		if len(t) == n {
			return true
		}
	}
	return false
}

func isYear(t string) bool { return isDigits(t, 4) && strings.HasPrefix(t, "20") }

// Three or more plain digits is a date code, not a version.
func isLongNumber(t string) bool { return isDigits(t, 3, 4, 5, 6, 7) }

func startsWithDigit(t string) bool { return t != "" && t[0] >= '0' && t[0] <= '9' }

// isSize matches parameter counts: 8b, 70b, 2.4t, 135m.
func isSize(t string) bool {
	n := len(t)
	if n < 2 || !strings.ContainsRune("bmt", rune(t[n-1])) {
		return false
	}
	return isNumber(t[:n-1])
}

// isActive matches the active-parameter half of a MoE size, like a3b.
func isActive(t string) bool {
	return len(t) > 2 && t[0] == 'a' && t[len(t)-1] == 'b' && isNumber(t[1:len(t)-1])
}

func isNumber(t string) bool {
	if t == "" || t[0] == '.' || t[len(t)-1] == '.' {
		return false
	}
	dots := 0
	for _, r := range t {
		switch {
		case r == '.':
			dots++
		case r < '0' || r > '9':
			return false
		}
	}
	return dots <= 1
}

// splitGlued returns the trailing version of a name like qwen3.5 or hy3.
// Single letters are left alone so o3 and r1 stay names.
func splitGlued(t string) string {
	i := strings.IndexAny(t, "0123456789")
	if i < 2 || !isVersionish(t[i:]) {
		return ""
	}
	for _, r := range t[:i] {
		if r < 'a' || r > 'z' {
			return ""
		}
	}
	return t[i:]
}

// isLetterVersion matches v2.5, k2, m2, n2, mk1.
func isLetterVersion(t string) bool {
	i := strings.IndexAny(t, "0123456789")
	if i < 1 || i > 2 {
		return false
	}
	for _, r := range t[:i] {
		if r < 'a' || r > 'z' {
			return false
		}
	}
	return isVersionish(t[i:])
}

func isVersionish(t string) bool {
	if !isNumber(strings.ReplaceAll(t, ".", "")) {
		return false
	}
	return t[len(t)-1] != '.'
}
