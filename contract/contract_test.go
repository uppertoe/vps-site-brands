package contract_test

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	brands "github.com/uppertoe/vps-site-brands"
	"github.com/uppertoe/vps-site-brands/contract"
)

// goodModule is the kit's example pack, renamed acme, laid out as a pack
// module of its own.
func goodModule(t *testing.T) fstest.MapFS {
	t.Helper()
	m := fstest.MapFS{
		"go.mod":    {Data: []byte("module example.org/site-brand\n")},
		"hugo.toml": {Data: []byte("[module]\n  [[module.mounts]]\n    source = \"brands\"\n    target = \"assets/brands\"\n")},
	}
	for _, f := range brands.Required {
		b, err := fs.ReadFile(brands.Files(), "brands/example/"+f)
		if err != nil {
			t.Fatal(err)
		}
		if f == "brand.yaml" {
			b = []byte(strings.Replace(string(b), "name: example", "name: acme", 1))
		}
		m["brands/acme/"+f] = &fstest.MapFile{Data: b}
	}
	return m
}

func edit(m fstest.MapFS, file, old, new string) {
	s := string(m[file].Data)
	if !strings.Contains(s, old) {
		panic(file + " does not hold " + old)
	}
	m[file] = &fstest.MapFile{Data: []byte(strings.Replace(s, old, new, 1))}
}

func TestGoodModule(t *testing.T) {
	for _, p := range contract.Module(goodModule(t)) {
		t.Error(p)
	}
}

