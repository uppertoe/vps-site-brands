---
title: Adding a pack
summary: How another organisation adds its own pack, and the rule that a real logo goes in only with the organisation's permission.
weight: 3
lastmod: 2026-12-05
---

## The steps

An organisation that wants its own look adds a pack to the brands
repository. The pack's author copies the neutral pack's folder to a new
folder named after the organisation, in lower case, and changes the name in
its `brand.yaml` to match. The author then sets the colours in `brand.css`
and runs `make check`, which measures every pair of text and background
colours and reports any that fall below the contrast the rules require. The
author changes the colours until every pair passes.

The neutral pack uses the device's own fonts, so a copy of it does not load
the shared fonts. A new pack that wants Atkinson Hyperlegible Next for body
text, or one of the shared heading fonts, imports the shared font file at the
top of its `brand.css`, as the RCH and MCH packs do. A new font goes into the
repository only with its open licence beside it and its source, version and
checksum recorded in the list of fonts.

Once the change is merged and the repository is given a new release tag,
each site and app can name the new pack, as
[Choosing a pack](choosing-a-pack.md) describes.

## Logos

The logos in the repository are placeholders, drawn for the platform. They
are not any hospital's own logo. An organisation's real logo goes into a
pack only with that organisation's permission. When permission is given, the
logo is supplied in the three forms every pack holds: one for a light
background, one for the coloured header band, and a square icon.

The colours are a different matter. The RCH and MCH packs take their colours
from each department's existing dash site, the staff homepage, so that the
sites and apps match what staff already use.
