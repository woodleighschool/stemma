# Automating updates

`stemma reconcile` reconciles the Git-backed project you run it inside: it
publishes the reviewed branch and proposes lock updates as pull requests, in one
finite run with no service behind it. A scheduler invokes it, whether a
Kubernetes CronJob, a systemd timer, a CI schedule or a person at a terminal.
The reviewed branch stays the only source of truth; the command never resolves
newer releases while publishing.

```sh
cd catalog
stemma reconcile
```

`--root` and `--config` select another project the same way they do for every
command.

## Catalog visibility

The catalog, lock history and review branches reveal software names, intended
versions, audiences and update timing. They do not establish what a particular
device has installed. Keep the operational repository private when those
details are internal. Publish examples separately without deployment selectors
or internal endpoints.

## Four layers

1. **The checkout selects the Git repository.** The project's checkout must be
   a clone with history. Its `origin` remote is the repository, and the branch
   `origin/HEAD` points at is the reviewed branch. Nothing in the project says
   where the repository lives.
2. **`stemma.yaml` selects the project and its source-control provider.**
   `spec.reconcile.source_control` names the host that reviews proposals and
   records publication, with the provider's own connection settings.
3. **The environment supplies referenced secrets.** Settings use the same
   `{{ env.VARIABLE }}` expressions as destinations, plus `STEMMA_CACHE_DIR` and
   `STEMMA_STATE_DIR` for the cache and state locations. The environment
   supplies values; it never configures the provider by itself.
4. **The scheduler supplies the checkout, storage, timing and resources.** It
   gets the repository onto disk, mounts the cache and state, and runs the
   command.

## What a run does

1. **Fetch.** Fetch the reviewed branch and every `stemma/` branch from origin.
   The working tree is never touched; the reviewed commit and every proposal
   are checked out into temporary directories.
2. **Apply.** When the reviewed commit differs from the last one applied in full,
   run frozen `apply` without selectors and record the result as the
   `stemma/apply` commit status. Each resource reuses cached inputs or
   acquires them from their locked origins before its destinations are
   written. Missing or stale lock entries, unavailable content, or content that
   differs from the reviewed identity fail that resource and block consumers of its outputs; independent resources still
   publish. The applied marker moves only when the whole apply succeeded; a
   partial apply is retried next run.
3. **Update.** Resolve the inputs of the same resources once and compare them
   with the lock. A resource whose content changed gets its own
   `stemma/Kind/name` branch. Every difference that keeps the reviewed content
   shares the `stemma/refresh-locks` branch: entries whose metadata, declaration
   or resolver changed, and entries of resources the catalog no longer declares.
   A branch is regenerated from the reviewed commit with only its own lock
   entries changed. Its resources and every resource consuming their outputs
   are planned once against that exact proposal lock. Planning acquires locked
   inputs as needed, prepares artifacts and compares destinations without writing
   them. Other resources retain their reviewed inputs and plugins. The commit
   is pushed with a lease, the pull request is opened or updated with a summary
   of the lock change and what merging does to each destination, and the plan's
   outcome becomes the `stemma/plan` commit status. A failed plan still creates
   or updates the proposal with a failing status and a safe summary; detailed
   failures remain in the run report.

Both phases start from the reviewed commit's project and lock. When either
does not load, neither phase runs: the run fails with that one error, and the
commit's `stemma/apply` status fails unless the commit was already applied. A
missing lock loads; the update phase proposes one. Past that point the
phases fail independently. A stale lock on the reviewed branch fails apply
loudly while the update phase still proposes the fix; the exit status is nonzero
when either phase failed. Pull requests and commit statuses name resources,
destinations and fields without values or error text; the run's report holds
the detail.

Further behaviour of the update phase:

- The lock refresh gives a row to each resource the reviewed branch cannot apply
  until it merges, each one whose merge changes a destination and each one that
  failed to plan. It lists the others by name.
