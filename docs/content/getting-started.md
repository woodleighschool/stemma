# Getting Started

Publish Google Chrome to a local Munki repository from an empty catalog. Stemma checks the installer's signature without installing Chrome.

To start with existing definitions, use the [catalog template](https://github.com/woodleighschool/stemma-catalog-template#first-plan).

## Installation

Download [Stemma](https://github.com/woodleighschool/stemma/releases/latest) for the computer running these commands and put `stemma` (`stemma.exe` on Windows) on your `PATH`. The [host](limitations.md) can run macOS, Linux or Windows.

## Creating a Catalog

```sh
mkdir my-catalog
cd my-catalog
git init
mkdir software
```

Ignore the local working directory and the repository you'll publish to. Save these lines in `.gitignore`.

```text
.stemma/
munki-repo/
```

In `stemma.yaml`, name the local repository and tell Stemma where to find software definitions.

```yaml
apiVersion: stemma/v1alpha1
kind: Project
metadata:
  name: my-catalog
spec:
  imports:
    - software/**/*.yaml
  destinations:
    munki:
      operation: munki
      config:
        path: munki-repo
```

In `software/chrome.yaml`, select Chrome by bundle ID and require the installer to match [Google's Developer ID team](https://chromium.googlesource.com/chromium/src/+/refs/tags/127.0.6503.1/chrome/updater/branding.gni). The package will go in Munki's `testing` catalog.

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
        catalogs:
          - testing
        description: Google Chrome.
```

## Reviewing the Installer

```sh
stemma validate
stemma update
git status --short
```

`validate` checks the definitions. `update` downloads the installer and writes `stemma.lock/MacSoftware/chrome.yaml`. Open the file to review the source and checksum. It is new, so `git diff` won't show it yet.

```sh
stemma prepare
stemma plan
```

`prepare` inspects the locked installer and checks the [signature](mac-software.md#signature). The plan should show 1 new item in `testing`. The `munki-repo/` directory should still be absent.

Commit `.gitignore`, `stemma.yaml`, `software/` and `stemma.lock/` once you've reviewed the input.

## Publishing to Munki

```sh
stemma apply
stemma plan
```

`apply` checks the destination again. Under `munki-repo/` you'll find the installer in `pkgs/`, its metadata in `pkgsinfo/` and the `testing` catalog in `catalogs/`. The second plan should show no changes.

This repository has no clients. Publishing to an existing Munki repository can affect the Macs that use it.

## Updating Chrome

```sh
stemma update MacSoftware/chrome
git diff -- stemma.lock
stemma plan MacSoftware/chrome
```

Review and commit the lock change before running `stemma apply`. If the download URL stays the same, [the lock](sources.md) still records whether the contents changed.

For Windows, use the same commands with the [Intune example](intune-windows.md) and its resource name.
