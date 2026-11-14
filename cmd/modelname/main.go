// Command modelname prints the parts of AI model IDs.
//
//	$ modelname claude-opus-4-1-20250805 "Gemini 3.1 Pro Preview"
//	claude-opus-4-1-20250805  anthropic  claude-opus  4.1  date 2025-08-05
//	Gemini 3.1 Pro Preview    google     gemini-pro   3.1  preview
//
// With no arguments it reads one ID per line from stdin, so you can pipe a
// provider's model list through it. -json prints one JSON object per line.
// -latest FAMILY prints only the newest ID in that family.
//
// A list of current model names lives at https://whizi.io/models/.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/BoNour/modelname"
)

var version = "dev"

type row struct {
	ID       string   `json:"id"`
	Vendor   string   `json:"vendor,omitempty"`
	Family   string   `json:"family,omitempty"`
	Version  string   `json:"version,omitempty"`
	Size     string   `json:"size,omitempty"`
	Date     string   `json:"date,omitempty"`
	Snapshot string   `json:"snapshot,omitempty"`
	Tags     []string `json:"tags,omitempty"`
}

func toRow(m modelname.Model) row {
	r := row{ID: m.ID, Vendor: m.Vendor, Family: m.Family, Version: m.Version,
		Size: m.Size, Snapshot: m.Snapshot, Tags: m.Tags}
	if !m.Date.IsZero() {
		r.Date = m.Date.Format("2006-01-02")
	}
	return r
}

func extras(r row) string {
	var parts []string
	if r.Size != "" {
		parts = append(parts, "size "+r.Size)
	}
	if r.Date != "" {
		parts = append(parts, "date "+r.Date)
	}
	if r.Snapshot != "" {
		parts = append(parts, "snapshot "+r.Snapshot)
	}
	parts = append(parts, r.Tags...)
	return strings.Join(parts, ", ")
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func main() {
	asJSON := flag.Bool("json", false, "print one JSON object per line")
	latest := flag.String("latest", "", "print only the newest ID in this family")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: modelname [-json] [-latest family] [id ...]")
		fmt.Fprintln(os.Stderr, "With no ids, reads one per line from stdin.")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Println("modelname", version)
		return
	}

	ids := flag.Args()
	if len(ids) == 0 {
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			if s := strings.TrimSpace(sc.Text()); s != "" {
				ids = append(ids, s)
			}
		}
	}
	if len(ids) == 0 {
		flag.Usage()
		os.Exit(2)
	}

	if *latest != "" {
		id, ok := modelname.Latest(ids, *latest)
		if !ok {
			fmt.Fprintf(os.Stderr, "no %s model in the list\n", *latest)
			os.Exit(1)
		}
		fmt.Println(id)
		return
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		for _, id := range ids {
			enc.Encode(toRow(modelname.Parse(id)))
		}
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, id := range ids {
		r := toRow(modelname.Parse(id))
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", r.ID, dash(r.Vendor), dash(r.Family), dash(r.Version), extras(r))
	}
	w.Flush()
}
