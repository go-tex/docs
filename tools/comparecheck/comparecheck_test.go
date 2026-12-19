// Package comparecheck guards data/comparison.yaml: the comparison table must
// never hold a statement without the page it was read on and the day it was
// read.
package comparecheck

import (
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

type cell struct {
	V string `yaml:"v"`
	S string `yaml:"s"`
	D string `yaml:"d"`
}

type project struct {
	Name  string          `yaml:"name"`
	URL   string          `yaml:"url"`
	Cells map[string]cell `yaml:"cells"`
}

type file struct {
	Rows []struct {
		Key   string `yaml:"key"`
		Label string `yaml:"label"`
	} `yaml:"rows"`
	Groups []struct {
		ID       string   `yaml:"id"`
		Title    string   `yaml:"title"`
		Projects []string `yaml:"projects"`
	} `yaml:"groups"`
	Projects map[string]project `yaml:"projects"`
}

func load(t *testing.T, path string) file {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return parse(t, b)
}

func parse(t *testing.T, b []byte) file {
	t.Helper()
	var f file
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil {
		t.Fatal(err)
	}
	return f
}

// problems lists everything wrong with f, one line each.
func problems(f file, today time.Time) []string {
	var out []string
	if len(f.Rows) == 0 || len(f.Groups) == 0 {
		out = append(out, "no rows or no groups")
	}
	rowKeys := map[string]bool{}
	for _, r := range f.Rows {
		if r.Key == "" || r.Label == "" {
			out = append(out, "a row lacks its key or label")
		}
		rowKeys[r.Key] = true
	}
	listed := map[string]bool{}
	for _, g := range f.Groups {
		for _, id := range g.Projects {
			listed[id] = true
			if _, ok := f.Projects[id]; !ok {
				out = append(out, "group "+g.ID+" lists unknown project "+id)
			}
		}
	}
	for id, p := range f.Projects {
		if !listed[id] {
			out = append(out, id+": in no group")
		}
		if u, err := url.Parse(p.URL); err != nil || u.Scheme != "https" || u.Host == "" {
			out = append(out, id+": url is not an https URL")
		}
		for key := range rowKeys {
			c, ok := p.Cells[key]
			if !ok {
				out = append(out, id+"."+key+": missing")
				continue
			}
			if strings.TrimSpace(c.V) == "" {
				out = append(out, id+"."+key+": empty value")
			}
			if strings.EqualFold(strings.TrimSpace(c.V), "unknown") {
				out = append(out, id+"."+key+": bare \"unknown\" without a reason")
			}
			if u, err := url.Parse(c.S); err != nil || u.Scheme != "https" || u.Host == "" {
				out = append(out, id+"."+key+": source is missing or not an https URL")
			}
			d, err := time.Parse("2006-01-02", c.D)
			if err != nil {
				out = append(out, id+"."+key+": date is missing or not YYYY-MM-DD")
			} else if d.After(today) {
				out = append(out, id+"."+key+": date is in the future")
			}
		}
		for key := range p.Cells {
			if !rowKeys[key] {
				out = append(out, id+"."+key+": not a row")
			}
		}
	}
	return out
}

var (
	headingRE = regexp.MustCompile(`(?m)^##\s+(.+?)\s+\{#([A-Za-z0-9_-]+)\}\s*$`)
	callRE    = regexp.MustCompile(`\{\{<\s*comparison\s+group="([^"]+)"\s*>\}\}`)
	commentRE = regexp.MustCompile(`(?s)<!--.*?-->`)
)

// pageProblems checks the Markdown page against the groups of f: every group
// needs a heading "## Title {#id}" with the same title and id, followed by its
// own {{< comparison group="id" >}} call before the next heading, so a group
// added to the data can never be missing from the page.
//
// A group's body runs to the next heading of level 1 or 2, so a "###"
// subheading inside it is allowed to carry the call. A call inside an HTML
// comment is refused (Hugo renders nothing for it, so it would pass as present
// while the table is missing), and so is a group called twice.
func pageProblems(f file, md string) []string {
	var out []string
	for _, c := range commentRE.FindAllString(md, -1) {
		if callRE.MatchString(c) {
			out = append(out, "a comparison call is inside an HTML comment: "+strings.TrimSpace(c))
		}
	}
	md = commentRE.ReplaceAllString(md, "")
	calls := map[string]int{}
	for _, m := range callRE.FindAllStringSubmatch(md, -1) {
		calls[m[1]]++
	}
	for _, g := range f.Groups {
		if calls[g.ID] > 1 {
			out = append(out, "group "+g.ID+": called "+strconv.Itoa(calls[g.ID])+" times on the page")
		}
	}
	heads := headingRE.FindAllStringSubmatchIndex(md, -1)
	titleOf := map[string]string{}
	bodyOf := map[string]string{}
	allHeads := regexp.MustCompile(`(?m)^#{1,2}\s`).FindAllStringIndex(md, -1)
	for _, h := range heads {
		id := md[h[4]:h[5]]
		titleOf[id] = md[h[2]:h[3]]
		end := len(md)
		for _, a := range allHeads {
			if a[0] > h[1] {
				end = a[0]
				break
			}
		}
		bodyOf[id] = md[h[1]:end]
	}
	for _, g := range f.Groups {
		title, ok := titleOf[g.ID]
		if !ok {
			out = append(out, "group "+g.ID+": no heading with {#"+g.ID+"} on the page")
			continue
		}
		if title != g.Title {
			out = append(out, "group "+g.ID+": heading is \""+title+"\", data title is \""+g.Title+"\"")
		}
		found := false
		for _, m := range callRE.FindAllStringSubmatch(bodyOf[g.ID], -1) {
			if m[1] == g.ID {
				found = true
			}
		}
		if !found {
			out = append(out, "group "+g.ID+": no {{< comparison group=\""+g.ID+"\" >}} under its heading")
		}
	}
	return out
}

func TestComparisonData(t *testing.T) {
	f := load(t, "../../data/comparison.yaml")
	for _, p := range problems(f, time.Now().AddDate(0, 0, 1)) {
		t.Error(p)
	}
}

func TestComparisonPage(t *testing.T) {
	f := load(t, "../../data/comparison.yaml")
	md, err := os.ReadFile("../../content/en/comparison.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pageProblems(f, string(md)) {
		t.Error(p)
	}
}

func TestPageProblemsRefuses(t *testing.T) {
	f := parse(t, []byte(`
rows: [{key: a, label: A}]
groups: [{id: g, title: Group G, projects: []}, {id: h, title: Group H, projects: []}]
`))
	const good = "## Group G {#g}\n\n{{< comparison group=\"g\" >}}\n\n## Group H {#h}\n\n{{< comparison group=\"h\" >}}\n"
	if got := pageProblems(f, good); len(got) != 0 {
		t.Fatalf("refused a good page: %v", got)
	}
	for name, md := range map[string]string{
		"call under a ### subheading": strings.Replace(good, "{{< comparison group=\"h\" >}}", "### Details\n\n{{< comparison group=\"h\" >}}", 1),
		"comment elsewhere":           good + "\n<!-- a note -->\n",
	} {
		if got := pageProblems(f, md); len(got) != 0 {
			t.Errorf("%s: refused a good page: %v", name, got)
		}
	}
	cases := []struct{ name, md string }{
		{"group missing from the page", "## Group G {#g}\n\n{{< comparison group=\"g\" >}}\n"},
		{"title differs", strings.Replace(good, "Group H", "Group X", 1)},
		{"id differs", strings.Replace(good, "{#h}", "{#hh}", 1)},
		{"heading without a call", strings.Replace(good, "{{< comparison group=\"h\" >}}", "", 1)},
		{"call for another group", strings.Replace(good, "group=\"h\"", "group=\"g\"", 1)},
		{"call placed under the next heading", "## Group G {#g}\n\n## Group H {#h}\n\n{{< comparison group=\"g\" >}}\n{{< comparison group=\"h\" >}}\n"},
		{"call twice", strings.Replace(good, "## Group H", "{{< comparison group=\"g\" >}}\n\n## Group H", 1)},
		{"call only in an HTML comment", strings.Replace(good, "{{< comparison group=\"h\" >}}", "<!-- {{< comparison group=\"h\" >}} -->", 1)},
		{"commented duplicate", good + "\n<!--\n{{< comparison group=\"h\" >}}\n-->\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if len(pageProblems(f, c.md)) == 0 {
				t.Fatal("accepted a bad page")
			}
		})
	}
}

