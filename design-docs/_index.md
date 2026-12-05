---
title: The brand packs
summary: One shared set of colours, fonts, header motif and logos for each organisation, so that its static sites and apps look like one family.
status: live
contact: Eamonn Upperton
decided-by: Eamonn Upperton, for the department's data lab
weight: 7
lastmod: 2026-12-05
---

A brand pack holds one organisation's look: its colours, its heading font,
the pattern on its header band, its logo and its icon. The packs live in one
Git repository, `vps-site-brands`, and every static site and app on the
platform takes its look from there rather than keeping its own copy. A
change to a pack therefore reaches each site and app at its next update, and
an RCH handbook and an RCH app share the same header band.

The repository holds three packs at present.

| Pack | Organisation | Header motif | Heading font |
|---|---|---|---|
| `rch` | The Royal Children's Hospital Melbourne | Pinstripes, with a four-colour line beneath the band | Figtree |
| `mch` | Monash Children's Hospital | Dots | Public Sans |
| `neutral` | None; a site or app shows this pack until it chooses another | Plain | The device's own system font |

Body text in every pack is set in Atkinson Hyperlegible Next.

## The pages

[What a pack holds](what-a-pack-holds.md) lists the files in a pack, the
colours each one sets, and the rules every pack must pass.
[Choosing a pack](choosing-a-pack.md) explains how a static site or an app
names its pack, and how a new version of the packs reaches it.
[Adding a pack](adding-a-pack.md) sets out how another organisation adds its
own pack, and the rule on real logos.

The [static site template](../site-template/_index.md) and the
[app template](../app-template/_index.md) describe the sites and apps that
use the packs.
