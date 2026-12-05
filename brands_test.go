package brands

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Text pairs that must keep 4.5:1, as foreground and background tokens.
var textPairs = [][2]string{
	{"brand-ink", "brand-ground"},
	{"brand-ink", "brand-surface"},
	{"brand-muted", "brand-ground"},
	{"brand-muted", "brand-surface"},
	{"brand-accent", "brand-surface"},
	{"brand-accent", "brand-ground"},
	{"brand-accent-ink", "brand-accent"},
	{"brand-band-ink", "brand-band"},
	{"brand-band-ink", "brand-band-deep"},
	{"brand-footer-ink", "brand-footer"},
	{"brand-accent-tint-ink", "brand-accent-tint"},
}

var statusPairs = [][2]string{
	{"status-important-ink", "status-important-tint"},
	{"status-danger-ink", "status-danger-tint"},
	{"status-ok-ink", "status-ok-tint"},
}

var (
	varRe = regexp.MustCompile(`--([a-z0-9-]+):\s*(#[0-9a-fA-F]{6})\b`)
	hexRe = regexp.MustCompile(`^#[0-9a-f]{6}$`)
)

func vars(css string) map[string]string {
	m := map[string]string{}
	for _, v := range varRe.FindAllStringSubmatch(css, -1) {
		m[v[1]] = strings.ToLower(v[2])
	}
	return m
}

func lum(hex string) float64 {
	ch := func(i int) float64 {
		n, _ := strconv.ParseUint(hex[i:i+2], 16, 8)
		c := float64(n) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(1) + 0.7152*ch(3) + 0.0722*ch(5)
}

func contrast(a, b string) float64 {
	la, lb := lum(a), lum(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func checkPairs(t *testing.T, where string, m map[string]string, pairs [][2]string) {
	t.Helper()
	for _, p := range pairs {
		fg, ok1 := m[p[0]]
		bg, ok2 := m[p[1]]
		if !ok1 || !ok2 {
			t.Errorf("%s: --%s or --%s is not set", where, p[0], p[1])
			continue
		}
		if c := contrast(fg, bg); c < 4.5 {
			t.Errorf("%s: --%s %s on --%s %s is %.2f:1, below 4.5:1", where, p[0], fg, p[1], bg, c)
		}
	}
}

func TestPacks(t *testing.T) {
	names := Names()
	for _, want := range []string{"mch", "neutral", "rch"} {
		found := false
		for _, n := range names {
			found = found || n == want
		}
		if !found {
			t.Fatalf("pack %q is missing; have %v", want, names)
		}
	}
	for _, name := range names {
		for _, f := range Required {
			if _, err := fs.Stat(files, path.Join("brands", name, f)); err != nil {
				t.Errorf("%s: %s is missing", name, f)
			}
		}
		info, err := Load(name)
		if err != nil {
			t.Fatal(err)
		}
		switch info.Motif {
		case "pinstripes", "dots", "plain":
		default:
			t.Errorf("%s: motif %q is not pinstripes, dots or plain", name, info.Motif)
		}
		if len(info.SectionColours) == 0 {
			t.Errorf("%s: section_colours is empty", name)
		}
		for _, c := range append(append([]string{}, info.SectionColours...), info.LineColours...) {
			if !hexRe.MatchString(c) {
				t.Errorf("%s: colour %q is not #rrggbb in lower case", name, c)
			}
		}
		for _, c := range info.SectionColours {
			// Section colours are bars and borders, never text. The floor is 1.6:1
			// against white, not WCAG's 3:1: RCH's #fdb913 is about 1.8:1.
			if r := contrast(c, "#ffffff"); r < 1.6 {
				t.Errorf("%s: section colour %s is %.2f:1 against white; too faint even as a bar", name, c, r)
			}
		}
		b, _ := fs.ReadFile(files, path.Join("brands", name, "brand.css"))
		css := string(b)
		light, dark, _ := strings.Cut(css, "@media (prefers-color-scheme: dark)")
		lm := vars(light)
		checkPairs(t, name+" light", lm, textPairs)
		if dark != "" {
			dm := vars(light)
			for k, v := range vars(dark) {
				dm[k] = v
			}
			checkPairs(t, name+" dark", dm, textPairs)
		}
		if info.HeadingFont != "" && !strings.Contains(css, `"`+info.HeadingFont+`"`) {
			t.Errorf("%s: brand.css does not name the heading font %q", name, info.HeadingFont)
		}
	}
}

func TestStatus(t *testing.T) {
	b, err := fs.ReadFile(files, "status/status.css")
	if err != nil {
		t.Fatal(err)
	}
	checkPairs(t, "status", vars(string(b)), statusPairs)
}

func TestLoadRefusesUnknown(t *testing.T) {
	for _, n := range []string{"", "fonts", "../rch", "RCH", "nope"} {
		if _, err := Load(n); err == nil {
			t.Errorf("Load(%q) succeeded", n)
		}
	}
}

// TestFonts checks that every font fonts.css names is present and matches
// the checksum VENDOR.md records.
func TestFonts(t *testing.T) {
	css, err := fs.ReadFile(files, "brands/fonts/fonts.css")
	if err != nil {
		t.Fatal(err)
	}
	vendor, err := os.ReadFile("VENDOR.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`url\("([^"]+\.woff2)"\)`).FindAllStringSubmatch(string(css), -1) {
		b, err := fs.ReadFile(files, "brands/fonts/"+m[1])
		if err != nil {
			t.Errorf("fonts.css names %s, which is missing", m[1])
			continue
		}
		sum := fmt.Sprintf("%x", sha256.Sum256(b))
		if !strings.Contains(string(vendor), "`"+m[1]+"`") || !strings.Contains(string(vendor), sum) {
			t.Errorf("%s: VENDOR.md does not record it with SHA-256 %s", m[1], sum)
		}
	}
}
