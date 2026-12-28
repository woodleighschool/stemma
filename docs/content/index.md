---
slug: /
description: Create and inspect packages for macOS and Windows on a single runner and publish them from a Git catalog.
---

# Stemma

Stemma can create and inspect macOS packages on Windows or wrap a Windows app for Intune on macOS. A Linux runner can do both.

Use the [standalone commands](commands.md#standalone-packaging) to create a `.pkg` or `.intunewin`, or publish from a Git catalog to Munki, Woodstar, Intune or Jamf.

[Prepare Google Chrome for a local Munki repository](getting-started.md) or [start with the catalog template](https://github.com/woodleighschool/stemma-catalog-template#first-plan).

## Catalogs

A [catalog](catalogs.md) is a Git repository. For a vendor installer, describe where to get it and how to deploy it in a [MacSoftware](mac-software.md) or [WindowsSoftware](windows-software.md) document. Keep shared connections in `stemma.yaml`.

`stemma update` records the selected inputs under `stemma.lock/`. Commit those files with the software definitions so another machine can prepare the same versions. Downloaded installers stay in the [cache](sources.md#cache-and-offline-runs).

## Publishing Updates

`stemma plan` reads each [destination](publishing.md) and shows what would change. `stemma apply` checks again and publishes the locked versions. You can retry a failed destination independently.

To automate updates, schedule [`stemma reconcile`](reconcile.md). It publishes the reviewed branch and proposes new versions in pull requests.

## Moving from AutoPkg

A [recipe](https://github.com/autopkg/autopkg/wiki) that downloads an application, extracts its version and imports it into Munki usually fits in 1 `MacSoftware` document. Use a separate [BuildMacPkg](building-packages.md) when you need to build the installer yourself.

| In AutoPkg                            | In Stemma                                               |
| ------------------------------------- | ------------------------------------------------------- |
| Recipe repository                     | Catalog with a Project, software definitions and assets |
| Download recipe and version discovery | [Source](sources.md) and lock entry                     |
| Application inspection                | Selected application and its derived metadata           |
| Munki import recipe                   | Munki pkginfo on `MacSoftware`                          |
| Shared inputs and overrides           | Components and explicit values                          |
| Custom processors                     | [Plugins](plugins.md) for operations and resource kinds |
