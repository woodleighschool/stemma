---
name: stemma-catalog
description: Create, maintain or review a Stemma software catalog, including vendor source discovery, resource composition, artifact inspection and resolver gaps.
---

# Stemma catalog

Check the catalog's `AGENTS.md` and nearby resources for supported platforms, layout, naming,
audiences, categories and defaults. Treat examples in this skill as illustrations.

## Work from the request

Read the Project when it exists. Establish the product, edition, release channel, architecture
and installation behaviour. Resolve ordinary choices from evidence. Ask when the remaining
alternatives would deliver different products or policies.

Use the catalog's pinned Stemma version when available. If a lock format is unsupported,
check the active version before refreshing inputs. An update can select newer releases.

Use the CLI's help and schema or MCP `describe` to discover supported fields.
Run `stemma schema --builtins --output-file -` without a Project. Inside a catalog, omit
`--builtins` to include the Project's plugins. `stemma validate` checks destination names and
metadata against the Project.
See [behaviour.md](references/behaviour.md) for command, lock and expression semantics.

## Find and describe the software

Use [discovery.md](references/discovery.md) to choose a source that follows the intended release
and preserves installation behaviour. Check vendor documentation and artifacts to confirm what
ships. AutoPkg and other community automation can reveal discovery and deployment mechanisms.

Use [documents.md](references/documents.md) for composition and detection, and
[templates.md](references/templates.md) for source and packaging examples. Add only the
components, plugins and destinations the catalog needs. Inspect inputs before writing
expressions that depend on their facts.

When existing operations cannot express the request, use
[plugin-gaps.md](references/plugin-gaps.md) to identify the missing contract. A catalog workaround
should not disguise a Stemma defect or replace the requested product with an easier download.

## Verify the affected behaviour

- `stemma update Kind/name` resolves and locks sources. Review the resulting changes. An
  update-only request can finish here. Batch independent lookups and resource selectors when useful.
- For new software or changed signing expectations, use `stemma signature Kind/name` and declare
  the reviewed signer or unsigned observations. `stemma prepare Kind/name --json` verifies the
  locked input, prepares it and reports publication metadata without connecting to destinations.
  MCP `prepare` can trial a draft and derive signing expectations without writing its input lock.
- Check what the installer delivers, how the destination detects its presence and version, and
  how removal works. Preparation inspects contents without running installer hooks. Extract a
  declared icon with `stemma icon Kind/name` when artwork is needed.
- Format changed files and run `stemma validate`. For acquisition or packaging changes,
  `stemma prepare --changed-since REV` or MCP `check` with `since: REV` uses the actual comparison
  revision. These skip profiled and suspended resources by default and do not select metadata-only
  changes. Prepare those items by name to check their previews.

`plan` reads live destinations. `apply` and `reconcile` publish. A request to prepare or review
a catalog does not authorize publication.

Report the delivery and source choices, meaningful verification and unresolved behaviour.
For batches, include versions or digests when they explain a change. Report failed checks with
the operation and error.
