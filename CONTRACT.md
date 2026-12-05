# The brand pack contract

An organisation keeps its own brand pack in a repository of its own, and a
static site or app names that repository beside the pack. This file lists
what such a repository holds. The `contract` package checks every rule
here, and each pack repository runs it from a test of its own, so a pack
that passes its own tests works in every site and app made from the
templates.

This is version 1 of the contract. A pack repository meets the contract of
the vps-site-brands release that its own `go.mod` requires.

## The repository

A pack repository is a Go module and a Hugo module at once. Its root holds
these files:

| File | What it holds |
|---|---|
| `go.mod` | The module's path, which is the repository's address without `https://`, such as `github.com/your-org/site-brand`. It requires `github.com/uppertoe/vps-site-brands` for the contract test. |
| `hugo.toml` | One mount, shown below, so that a static site reads the packs from `assets/brands/`. |
| `brands/<name>/` | One folder for each pack. Most repositories hold one pack. |
| `contract_test.go` | The contract test, shown below. |

```toml
# hugo.toml
[module]
  [[module.mounts]]
    source = "brands"
    target = "assets/brands"
```

```go
// contract_test.go
package sitebrand

import (
	"os"
	"testing"

	"github.com/uppertoe/vps-site-brands/contract"
)

func TestContract(t *testing.T) {
	for _, p := range contract.Module(os.DirFS(".")) {
		t.Error(p)
	}
}
```

A pack repository does not hold `brands/fonts/` or `status/`. The fonts and
the status colours come from vps-site-brands, which every site and app
imports as well, and a second copy would replace them.

A pack's name is lower-case letters, digits and hyphens, and starts with a
letter. A pack repository cannot use the name of a pack in vps-site-brands
(`neutral` and `example`), because the two packs would then replace each
other. An organisation's short name in lower case, such as `acme`, is the
usual choice.

## The pack

Each pack folder holds five files, and may hold a `fonts/` folder with
fonts of its own.

| File | What it holds |
|---|---|
| `brand.yaml` | The pack's name, the organisation's full and short names, the header motif, the heading font, the section colours and the line colours |
| `brand.css` | The pack's colours and fonts as named settings, for light and for dark |
| `logo.svg` | The logo for a light background |
| `logo-on-band.svg` | The logo for the coloured header band |
| `icon.svg` | A square icon |

### brand.yaml

```yaml
name: acme                      # the folder's name
organisation: Acme Community Health
short_name: Acme
motif: dots                     # pinstripes, dots or plain
heading_font: Public Sans       # or "" for the device's own fonts
section_colours: ["#1d6a72", "#e8a33d", "#7b4b94", "#c4553a"]
line_colours: ["#1d6a72"]
```

- `name` matches the folder.
- `organisation` and `short_name` are one line each, of at most 80
  characters.
- `motif` is `pinstripes`, `dots` or `plain`. The motif is drawn on the
  header band only.
- `heading_font` is a font that vps-site-brands serves (Figtree, Public Sans
  or Atkinson Hyperlegible Next), a font that the pack ships in its own
  `fonts/` folder, or empty for the device's own fonts.
- Every colour is `#rrggbb` in lower case.
- Each section colour keeps at least 1.6:1 against white. Section colours
  are bars and borders, never text.
- `section_colours` holds at least two colours besides `--brand-accent` and
  `--brand-highlight`, because an app takes its accents from them.
- No other field is allowed, so a misspelt field is an error.

### brand.css

The light settings sit in one `:root` rule. The dark settings sit in one
rule at the end of the file, inside
`@media (prefers-color-scheme: dark)`, and select
`:root[data-brand-dark]` only. A site or app therefore shows the dark
colours only when it sets `data-brand-dark` on `:root`, and a pack stays
light on every device otherwise.

