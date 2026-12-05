---
title: Choosing a pack
summary: How a static site or an app names its pack, what happens when the name is wrong, and how a new version of the packs reaches it.
weight: 2
lastmod: 2026-12-05
---

A site or an app names its pack once, in its own settings, and takes
everything else from the shared repository. Neither copies an
organisation's logo or colours into its own code.

## A static site

A site made from the [static site template](../site-template/_index.md)
names its pack with the `brand` setting in its `site.yaml`, as `rch`, `mch`
or `neutral`. A site that names no pack shows the neutral one. The site
imports the brands repository as a Hugo module and keeps a copy of it in the
site's `_vendor/` folder, so that the server that builds the site needs
neither Go nor a network connection to fetch it. If the named pack is not in
that copy, the build stops with an error, and the live site stays as it was.

The site draws its header band from the pack, and can mark each section with
one of the pack's section colours.

## An app

An app made from the [app template](../app-template/_index.md) names its
pack with the `pack` setting in its `brand/brand.yaml`. When the setting is
empty, the app uses its own five-colour palette instead. Running
`make generate` writes the app's stylesheet from the pack and copies the
pack's heading font into the app. The app's checks fail if the stylesheet in
the repository differs from a fresh generation, so the author commits the
result. A pack name that does not exist stops `make generate`, and stops the
app at start, rather than quietly showing the neutral pack.

## When a pack changes

A change to a pack reaches a site or app only through a new tagged release
of the brands repository. Renovate, the bot that proposes dependency
updates, then opens a pull request in each site and app that uses the packs.
Once someone merges that pull request, a site refreshes its vendored copy
with `make brands`, and an app regenerates its stylesheet with
`make generate`. Each site or app therefore changes its look only when its
own repository records the change.