// The check must refuse what it exists to refuse.
func TestProblemsRefuses(t *testing.T) {
	const base = `
rows: [{key: a, label: A}]
groups: [{id: g, title: G, projects: [p]}]
projects:
  p:
    name: P
    url: https://example.org/
    cells:
      a: %s
`
	cases := []struct {
		name, cell string
		bad        bool
	}{
		{"ok", `{v: x, s: "https://example.org/", d: "2026-01-02"}`, false},
		{"no source", `{v: x, d: "2026-01-02"}`, true},
		{"no date", `{v: x, s: "https://example.org/"}`, true},
		{"http source", `{v: x, s: "http://example.org/", d: "2026-01-02"}`, true},
		{"bad date", `{v: x, s: "https://example.org/", d: "02/01/2026"}`, true},
		{"future date", `{v: x, s: "https://example.org/", d: "2999-01-01"}`, true},
		{"empty value", `{v: "", s: "https://example.org/", d: "2026-01-02"}`, true},
		{"bare unknown", `{v: unknown, s: "https://example.org/", d: "2026-01-02"}`, true},
		{"unknown with reason", `{v: "unknown (the page is silent)", s: "https://example.org/", d: "2026-01-02"}`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := parse(t, []byte(strings.Replace(base, "%s", c.cell, 1)))
			got := problems(f, time.Now())
			if c.bad && len(got) == 0 {
				t.Fatal("accepted a bad cell")
			}
			if !c.bad && len(got) != 0 {
				t.Fatalf("refused a good cell: %v", got)
			}
		})
	}
	f := parse(t, []byte(`
rows: [{key: a, label: A}, {key: b, label: B}]
groups: [{id: g, title: G, projects: [p]}]
projects:
  p: {name: P, url: "https://example.org/", cells: {a: {v: x, s: "https://example.org/", d: "2026-01-02"}}}
`))
	if len(problems(f, time.Now())) == 0 {
		t.Fatal("accepted a missing row")
	}
}