The light rule sets each of these colours as `#rrggbb` in lower case:
`--brand-accent`, `--brand-accent-ink`, `--brand-ground`, `--brand-surface`,
`--brand-ink`, `--brand-muted`, `--brand-rule`, `--brand-band`,
`--brand-band-ink`, `--brand-band-deep`, `--brand-footer`,
`--brand-footer-ink`, `--brand-highlight`, `--brand-accent-tint` and
`--brand-accent-tint-ink`. It also sets `--brand-font-body`,
`--brand-font-heading`, `--brand-line`, `--brand-motif` and
`--brand-hero-wash`. `--brand-font-heading` names the heading font from
`brand.yaml`.

Every text colour keeps at least 4.5:1 against the background it sits on,
in light and in dark. The pairs are ink, muted and accent on the ground and
on the surface; accent ink on the accent; band ink on the band and on the
deep band; footer ink on the footer; and the tint's ink on the tint.

The only import allowed is `@import url("../fonts/fonts.css");`, for a pack
that uses the shared fonts. A brand.css holds no `url(…)` outside an
`@font-face` rule for the pack's own fonts, and refers to no other site. It never sets a `--status-` colour, because
vps-site-brands fixes the important and emergency colours for every pack.

### The pack's own fonts

A pack may ship fonts that vps-site-brands does not serve. Each sits in the
pack's `fonts/` folder as a WOFF2 file, with one `@font-face` rule for it
near the top of `brand.css`, before the dark block:

```css
@font-face {
  font-family: "Acme Sans";
  src: url("fonts/acme-sans.woff2") format("woff2");
  font-weight: 100 900;
  font-display: swap;
}
```

- Each rule names its family and has one `src`: `url("fonts/<file>.woff2")`,
  relative to `brand.css`. It never names another site or a file outside
  the pack.
- The family is not one that vps-site-brands serves.
- Each family has its licence beside the font, as
  `fonts/OFL-<family>.txt` or `fonts/LICENSE-<family>.txt`, with the family
  in lower case and its spaces as hyphens, such as `OFL-acme-sans.txt`. A
  font goes into a pack only under a licence that allows it to be served
  from a website, such as the SIL Open Font License.
- The `fonts/` folder holds only `.woff2` files and `.txt` licences, with no
  folders, and every font file in it is named by a rule.
- Each font file is a real WOFF2 file of at most 300 KB, and a pack's fonts
  come to at most 1 MB. A Latin subset of a variable font, such as the
  files Fontsource publishes, is well within both.

A static site serves the pack's fonts from its own address, and an app
copies the heading font into its own files, so no page fetches a font from
another site and a Content-Security-Policy of `font-src 'self'` allows them.
An app uses the pack's heading font only; its body text stays Atkinson
Hyperlegible Next.

### The SVG files

The three SVG files are plain drawings. Each starts with an `<svg>` element
that has a `viewBox`, and each is under 100 KB. They hold no script, no
event handler, no embedded page and no link to another file or site. The
icon is square.

An organisation's real logo goes into its pack only with that
organisation's permission.

## Starting a pack repository

1. Create the repository, such as `your-org/site-brand`. It may be private.
2. Copy `brands/example/` from vps-site-brands to `brands/<name>/`, and
   change `name:` in its `brand.yaml` to match.
3. Add `hugo.toml` and `contract_test.go` from above, then run
   `go mod init github.com/your-org/site-brand` and
   `go get github.com/uppertoe/vps-site-brands@latest`.
4. Set the colours, fonts and logos, and run `go test ./...` until it
   passes. `go run github.com/uppertoe/vps-site-brands/cmd/packcheck .`
   prints the same problems.
5. Commit, and tag a release such as `v0.1.0`. Sites and apps name the
   pack by that tag.

## Naming the pack from a site or app

A site names its pack in `site.yaml`:

```yaml
brand:
  name: acme
  module: github.com/your-org/site-brand
```

An app names its pack in `brand/brand.yaml`, with the release to copy:

```yaml
pack:
  name: acme
  module: github.com/your-org/site-brand
  version: v0.1.0
```

Each template's own documentation gives the commands that copy the pack
into the site or app. Both keep the copy in their own repository, so the
server builds them without the network and without access to the pack
repository.
