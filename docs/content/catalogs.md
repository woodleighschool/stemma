# Starting a Catalog

Keep shared settings in the `stemma.yaml` Project at the root of the catalog. Import software definitions and builds from there. An item can use a named destination without repeating its connection details.

Start with the [catalog template](https://github.com/woodleighschool/stemma-catalog-template) or [create a catalog from scratch](getting-started.md). The template pins the CLI and the Downloads plugin. Keep the [definitions](https://github.com/woodleighschool/stemma-catalog-template/tree/main/software) you need, run `stemma update` and commit `stemma.lock/` with them.

For other installers, adapt a [source or packaging example](https://github.com/woodleighschool/stemma/blob/main/skills/stemma-catalog/references/templates.md).

A catalog's Git history can reveal which versions you intend to deploy, when and to whom. Keep it private if those details are internal. Use device inventory to check what was installed.

## Pinning the CLI Version

To run the same release locally and in CI, use [mise](https://mise.jdx.dev/) in the catalog directory and commit its configuration and `mise.lock`.

```sh
mise use github:woodleighschool/stemma
mise lock
```

## Files & Identities

Keep related definitions and their assets together. For example:

```text
stemma.yaml
stemma.lock/
  MacSoftware/
    chrome.yaml
icons/
  chrome.png
software/
  chrome.yaml
  fonts/
    buildmacpkg.yaml
    macsoftware.yaml
    Fonts/
```

Every path or glob in `spec.imports` must match a file. Relative asset paths start at the document that refers to them. Absolute paths refer to the machine running Stemma. For [icons](mac-software.md#icons), `icon: chrome` selects `icons/chrome.png`.

Each document needs `apiVersion`, `kind`, `metadata.name` and `spec`. Kinds are case-sensitive. Use `kind: MacSoftware` even if the file is named `macsoftware.yaml`.

Use `---` to keep the Mac and Windows definitions for a product in the same file.

```yaml
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata:
  name: chrome
spec:
  source:
    url: https://dl.google.com/dl/chrome/mac/universal/stable/gcem/GoogleChrome.pkg
  signatures:
    - signer: apple:developer-id:EQHXZ8M8AV
  application:
    bundle_id: com.google.Chrome
  destinations:
    munki:
      pkginfo:
        description: Google Chrome.
---
apiVersion: stemma/v1alpha1
kind: WindowsSoftware
metadata:
  name: chrome
spec:
  extends: windows-win32
  source:
    url: https://dl.google.com/dl/chrome/install/googlechromestandaloneenterprise64.msi
  destinations:
    intune:
      description: Google Chrome.
```

This uses the `munki` connection from [getting started](getting-started.md) and the
`intune` connection and `windows-win32` component from [Windows Apps in Intune](intune-windows.md).

A resource's identity is `apiVersion/kind/name`, independent of its filename or
native destination name. Mac and Windows documents can share a name, including on
the same connection. Each destination owns its native publication identity.

## Resource & Publication Dependencies {/* #two-dependency-graphs */}

Resource-output dependencies, such as `source.resource`, consume another resource's
immutable output. They order preparation and include the producer when selecting a
consumer. `output` selects the artifact and defaults to `installer`.

Publication relationships, such as Munki `requires` / `update_for` and Intune
`dependencies` / `supersedes`, refer to another resource's publication on the same
named destination connection. They order selected publications without selecting or
mutating unselected peers. An unselected peer contributes its declared destination
metadata so the destination can find an existing publication.

Both use an explicit `kind` and `name`; `apiVersion` defaults to
`stemma/v1alpha1`. Publication references have no `output`. Missing resources,
missing publications on the named connection and publication cycles are errors.
See [publication relationships](publishing.md#publication-relationships).

## Resource Kinds

| Kind                                     | Use it for                                                                                  |
| ---------------------------------------- | ------------------------------------------------------------------------------------------- |
| [`MacSoftware`](mac-software.md)         | A vendor installer or application, or a source-free native deployment such as Munki `nopkg` |
| [`WindowsSoftware`](windows-software.md) | An existing vendor MSI, EXE or setup directory and its destination settings                 |
| [`BuildMacPkg`](building-packages.md)    | Constructing a package from declared files, directories and installer scripts               |

A build reference selects an artifact, not an installed application dependency.
For example, a `MacSoftware` source can reference the `installer` output of a
`BuildMacPkg`. Intune dependencies instead connect native app objects. See
[building packages](building-packages.md) and [publishing](publishing.md).

## Shared Defaults (Components)

Project components contain reusable spec values:

```yaml
spec:
  components:
    mac-software:
      destinations:
        munki:
          pkginfo:
            catalogs:
              - testing
          retention:
            keep: 1
```

A resource uses `spec.extends: mac-software`. Maps merge recursively; supplied
lists and explicit nulls replace inherited values. A component is optional. Keep
values in the individual document when sharing them would obscure the app's intent.
Within one document, YAML anchors and aliases repeat a value, such as a publisher
name used for both `publisher: &publisher Vendor` and `developer: *publisher`.

## Profiles {/* #group-opt-in-work-in-profiles */}

Some resources run on one prepared machine or on their own schedule, such as
applications captured from a Mac that has them installed. Name the workload they
belong to with `profiles` beside `metadata`:

```yaml
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata:
  name: pages
profiles:
  - apple-apps
spec:
  source:
    path: /Applications/Pages.app
```

Runs without selectors process the resources that declare no profile.
`--profile` processes the resources in that profile instead, and repeating it
adds profiles:

```sh
stemma update
stemma apply

stemma update --profile apple-apps
stemma apply --profile apple-apps

stemma apply MacSoftware/pages
```

A selector runs a profiled resource by name. Any run also prepares the builds its
resources reference, whatever profiles those builds declare, so only the
resources you start from need the profile. A profiled resource keeps its reviewed
lock entries between its runs and is still checked by `stemma validate`;
[reconciliation](reconcile.md) skips it. `--profile` takes a name some resource
declares and cannot be combined with selectors.

## Suspending a Resource {/* #suspend-a-resource */}

Some resources need files the repository does not carry, such as licensed fonts
or a vendor package kept out of version control. Declare them and set
`suspend: true` beside `metadata`:

```yaml
apiVersion: stemma/v1alpha1
kind: BuildMacPkg
metadata:
  name: fonts
suspend: true
spec:
  inputs:
    fonts:
      path: Fonts
  package:
    identifier: edu.example.fonts
    version: "1.0"
  payload:
    /Library/Fonts:
      $input: fonts
```

A suspended resource keeps its reviewed lock entries and is still checked by
`stemma validate`, but runs without selectors, runs of its profiles and
[reconciliation](reconcile.md) skip it. On a machine
holding the files, `stemma apply MacSoftware/fonts` runs it together with the
builds it references. A resource that is not suspended cannot consume a suspended
resource's outputs: suspend both and select the consumer.

## Expressions & Editor Support

Use [expressions](expressions.md) for environment values and inspected metadata:
`client_secret: "{{ env.INTUNE_CLIENT_SECRET }}"`. Stemma reads the process
environment when a command uses the value; it does not source `.env`. Expressions
can fill a whole value or interpolate into text. Document identities, mapping keys and resource references
remain literal.

The [default schema](https://woodleighschool.github.io/stemma/stemma.schema.json)
describes built-in operations and accepts arbitrary destination names. Generate a
schema from the local registry to include installed plugin contracts:

```sh
stemma schema --offline --output-file stemma.schema.json
```

Track the generated file in the catalog and head each document with a YAML
language-server modeline using its raw repository URL:

```yaml
---
# yaml-language-server: $schema=https://raw.githubusercontent.com/OWNER/CATALOG/main/stemma.schema.json
apiVersion: stemma/v1alpha1
kind: BuildMacPkg
# ...
---
# yaml-language-server: $schema=https://raw.githubusercontent.com/OWNER/CATALOG/main/stemma.schema.json
apiVersion: stemma/v1alpha1
kind: MacSoftware
# ...
```

The language server applies a modeline to one document, so a file holding several
repeats it after each `---`. A comment above a `---` belongs to the document
before it.

For agents, [`stemma mcp`](commands.md#mcp-server) exposes the same contracts through
its `describe` tool, including field descriptions from built-ins and plugins.

Regenerate the editor schema when operation or plugin contracts change. Destination
connection names and settings do not shape the schema. `stemma validate` checks
that each referenced destination exists and its metadata matches the configured
operation.
`--output-file` is required; use `--output-file -` to print JSON to stdout. Schema generation does not need destination
credentials or acquire software, but OCI plugin bundles must already be cached
when using `--offline`. Go validation also checks semantic rules that are broader
in the editor schema, such as valid Microsoft product/channel combinations.
