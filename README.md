# stemma 🌿

[![Release](https://img.shields.io/github/v/release/woodleighschool/stemma?display_name=tag&sort=semver)](https://github.com/woodleighschool/stemma/releases/latest)
[![CI](https://github.com/woodleighschool/stemma/actions/workflows/ci.yaml/badge.svg?branch=main)](https://github.com/woodleighschool/stemma/actions/workflows/ci.yaml)
[![Go](https://img.shields.io/github/go-mod/go-version/woodleighschool/stemma?logo=go)](go.mod)
[![License](https://img.shields.io/github/license/woodleighschool/stemma)](LICENSE)

Stemma can create and inspect macOS packages on Windows, Linux or macOS. The same runner can package Windows apps for Intune.

## 🚀 Usage

[Create a standalone package](https://woodleighschool.github.io/stemma/commands#standalone-packaging) or publish from a Git catalog to Munki, Woodstar, Intune or Jamf.

Start with the [catalog template](https://github.com/woodleighschool/stemma-catalog-template#first-plan) or [create a catalog from scratch](https://woodleighschool.github.io/stemma/getting-started). Both use a local Munki repository.

In an existing catalog, check for updates and preview what would change.

```sh
stemma update
stemma plan
```

Review new and changed files under `stemma.lock/`. Run `stemma apply` to publish those versions. It checks the destination again before writing.

See the [documentation](https://woodleighschool.github.io/stemma/) for supported formats, destinations, [plugins](https://woodleighschool.github.io/stemma/plugins) and [scheduled updates](https://woodleighschool.github.io/stemma/reconcile). The [catalog skill](skills/stemma-catalog/SKILL.md) helps coding agents write and check software definitions.

## 🧑‍💻 Development

```sh
mise install
mise run build
```

See [development](https://woodleighschool.github.io/stemma/development) for tests, schema generation and the docs preview.

## 🙏 Credits

- [WrapTune-MacOS](https://github.com/thefinder808/WrapTune-MacOS) - Windows packaging and verification reference
- [Fleet](https://github.com/fleetdm/fleet) - XAR package writer
- [mholt/archives](https://github.com/mholt/archives) - Archive handling
- [AutoPkg](https://github.com/autopkg/autopkg) - Packaging workflows
