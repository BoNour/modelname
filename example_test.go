package modelname_test

import (
	"fmt"

	"github.com/BoNour/modelname"
)

func ExampleParse() {
	m := modelname.Parse("claude-opus-4-1-20250805")
	fmt.Println(m.Vendor, m.Family, m.Version, m.Date.Format("2006-01-02"))
	// Output: anthropic claude-opus 4.1 2025-08-05
}

func ExampleLatest() {
	ids := []string{"claude-sonnet-4-5", "claude-3-7-sonnet-20250219", "claude-sonnet-4-6", "gpt-5"}
	id, _ := modelname.Latest(ids, "claude-sonnet")
	fmt.Println(id)
	// Output: claude-sonnet-4-6
}
