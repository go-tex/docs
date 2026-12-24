package editcheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func link(href string) string {
	return `<a class="x" href="` + href + `" target="_blank" rel="noreferrer">Edit this page</a>`
}

func TestProblems(t *testing.T) {
	good := Prefix + "content/en/a.md"
	cases := []struct {
		name string
		page string
		want string // substring of the single expected problem, "" for none
	}{
		{"good", link(good), ""},
		{"escaped, unescaped before judging", link(strings.ReplaceAll(good, "/", "&#x2f;")), ""},
		{"old base without the repository", link("https://github.com/go-tex/edit/main/content/en/en/a.md"), "does not start"},
		{"language directory doubled", link(Prefix + "content/en/en/a.md"), "not a file"},
		{"bare base", link(Prefix + "content/en"), "not a file"},
		{"no link at all", "<p>nothing</p>", "read nothing"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo, site := t.TempDir(), t.TempDir()
			write(t, repo, "content/en/a.md", "x")
			write(t, site, "index.html", c.page)
			got, err := Problems(site, repo)
			if err != nil {
				t.Fatal(err)
			}
			if c.want == "" {
				if len(got) != 0 {
					t.Fatalf("want none, got %q", got)
				}
				return
			}
			if len(got) == 0 || !strings.Contains(strings.Join(got, "\n"), c.want) {
				t.Fatalf("want a problem containing %q, got %q", c.want, got)
			}
		})
	}
}

func TestUnlinkedContentPage(t *testing.T) {
	repo, site := t.TempDir(), t.TempDir()
	write(t, repo, "content/en/a.md", "x")
	write(t, repo, "content/en/b.md", "x")
	write(t, site, "index.html", link(Prefix+"content/en/a.md"))
	got, err := Problems(site, repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !strings.Contains(got[0], "content/en/b.md") {
		t.Fatalf("got %q", got)
	}
}

// What cannot be read is an error, never an empty (passing) answer.
func TestUnreadable(t *testing.T) {
	// An unreadable directory below the root reaches the walk callback with a
	// real entry and an error, so the guard is asserted, not crashed into.
	for _, where := range []string{"site", "content"} {
		t.Run(where+" subdirectory unreadable", func(t *testing.T) {
			repo, site := t.TempDir(), t.TempDir()
			write(t, repo, "content/en/a.md", "x")
			write(t, site, "index.html", link(Prefix+"content/en/a.md"))
			dir := filepath.Join(site, "sub")
			if where == "content" {
				dir = filepath.Join(repo, "content", "sub")
			}
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(dir, 0); err != nil {
				t.Fatal(err)
			}
			defer os.Chmod(dir, 0o755)
			if _, err := os.ReadDir(dir); err == nil {
				t.Skip("file permissions are not enforced here (running as root?)")
			}
			if got, err := Problems(site, repo); err == nil {
				t.Fatalf("no error, got %q", got)
			}
		})
	}
	t.Run("page unreadable", func(t *testing.T) {
		repo, site := t.TempDir(), t.TempDir()
		write(t, repo, "content/en/a.md", "x")
		write(t, site, "index.html", link(Prefix+"content/en/a.md"))
		p := filepath.Join(site, "index.html")
		if err := os.Chmod(p, 0); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(p, 0o644)
		if _, err := os.ReadFile(p); err == nil {
			t.Skip("file permissions are not enforced here (running as root?)")
		}
		if got, err := Problems(site, repo); err == nil {
			t.Fatalf("no error, got %q", got)
		}
	})
}

// build runs hugo on the real site into a fresh dir.
func build(t *testing.T) (site, repo string) {
	t.Helper()
	site, repo, out, err := runHugo(t)
	if err != nil {
		t.Fatalf("hugo: %v\n%s", err, out)
	}
	return site, repo
}

// runHugo is build with extra environment, leaving the verdict to the caller.
func runHugo(t *testing.T, env ...string) (site, repo string, out []byte, err error) {
	t.Helper()
	hugo, err := exec.LookPath("hugo")
	if err != nil {
		t.Fatalf("hugo is not installed: the check cannot read the built site (%v)", err)
	}
	repo, err = filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	site = t.TempDir()
	cmd := exec.Command(hugo, "--source", repo, "--destination", site)
	cmd.Env = append(os.Environ(), env...)
	out, err = cmd.CombinedOutput()
	return site, repo, out, err
}

// TestBuiltSite is the check itself: every edit link of the real site points
// at a file of this repository, and every content page is linked.
func TestBuiltSite(t *testing.T) {
	site, repo := build(t)
	got, err := Problems(site, repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("edit links:\n%s", strings.Join(got, "\n"))
	}
}

// TestBuiltSiteOldBase is the break check kept permanently: the base this site
// had before (no repository name, language directory included) must be refused.
// Since hextra v0.27.0 the theme refuses it at build time; any other build
// failure is not that refusal.
func TestBuiltSiteOldBase(t *testing.T) {
	_, _, out, err := runHugo(t, "HUGO_PARAMS_EDITURL_BASE=https://github.com/go-tex/edit/main/content/en")
	if err == nil {
		t.Fatal("the old edit base was accepted")
	}
	if !strings.Contains(string(out), "has no repository name") {
		t.Fatalf("hugo failed for another reason: %v\n%s", err, out)
	}
}
