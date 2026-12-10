# Local Label collection trial

From the Label checkout, run `go run ./cmd/showcase` and open
http://127.0.0.1:8768/ on the same computer. The viewer binds loopback only,
uses synthetic content, reads embedded assets and writes no user data. It is a
local development tool, not a production deployment or an accepted app pattern.

Six candidates are offered: Sailcloth, Chartroom, Helm, Harbour Glass,
Drydock and Atlas. Neutral and Example remain starter packs. Helm replaces the earlier Datasheet candidate; Drydock and Atlas began as
Fieldwork and Folio. The design-stage names have no compatibility aliases. All
need review in the intended task, and Harbour Glass retains its cheap-device
measurement requirement.

The viewer now follows [six design-language briefs](../../design-docs/design-languages.md),
with overview and detail screens for each, plus an Atlas reference library. It applies real pack tokens to distinct
compositions in `ui/languages.css`; their source comments cite the brief's decision
IDs. The scenes are experimental patterns, not an automatically supported Gas or
Block style-selection contract. All content is synthetic.

For explicit dark mode the local CSS handler changes the pack's dark media
condition to `all`; for the root preview URL it resolves the existing shared-font
import to its served location. Original generated pack CSS stays unchanged.
Pack and theme inputs are allowlisted. No CDN, remote fonts, runtime build tool
or framework is used.

With JavaScript, switching preserves the note and keyboard focus and updates a
shareable pack/theme/screen URL. Without JavaScript, ordinary links and the GET form
still work, but navigation clears the note. The note is never included in the
URL, persisted or sent. Changing language selects its task-specific synthetic example. Theme changes
keep that example and its screen.

## Design and review loop

Each direction has a [brief and review status](../../design-docs/pack-collection.md).
Use the same realistic records and states for comparison, then inspect a task
appropriate to that direction. Preserve first renders, independent findings and
the redesign. A local screenshot check and a passing pack contract are evidence
of implementation, not final visual acceptance or usability research.

For organisation/project ownership and how difficulties become issue drafts,
see [Adopting a style and learning from its use](../../design-docs/adoption-and-feedback.md).