- A [suspended](catalogs.md#suspend-a-resource) resource keeps its reviewed lock
  entries and is neither applied nor proposed; run it locally with a selector.
- A resource in a [profile](catalogs.md#group-opt-in-work-in-profiles) is treated
  the same way unless a resource outside every profile consumes its outputs; run
  it with its profile where that work happens.
- A proposal a person closed without merging stays declined until an entry it
  proposes changes.
- Branches that no longer propose anything, including merged ones, are closed
  and deleted.
- A resource that fails to resolve is reported and its own proposal is left as
  it is; the lock refresh continues without it. Consumers of its outputs are
  reported as blocked and retain their proposals too. Successful independent
  resources still get update proposals.
- Plugins load from the reviewed lock, and reconcile never changes their
  entries. A plugin that does not load fails the phases that use it; fix its
  entry with `stemma plugins update` and commit the result. A plugin has to be
  reachable from a fresh checkout: an image, or a tracked path.

## Ownership

A branch stays managed while it is exactly one commit ahead of the reviewed
branch, that commit carries the trailer `Stemma-Managed: reconcile/v1`, and it was
created by the identity the provider derives for its credentials:
the App's bot user, or the token's user, under the host's noreply address. Push
your own commit to take a proposal over: the command never rewrites, closes or
deletes it afterwards. Every push and deletion carries a lease against the tip
the run observed.

## Source control

The Project declares the provider. GitHub and GitHub Enterprise Server are
supported; the API endpoint follows the origin's host.

```yaml
spec:
  reconcile:
    source_control:
      type: github
      config:
        client_id: "{{ env.GITHUB_APP_CLIENT_ID }}"
        installation_id: 12345678
        private_key: "{{ env.GITHUB_APP_PRIVATE_KEY }}"
```

| Setting                                       | Purpose                                                                                                                                                                       |
| --------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `client_id`, `installation_id`, `private_key` | A GitHub App: its client ID, the numeric ID of its installation on the repository's owner and the PEM key GitHub issued. Installation tokens are reused and renewed as needed |
| `token`                                       | A personal access token used instead of an App                                                                                                                                |

The App or token needs contents and pull request write access and commit status
write access. An HTTPS origin is fetched and pushed with the same token; an SSH
origin uses the SSH agent. Locally, a personal token and your usual remote are
enough.

For a github.com origin, release discovery also uses the App's installation
token when the source has no `token` and neither `GH_TOKEN` nor `GITHUB_TOKEN` is
set. This includes public upstream repositories outside the App's installation.
The same token source serves the whole run and renews expired tokens before
lookups. Authentication failures are reported without retrying anonymously.
App tokens never accompany artifact downloads. GitHub Enterprise App tokens
and source-control personal tokens are not used for github.com release discovery.

## Cache and state

The cache defaults to the system's user cache directory; `STEMMA_CACHE_DIR` or
`--cache-dir` overrides it. It is disposable and shared by the reviewed branch and every proposal;
proposal planning and publication reuse verified inputs and prepared artifacts.
The invocation maintains the cache once around the whole run; no separate cleanup
job is needed. `STEMMA_CACHE_MAX_SIZE` / `--cache-max-size` sets the soft budget
(default `32GiB`, `0` disables eviction), with 24-hour recent-use protection.
See [cache and offline runs](sources.md#cache-and-offline-runs).
Cache warmth is not part of review approval: the reviewed lock determines which
content publication may use. The state directory holds the applied marker
(`reconcile.json`) and an exclusive run lock (`reconcile.lock`). It defaults to `.stemma/state` under the
project root; `STEMMA_STATE_DIR` or `reconcile --state-dir` overrides it. Ignore
`.stemma/` in Git when using this default. Losing the marker repeats one apply, which
converges on what the destinations already hold. To take over by hand, stop the
schedule and run `stemma apply` from any checkout.

A fresh cache needs no warm-up command. Publication fetches missing inputs from
their recorded locked origins and rejects content that differs from the
reviewed identity. If historical content is no longer available, publication
fails for the affected resource; discovery can independently propose newer
content for review. Acquisition never repairs missing or stale lock entries.

The marker tracks the reviewed commit. After rotating a value used in a package
or metadata, or to correct destination drift, run `stemma reconcile --reapply`
once with the same state directory. This retires the previous success before
publication, so a failure or interruption is retried on the next ordinary run.
A new apply sets a pending commit status. A failed apply stays red through
retries until the whole catalog succeeds.
Standalone commands still support `--offline` when cached acquisition is required.

## Scheduling

Exit `2` means the reviewed commit is applied and only the update phase failed.
Alert separately on those failures so a vendor outage is distinguishable from
a failed deployment. Other failures exit `1` and interruption exits `130`.
Monitor the time since the last successful run too.

Use a finite scheduled job. On Kubernetes, set `concurrencyPolicy: Forbid` and
bound the job with `activeDeadlineSeconds`. Manual and scheduled jobs must use
the same state volume with working file locks. An overlapping run exits before
fetching the reviewed branch.

Clone the catalog into disposable space. Persist `STEMMA_CACHE_DIR` for reuse
and `STEMMA_STATE_DIR` for the marker and run lock. The cache needs space for
installers. The state directory is small.

Supply the variables referenced in `stemma.yaml` from the scheduler's secret
store. Use `GH_TOKEN` or `GITHUB_TOKEN` for authenticated release discovery
when no github.com App is configured, or to override its credential.
