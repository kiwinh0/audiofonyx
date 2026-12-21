# Release workflow study

Reviewed 2026-12-21. This is a technical comparison and a proposed release
process, not a publication instruction. It does not create a tag, release,
registry package, credential or deployment.

## Reference actually inspected

The reference is Lastboard v1.12.1, commit
`d5a1ec67040c0148e0e09c4759303334b027a1ea`. See [ADR 0014](adr/0014-lastboard-distribution-reference.md).
The full release preparation script (591 lines), Linux installer (568), signing
command (118), and all four workflow files at that revision were reviewed.
The three support workflows were also checked against the public `main`
copies. The checked release workflow, Dockerfile and Compose files match
their `main` counterparts. These are upstream examples, not code imported
into Audiofonyx.

| Lastboard file | Whole-file behavior | What Audiofonyx should take |
| --- | --- | --- |
| [scripts/release.sh](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/scripts/release.sh) | Checks branch, tree and tag; runs a preflight; determines channel/version; updates version metadata; writes notes for the tag; a stable collects changes since the previous stable into `CHANGELOG.md`. Curated notes take precedence. It commits, tags, pushes and removes the notes from the branch after the push. | Keep an explicit version/channel, preflight, curated notes and stable changelog. Make Audiofonyx's dry run strictly read-only; handle the first release with no preceding tag; do not copy automatic push, hard reset, or cleanup commits. Do not scatter version strings: package builds already receive their version from the release tag. |
| [CI](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/.forgejo/workflows/ci.yml) | Push/PR checks, exclusions and concurrency; pinned tools and cache; frontend, backend, dependency advisories, build, and startup smoke test. Race tests run before release instead of on each Forgejo push. | Keep project-related Go/Svelte checks and a startup smoke test. Cancel superseded runs; build the frontend once per release. Do not copy Forgejo-specific optimizations or skip protections based on commit-message prefixes. |
| [Release workflow](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/.forgejo/workflows/release.yml) | Triggered by a tag; builds AMD64/ARM64 once, signs checksums, builds the image from the same binaries, uploads all assets to a draft, publishes it and checks completeness/channel. Then requests the pruning and site jobs. | Reuse the same signed native artifacts for the image. Keep the draft and publish/registry operations explicitly approved. Do not replace assets of an already-distributed version. Do not move stable `latest` for prereleases. |
| [Pruning](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/.forgejo/workflows/prune-releases.yml) | Manually runnable with dry-run default; the upstream release workflow requests a live prune after publication. Deletes older prerelease tags/releases/images, and removes assets from older stable entries. | Do not enable it. Retain prior signed packages for rollback, and set short retention on transient Actions job artifacts instead. Consider an audited dry-run policy separately if storage ever becomes material. |
| [Site rebuild](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/.forgejo/workflows/site-rebuild.yml) | Runs after relevant documentation pushes or publication, then requests a rebuild via an explicitly trusted SSH host. Uses its own deploy secrets. | Not needed for repository Markdown. Do not add a remote host, an SSH key, or any dependency on another service. |
| [Linux installer](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/install.sh) and [web update guide](https://codigosh.com/docs/lastboard/getting-started/updating/) | Setup questions, persisted configuration, signed package verification, startup checks, database preservation, and separate native/container behavior. The update dialog follows the operation and checks the new server after restart. | Keep the user-visible stages and signed verification. Use Audiofonyx's unprivileged setup, exact trusted HTTPS proxy settings and managed launcher, not upstream's systemd or purge paths. Containers remain externally updated. |

## Recommended Audiofonyx release sequence

1. **Prepare locally.** A release command should take the explicit version
   and title, reject a dirty tree and a duplicate tag, run the preflight, show
   the proposed changes, stage only named files and create nothing on the remote.
   Recommend a true dry run before approval. Publish English user-facing notes;
   for a first release, use curated initial notes instead of dumping the full
   commit history. Add stable entries to `CHANGELOG.md`; beta notes stay with
   their release. Keep reviewed tag notes reproducible from the tagged tree.
2. **Approve source and tag separately from publication.** The tag must match the
   reviewed `main` commit. A manual release workflow can build and sign the
   two binaries and assemble the draft. Separate signing credentials from read-only
   tests. Validate the public key being shipped independently before publication.
3. **Review and publish.** Keep the draft invisible until signatures, metadata and
   both architectures are present. A separate authorized registry operation can
   package those exact signed executables. Depending on the ordering chosen,
   stage and test the image before adverting both distribution paths. Do not assume
   one workflow's `GITHUB_TOKEN` publication will automatically start another:
   use a callable job in the same explicitly approved pipeline or manual dispatch.
4. **Update through the intended route.** The native Bash installer selects a
   signed release from its chosen channel. Native web application runs only in an
   eligible managed installation; it must confirm the new version rather than
   treating an accepted job as a successful restart. For Compose an operator
   pulls and recreates the service; with Docker CLI, pulling alone does not replace
   the running container. The persistent data volume remains in place. A stable
   alias must not silently move to beta or to an older release.

## GitHub Free: what fits and what to avoid

- **Fits:** normal Linux GitHub-hosted runners for public-repository CI, manually
  prepared releases, and building/publishing the project's GHCR image. These
  are normal software production, testing and distribution uses. Linux standard
  runner usage is free for public repositories; Free has a standard runner
  concurrency limit (20 jobs) and a hosted job has a six-hour execution limit.
  This project needs far less than that, not a larger runner.
- **Plan separately:** temporary Actions artifact retention/storage and caches;
  these are not the same resource as release assets or a GHCR image. Free lists
  500 MB of included artifact storage and caches have a separate policy.
  Keep short-lived workflow artifacts only as long as needed. GitHub Releases
  supports up to 1,000 files per release, each smaller than 2 GiB. GitHub
  currently makes Container Registry storage and bandwidth free. A new
  package may require a separate visibility change before anonymous pulls work.
- **Security and approvals:** public Free repos support environment protection
  with required reviewers. Availability is not configuration: an administrator
  must set it up. Restrict signing and package publishing to the necessary jobs;
  prefer the repository token with scoped permissions over a personal token.
  Leave a manual pause before public effects if no separate eligible reviewer is
  configured. Never print or commit signing credentials.
- **Do not copy without a reason:** larger runners are billable even for public
  repositories. Skip the SSH website rebuild, automated destructive pruning,
  redundant cross-builds, and scheduled jobs unrelated to producing or
  maintaining Audiofonyx. GitHub's additional terms prohibit unrelated use of
  hosted runners and allow limits or restrictions; a public Free repo is not
  an exemption and no workflow can guarantee zero throttling or suspension.

### GitHub primary references

- [GitHub Actions billing](https://docs.github.com/en/billing/concepts/product-billing/github-actions)
  and [Actions limits](https://docs.github.com/en/actions/reference/limits).
- [About releases](https://docs.github.com/en/repositories/releasing-projects-on-github/about-releases),
  [GitHub Packages billing](https://docs.github.com/en/billing/concepts/product-billing/github-packages)
  and [package access and visibility](https://docs.github.com/en/packages/learn-github-packages/configuring-a-packages-access-control-and-visibility).
- [Environments and protection rules](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments),
  [repository workflow token behavior](https://docs.github.com/en/actions/concepts/security/github_token)
  and [Actions additional terms](https://docs.github.com/en/site-policy/github-terms/github-terms-for-additional-products-and-features).
