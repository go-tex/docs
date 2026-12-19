// Package editcheck checks the "Edit this page" links of a built site: every
// link must point into this repository at a file that exists, and every
// content page must be linked by at least one built page.
//
// ⛔ The first version of the site shipped a base without the repository name
// (github.com/go-tex/edit/main/...), so every link was a 404 and nothing
// noticed: the link is built by the theme from the base, the language directory
// and the source path, and no build step reads the result.
package editcheck

import (
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Prefix is where the edit links of this site must point: the blob editor of
// the default branch of this repository.
const Prefix = "https://github.com/go-tex/docs/edit/main/"

// linkRE matches the theme's edit link (an unminified build).
var linkRE = regexp.MustCompile(`<a [^>]*href="([^"]*)"[^>]*>Edit this page[^<]*</a>`)

// Links returns the edit links of one HTML page, unescaped.
func Links(page string) []string {
	var out []string
	for _, m := range linkRE.FindAllStringSubmatch(page, -1) {
		out = append(out, html.UnescapeString(m[1]))
	}
	return out
}

// Problems reads every HTML page under siteDir and returns what is wrong with
// its edit links, judged against the repository at repoRoot. An empty result
// is returned only when at least one link was read and every content page is
// the target of one.
func Problems(siteDir, repoRoot string) ([]string, error) {
	var problems []string
	linked := map[string]bool{}
	nLinks := 0
	err := filepath.WalkDir(siteDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".html") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(siteDir, p)
		for _, l := range Links(string(b)) {
			nLinks++
			target, ok := strings.CutPrefix(l, Prefix)
			if !ok {
				problems = append(problems, fmt.Sprintf("%s: edit link %q does not start with %s", rel, l, Prefix))
				continue
			}
			st, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(target)))
			if err != nil || !st.Mode().IsRegular() {
				problems = append(problems, fmt.Sprintf("%s: edit link %q targets %s, which is not a file of the repository", rel, l, target))
				continue
			}
			linked[target] = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if nLinks == 0 {
		problems = append(problems, "no edit link found in "+siteDir+": the check read nothing")
	}
	content := filepath.Join(repoRoot, "content")
	err = filepath.WalkDir(content, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		rel, _ := filepath.Rel(repoRoot, p)
		rel = filepath.ToSlash(rel)
		if !linked[rel] {
			problems = append(problems, "content page "+rel+" is the target of no edit link")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(problems)
	return problems, nil
}