// Each case breaks one rule, and the check must name it.
func TestEachRule(t *testing.T) {
	cases := []struct {
		name   string
		break_ func(fstest.MapFS)
		want   string
	}{
		{"no go.mod", func(m fstest.MapFS) { delete(m, "go.mod") }, "go.mod: is missing"},
		{"no hugo.toml", func(m fstest.MapFS) { delete(m, "hugo.toml") }, "hugo.toml: is missing"},
		{"wrong mount", func(m fstest.MapFS) { edit(m, "hugo.toml", `target = "assets/brands"`, `target = "assets"`) }, "does not mount brands at assets/brands"},
		{"fonts folder", func(m fstest.MapFS) { m["brands/fonts/fonts.css"] = &fstest.MapFile{Data: []byte("")} }, "brands/fonts: must not exist"},
		{"status folder", func(m fstest.MapFS) { m["status/status.css"] = &fstest.MapFile{Data: []byte("")} }, "status: must not exist"},
		{"kit name", func(m fstest.MapFS) {
			for _, f := range brands.Required {
				m["brands/neutral/"+f] = m["brands/acme/"+f]
			}
			delete(m, "brands/acme/brand.yaml")
		}, "is the name of a pack in vps-site-brands"},
		{"missing logo", func(m fstest.MapFS) { delete(m, "brands/acme/logo.svg") }, "logo.svg: is missing"},
		{"name differs", func(m fstest.MapFS) { edit(m, "brands/acme/brand.yaml", "name: acme", "name: other") }, "the folder is \"acme\""},
		{"unknown field", func(m fstest.MapFS) { edit(m, "brands/acme/brand.yaml", "\nheading_font:", "\ncolour: red\nheading_font:") }, "field colour not found"},
		{"motif", func(m fstest.MapFS) { edit(m, "brands/acme/brand.yaml", "\nmotif: pinstripes\n", "\nmotif: waves\n") }, "motif is \"waves\""},
		{"font", func(m fstest.MapFS) {
			edit(m, "brands/acme/brand.yaml", "heading_font: Figtree", "heading_font: Comic Sans")
		}, "does not serve"},
		{"upper-case hex", func(m fstest.MapFS) {
			edit(m, "brands/acme/brand.yaml", `"#1d6a72", "#e8a33d", "#7b4b94", "#c4553a"`, `"#1D6A72", "#e8a33d", "#7b4b94", "#c4553a"`)
		}, "lower case"},
		{"faint section", func(m fstest.MapFS) { edit(m, "brands/acme/brand.yaml", `"#c4553a"]`, `"#f4f4f4"]`) }, "too faint"},
		{"too few section colours", func(m fstest.MapFS) {
			edit(m, "brands/acme/brand.yaml", `"#1d6a72", "#e8a33d", "#7b4b94", "#c4553a"`, `"#1d6a72", "#e8a33d", "#7b4b94"`)
		}, "at least two colours besides"},
		{"low contrast", func(m fstest.MapFS) {
			edit(m, "brands/acme/brand.css", "--brand-muted: #4b5d5d;", "--brand-muted: #a0a0a0;")
		}, "below 4.5:1"},
		{"low dark contrast", func(m fstest.MapFS) {
			edit(m, "brands/acme/brand.css", "--brand-muted: #a0b3b3;", "--brand-muted: #333333;")
		}, "in dark, --brand-muted"},
		{"dark without attribute", func(m fstest.MapFS) { edit(m, "brands/acme/brand.css", ":root[data-brand-dark] {", ":root {") }, "data-brand-dark"},
		{"no dark block", func(m fstest.MapFS) {
			s := string(m["brands/acme/brand.css"].Data)
			m["brands/acme/brand.css"] = &fstest.MapFile{Data: []byte(s[:strings.Index(s, "@media")])}
		}, "has no dark block"},
		{"missing token", func(m fstest.MapFS) { edit(m, "brands/acme/brand.css", "  --brand-rule: #d5e0de;\n", "") }, "--brand-rule is not set"},
		{"token not hex", func(m fstest.MapFS) {
			edit(m, "brands/acme/brand.css", "--brand-band: #1d6a72;", "--brand-band: teal;")
		}, "--brand-band is \"teal\""},
		{"heading font", func(m fstest.MapFS) { edit(m, "brands/acme/brand.css", `"Figtree", var`, `var`) }, "does not name \"Figtree\""},
		{"status colour", func(m fstest.MapFS) {
			edit(m, "brands/acme/brand.css", ":root {", ":root {\n  --status-danger: #00ff00;")
		}, "--status- colour"},
		{"other import", func(m fstest.MapFS) {
			edit(m, "brands/acme/brand.css", `@import url("../fonts/fonts.css");`, `@import url("https://fonts.example.com/a.css");`)
		}, "The only import allowed"},
		{"url", func(m fstest.MapFS) {
			edit(m, "brands/acme/brand.css", "--brand-motif: repeating", "--brand-motif: url(x.png), repeating")
		}, "holds url("},
		{"svg script", func(m fstest.MapFS) { edit(m, "brands/acme/logo.svg", "</svg>", "<script>alert(1)</script></svg>") }, "holds a script"},
		{"svg handler", func(m fstest.MapFS) { edit(m, "brands/acme/logo.svg", "<rect ", "<rect onclick=\"x()\" ") }, "event handler"},
		{"svg link", func(m fstest.MapFS) {
			edit(m, "brands/acme/logo.svg", "<rect ", "<image href=\"https://example.com/a.png\"/><rect ")
		}, "links to"},
		{"svg not xml", func(m fstest.MapFS) { edit(m, "brands/acme/logo.svg", "</svg>", "") }, "not well-formed"},
		{"icon not square", func(m fstest.MapFS) { edit(m, "brands/acme/icon.svg", `viewBox="0 0 32 32"`, `viewBox="0 0 64 32"`) }, "is not square"},
		{"bad name", func(m fstest.MapFS) {
			for _, f := range brands.Required {
				m["brands/Acme/"+f] = m["brands/acme/"+f]
				delete(m, "brands/acme/"+f)
			}
		}, "is not a pack name"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := goodModule(t)
			c.break_(m)
			var got []string
			for _, p := range contract.Module(m) {
				got = append(got, p.String())
			}
			if !strings.Contains(strings.Join(got, "\n"), c.want) {
				t.Errorf("want a problem containing %q; got:\n%s", c.want, strings.Join(got, "\n"))
			}
		})
	}
}
