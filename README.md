# Site and app brand packs

A brand pack holds an organisation's colours, heading font, header motif,
logo and icon, shared by its static sites (vps-static-site-template) and
its apps (vps-app-template). This repository holds the kit's two packs, the
self-hosted fonts and the status colours. An organisation keeps its own pack
in a repository of its own, which meets the contract in
[CONTRACT.md](CONTRACT.md).

| Pack | Organisation | Header motif | Headings |
|---|---|---|---|
| `neutral` | None: the default until a site or app names another pack | plain | system fonts |
| `example` | Example Organisation, a fictional organisation to copy from | pinstripes, three-colour line | Figtree |

Body text in every pack is Atkinson Hyperlegible Next.

## Naming a pack

A site or app names a pack with two settings: the pack's name, and the Go
module that holds it. The kit's packs come from
`github.com/uppertoe/vps-site-brands`; an organisation's pack comes from its
own repository, such as `github.com/your-org/site-brand`.

- **Static site:** `brand:` in `site.yaml` names the pack and its module.
  `make access` adds the module to `hugo.toml`, and `make brands` copies it
  into `_vendor/`, so the build server needs neither Go nor the network.
- **App:** `pack:` in `brand/brand.yaml` names the pack, its module and the
  release to copy. `make pack` copies the pack into `brand/pack/`, and
  `make generate` writes the app's `brand/brand.css` from it, so the app's
  builds need neither the network nor access to the pack's repository.

A site or app shows the dark colours only when it sets `data-brand-dark` on
`:root`. Without that attribute, a pack stays light on every device.

## Adding an organisation's pack

Follow [CONTRACT.md](CONTRACT.md): copy `brands/example/` into a new
repository, set the colours and logos, and run the contract test. The pack
needs no change to this repository. An organisation's real logo goes in
only with that organisation's permission.

## Rules

`make check` runs the same checks on the kit's packs as `contract.Module`
runs on an organisation's own.

- Every text colour keeps a contrast ratio of at least 4.5:1 against the
  background it sits on, in light and in dark.
- Each section colour keeps at least 1.6:1 against white.
- `status/status.css` fixes the important and emergency colours for every
  pack. A pack never sets them.
- One motif per pack, on the header band only. The page itself stays plain.
- Fonts are self-hosted; nothing loads from another site. The kit's fonts
  are listed in `VENDOR.md`. A pack may also ship its own fonts, each as a
  WOFF2 file with its licence beside it, as `CONTRACT.md` describes.
