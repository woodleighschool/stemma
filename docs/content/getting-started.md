# Getting started

Create a private repository from the
[catalog template](https://github.com/woodleighschool/stemma-catalog-template)
and use the Stemma version pinned in its Mise configuration. The
[first plan](https://github.com/woodleighschool/stemma-catalog-template#first-plan)
packages a Help Desk shortcut from a local file and works offline after setup.

The walkthrough below starts with an empty repository and a Chrome installer.

## Install Stemma

Install a binary for your runner's operating system and architecture from
[Releases](https://github.com/woodleighschool/stemma/releases), and put `stemma`
(`stemma.exe` on Windows) on your `PATH`. To use the current source checkout, see
[development](development.md).

A catalog repository can pin the release with [Mise](https://mise.jdx.dev) instead,
so local runs and CI install the same verified binary:

```sh
mise use github:woodleighschool/stemma
mise lock
```

Commit the Mise configuration and `mise.lock`.

The runner is the computer executing Stemma. It can prepare software for a different
operating system; see [runtime requirements](limitations.md).

## Create a catalog

Prepare Chrome for a local Munki repository without service credentials or
installing Chrome on the runner. For Windows and Intune, use the same command
sequence with the [Intune example](intune-windows.md).

Create a directory and initialise Git:

```sh
mkdir my-catalog
cd my-catalog
git init
mkdir software
```

Save this as `stemma.yaml`:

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

Save this as `software/chrome.yaml`:

```yaml
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata:
  name: chrome
spec:
  source:
    url: https://dl.google.com/dl/chrome/mac/universal/stable/gcem/GoogleChrome.pkg
  application:
    bundle_id: com.google.Chrome
  destinations:
    munki:
      pkginfo:
        catalogs:
          - testing
        description: Google Chrome.
```

Add `munki-repo/` to `.gitignore`; it will contain this walkthrough's published
repository. Downloads and prepared artifacts use the system's user cache directory
by default. See [cache and offline runs](sources.md#cache-and-offline-runs) for
inspection and overrides.

## Prepare and review

Run from the catalog:

```sh
stemma validate
stemma update
git diff -- stemma.lock
stemma prepare
stemma plan
```

`validate` checks the documents and operation contracts without credentials or
downloads. `update` downloads the installer and writes its lock document under
`stemma.lock/`. A new document is untracked: open it directly as well as checking
`git status`. `prepare` builds what the lock pins and inspects it.

`plan` reads the destination and reports the changes it would make. It can fetch
locked inputs into an empty cache, but does not write to the destination. It is the
dry run.

The selected bundle supplies application metadata. You do not need to repeat its
version and bundle identifier as separate extraction steps.

Commit `stemma.yaml`, `software/` and `stemma.lock/` when the inputs are right.

## Publish

```sh
stemma apply
```

For this example, publication writes pkginfo, installer content and catalogs under
`munki-repo/`. It does not enrol or target a device. Publishing to an existing
repository can affect clients already using it; destination configuration defines
that behaviour.

Run `stemma plan` again to see whether anything remains to reconcile. `apply`
re-reads destination state; it does not replay a saved plan.

## Pick up a new version

```sh
stemma update MacSoftware/chrome
stemma prepare MacSoftware/chrome
git diff -- stemma.lock
stemma plan MacSoftware/chrome
```

`update` checks upstream again and records what it finds. Review and commit the
new lock before applying. See [sources and updates](sources.md)
for local changes, cold caches and URLs whose content changes in place.
