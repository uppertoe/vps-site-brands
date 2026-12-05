# Site and app brand packs

Each organisation's colours, heading font, header motif, logo and icon,
shared by the static sites (vps-static-site-template) and the apps
(vps-app-template). A site or app picks a pack by name, so a change here
reaches each of them at its next update.

| Pack | Organisation | Header motif | Headings |
|---|---|---|---|
| `rch` | The Royal Children's Hospital Melbourne | pinstripes, four-colour line | Figtree |
| `mch` | Monash Children's Hospital | dots | Public Sans |
| `neutral` | none: the default until a pack is chosen | plain | system fonts |

Body text in every pack is Atkinson Hyperlegible Next.

## Logos

The logos here are placeholders. An organisation's own logo goes in only
with that organisation's permission, as `logo.svg` (on a light ground),
`logo-on-band.svg` (on the header band) and `icon.svg` (square).

## Using a pack

- **Static site:** set `brand: rch` in `site.yaml`. The site imports this
  repository as a Hugo module, vendored under `_vendor/`, so the build
  server needs neither Go nor the network.
- **App:** set `pack: rch` in `brand/brand.yaml` and run `make generate`.
  The app imports `github.com/uppertoe/vps-site-brands`, and `make generate`
  reads the pack's colours and heading font through `brands.Files()`, then
  writes the app's `brand/brand.css` and copies the font beside it.

A site or app shows the dark colours only when it sets `data-brand-dark` on
`:root`. Without that attribute, a pack stays light on every device.

Renovate opens a pull request in each site and app when this repository
publishes a new tag.

## Rules

- Every text colour keeps a contrast ratio of at least 4.5:1 against the
  background it sits on, in light and in dark. `make check` measures each
  pair.
- `status/status.css` fixes the important and emergency colours for every
  pack. A pack never sets them.
- One motif per pack, on the header band only. The page itself stays plain.
- Fonts are self-hosted and listed in `VENDOR.md`; nothing loads from
  another site.

## Adding a pack

Copy `brands/neutral/` to `brands/<name>/`, change `name:` in its
`brand.yaml`, and set the colours in `brand.css`. The neutral pack uses
system fonts, so the copied `brand.css` has no font import: add
`@import url("../fonts/fonts.css");` at the top, as `brands/rch/brand.css`
does, or the new pack falls back to system fonts. Then run `make check`.
