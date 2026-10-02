package modelname

// Compare orders two models from the same family, oldest first. It returns
// -1 if a is older, 1 if a is newer and 0 if it can't tell them apart.
//
// Version wins, then the full date, then the short date code. Comparing
// across families works but doesn't mean much: gpt-5 vs claude-sonnet-4.5
// just compares 5 with 4.5.
func Compare(a, b Model) int {
	if c := natural(a.Version, b.Version); c != 0 {
		return c
	}
	if c := a.Date.Compare(b.Date); c != 0 {
		return c
	}
	return natural(a.Snapshot, b.Snapshot)
}

// Latest returns the newest ID in ids whose family matches. Handy for
// picking a default out of a provider's /models list.
func Latest(ids []string, family string) (string, bool) {
	var best Model
	found := false
	for _, id := range ids {
		m := Parse(id)
		if m.Family != family {
			continue
		}
		if !found || Compare(m, best) > 0 {
			best, found = m, true
		}
	}
	return best.ID, found
}

// natural compares strings with runs of digits compared as numbers,
// so "3.10" sorts after "3.9" and "k3" after "k2.7".
func natural(a, b string) int {
	for a != "" && b != "" {
		ra, ta := chunk(a)
		rb, tb := chunk(b)
		if c := compareChunk(ra, rb); c != 0 {
			return c
		}
		a, b = ta, tb
	}
	switch {
	case a == b:
		return 0
	case a == "":
		return -1
	default:
		return 1
	}
}

func chunk(s string) (string, string) {
	digit := isDigitByte(s[0])
	i := 1
	for i < len(s) && isDigitByte(s[i]) == digit {
		i++
	}
	return s[:i], s[i:]
}

func compareChunk(a, b string) int {
	if isDigitByte(a[0]) && isDigitByte(b[0]) {
		a, b = trimZeros(a), trimZeros(b)
		if len(a) != len(b) {
			if len(a) < len(b) {
				return -1
			}
			return 1
		}
	}
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func trimZeros(s string) string {
	for len(s) > 1 && s[0] == '0' {
		s = s[1:]
	}
	return s
}

func isDigitByte(c byte) bool { return c >= '0' && c <= '9' }
