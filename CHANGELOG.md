# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

This file is not edited by hand. Every change writes its own fragment under
`.changes/unreleased/` with [chlog](https://github.com/luizjhonata/chlog), and a release compiles
the pending fragments into a version section here — so two branches each adding an entry no
longer touch the same lines, and a rebase that used to conflict on this file now conflicts on
nothing.

When a new release is proposed:

1. Create a new branch `bump/x.x.x` (this isn't a long-lived branch!!!);
2. The fragments pending under `.changes/unreleased/` are compiled into a version section by `chlog batch auto && chlog merge` (AutoBump does this for you — it reads the fragments directly);
3. Open a Pull Request with the bump version changes targeting the `main` branch;
4. When the Pull Request is merged, a new Git tag must be created using [GitHub environment](https://github.com/rios0rios0/versainit/tags).

Releases to productive environments should run from a tagged version.
Exceptions are acceptable depending on the circumstances (critical bug fixes that can be cherry-picked, etc.).

## [Unreleased]

## [0.12.1] - 2026-12-30

### Changed

- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.6.0` to `v0.7.0`, `github.com/rios0rios0/gitforge/v4` from `v4.10.0` to `v4.11.0`, `github.com/rios0rios0/langforge` from `v1.1.16` to `v1.2.0` and `gitlab.com/gitlab-org/api/client-go/v3` from `v3.70.1` to `v3.75.0`
- changed the imports and the module requirement of `github.com/google/go-github/v93` to `github.com/google/go-github/v94`

## [0.12.0] - 2026-12-23

### Added

- added `.github/CODEOWNERS` naming `@rios0rios0` the code owner of every path, so the code-owner review the default branch requires needs the owner's approval
- added `DEV_ATTESTATION`, the variable `dev self-update` reads, to `install.sh`: when neither `--attestation` nor `DEV_TOOLKIT_ATTESTATION` is set, it sets the build provenance check of the script too, so one variable sets both
- added a build provenance check to `install.sh`: when the GitHub CLI (`2.51.0` or later) is installed, `gh attestation verify` must prove, from the `attestation.jsonl` the release publishes, that the shared Go binary workflow of `rios0rios0/pipelines` built the archive from this repository on a GitHub-hosted runner, or nothing is installed; with such a `gh`, a release from `0.11.0` on whose `attestation.jsonl` cannot be downloaded is installed only when `gh` holds a token to verify the archive through the GitHub API, and `--attestation` (or `DEV_TOOLKIT_ATTESTATION`) sets what happens when `gh` cannot verify it: `auto`, the default, warns and relies on the checksum alone, `require` refuses, and `skip` never verifies

### Changed

- changed `install.sh` to install the downloaded archive only when its SHA-256 matches the `checksums.txt` published with the release, failing when it does not match, the release publishes no checksums, or no SHA-256 tool is available
- changed the Go module `github.com/rios0rios0/gitforge/v4` from `v4.9.4` to `v4.10.0`
- changed the Go module `gitlab.com/gitlab-org/api/client-go/v3` from `v3.69.0` to `v3.70.1`

### Fixed

- fixed `install.sh` failing with HTTP 403 when many installs shared one address, such as the jobs of a CI runner pool: it now finds the latest release on github.com instead of the GitHub REST API, whose anonymous limit is 60 requests an hour per address

## [0.11.0] - 2026-12-17

### Added

- added the `id-token: write` and `attestations: write` grants to the CI/CD workflow, so the shared Go binary pipeline attests the build provenance of each release's archives with GitHub artifact attestations, verifiable with `gh attestation verify <archive> --repo rios0rios0/dev-toolkit --signer-workflow rios0rios0/pipelines/.github/workflows/go-binary.yaml`
- added the build provenance check to `self-update`: from `0.11.0` on, `dev self-update` installs a release only once `gh attestation verify` proves that the Go binary workflow of `rios0rios0/pipelines` built it, from the `attestation.jsonl` of the release with no token, or through the GitHub API when `gh` holds one; `DEV_ATTESTATION` sets what happens when `gh` cannot verify it

### Changed

- changed the Go module `github.com/rios0rios0/cliforge` from `v0.5.6` to `v0.6.0`
- changed the Go modules `github.com/go-git/go-git/v5` from `v5.19.4` to `v5.19.5` and `gitlab.com/gitlab-org/api/client-go/v3` from `v3.68.0` to `v3.69.0`
- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.5` to `v0.5.6`, `github.com/rios0rios0/gitforge/v4` from `v4.9.3` to `v4.9.4` and `github.com/rios0rios0/langforge` from `v1.1.15` to `v1.1.16`

## [0.10.22] - 2026-12-16

### Changed

- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.4` to `v0.5.5`, `github.com/rios0rios0/gitforge/v4` from `v4.9.2` to `v4.9.3`, `github.com/rios0rios0/langforge` from `v1.1.14` to `v1.1.15`, `gitlab.com/gitlab-org/api/client-go/v3` from `v3.62.0` to `v3.68.0` and `golang.org/x/mod` from `v0.43.0` to `v0.44.0`
- changed the Go modules `golang.org/x/net` from `v0.63.0` to `v0.65.0` and `golang.org/x/sys` from `v0.50.0` to `v0.51.0`
- changed the Go version from `1.27.4` to `1.27.5`

## [0.10.21] - 2026-12-09

### Changed

- changed the Go modules `github.com/go-git/go-git/v5` from `v5.19.3` to `v5.19.4` and `github.com/pjbgf/sha1cd` from `v0.7.0` to `v0.8.0`
- changed the Go modules `github.com/rios0rios0/gitforge/v4` from `v4.9.1` to `v4.9.2`, `github.com/rios0rios0/langforge` from `v1.1.13` to `v1.1.14` and `gitlab.com/gitlab-org/api/client-go/v3` from `v3.59.0` to `v3.62.0`
- refreshed `AGENTS.md`, `.github/copilot-instructions.md`, `.github/skills/code-review/SKILL.md` and `CONTRIBUTING.md` to name `repo.SSHPreflightHost` as what `gist clone` reuses, list `GH_TOKEN` before `GITHUB_TOKEN`, fix the Git Flow guide link and drop capitalised pressure wording
- updated the shared ignore rules of `rios0rios0/pipelines` in `.gitignore`

## [0.10.20] - 2026-12-02

### Changed

- changed the Go modules `github.com/rios0rios0/gitforge/v4` from `v4.9.0` to `v4.9.1` and `gitlab.com/gitlab-org/api/client-go/v3` from `v3.56.1` to `v3.59.0`

## [0.10.19] - 2026-11-25

### Changed

- changed `dev repo clone`, `dev repo fork-sync`, `dev repo mirror` and `dev gist clone` to log at info where their provider credential came from, such as the `GH_TOKEN` environment variable or the `gh` CLI, never the token itself, so the identity a discovery ran as is visible; gitforge logged it at debug only
- changed the credential tests to check that `dev repo clone` sends the directory's owner as the credential request's organization, which scopes the `az` token to the Azure DevOps organization's Microsoft Entra tenant, and to loop over every registered provider instead of a hard-coded list
- changed the Go module `github.com/rios0rios0/gitforge/v4` from `v4.8.0` to `v4.9.0`
- changed the Go modules `github.com/rios0rios0/gitforge/v4` from `v4.7.0` to `v4.7.1` and `gitlab.com/gitlab-org/api/client-go/v3` from `v3.53.0` to `v3.56.1`
- read `GH_TOKEN` before `GITHUB_TOKEN`, gh's own order, so when both hold different tokens `GH_TOKEN` now wins (gitforge v4.9.0)

### Fixed

- fixed `dev repo fork-sync` asking for the credential of a provider it cannot sync, which in an Azure DevOps directory ran `az` in the default tenant and could fail with a sign-in error instead of `fork resolution not supported`: it now refuses a provider without fork resolution before asking for any credential, and builds both of its GitHub clients from one credential instead of asking twice
- fixed `dev repo mirror` asking for a GitHub token, which runs the `gh` CLI when none is exported, for a source provider it never used: Codeberg pulls each repository from its public GitHub address, so `CODEBERG_TOKEN` is now the only credential mirror asks for
- fixed the `dev repo clone` question before deleting a local repository the provider did not list, which claimed the repository was not on the remote: it now says the repository was not returned for the credential in use and names where that credential came from, because a token that cannot see a private repository leaves it out just as a deletion does, and it still deletes only on `y`
- fixed the `dev repo clone` warnings for a local repository the provider did not list in `--dry-run` and non-interactive runs, and the `dev gist clone` warning for such a gist, which said nothing of the credential or claimed the gist was not on the remote: they now name the credential the listing was compared against and explain it the way the deletion question does, since a credential that cannot see a repository or a gist leaves it out just as a deletion does

### Security

- stopped sending a `GITLAB_TOKEN` or `GL_TOKEN` to gitlab.com when another variable names a self-managed GitLab server: through gitforge v4.8.0, semantic-release's `GL_URL` and `GITLAB_URL`, glab's `GITLAB_URI`, `GITLAB_API_HOST` and `GITLAB_REPO`, Lerna's `GL_API_URL`, Terraform's `GITLAB_BASE_URL` and a GitLab CI job's `CI_SERVER_*` variables now count beside `GITLAB_HOST` and `GL_HOST`, so `dev repo clone` no longer sends such a server's token to gitlab.com. The docs also no longer claim that glab cannot print a token: it has no `auth token` command
- stopped sending a GitHub token from the environment to github.com when `GITHUB_SERVER_URL`, `GITHUB_API_URL` or a `*.ghe.com` `GH_HOST` names another GitHub server, ran `gh` without the token variables so it reports only its own login, and recognised an HTTPS remote's forge only by its exact host, so a lookalike such as `github.com.evil.example` or `github.company.com` no longer passes as github.com (gitforge v4.9.0)

## [0.10.18] - 2026-11-19

### Changed

- changed provider API credentials to come from the shared credential chain of gitforge `v4.7.0` instead of a copy kept in dev-toolkit: GitHub now reads `GITHUB_TOKEN` before `GH_TOKEN`, so an exported `GITHUB_TOKEN` wins over `GH_TOKEN` when both are set, Azure DevOps also reads `SYSTEM_ACCESSTOKEN` after `AZURE_DEVOPS_EXT_PAT`, GitLab also reads `GL_TOKEN` after `GITLAB_TOKEN`, every variable still wins over the `gh` or `az` CLI, and those CLIs now run by their absolute path from the home directory
- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.3` to `v0.5.4`, `github.com/rios0rios0/gitforge/v4` from `v4.4.0` to `v4.6.0`, `github.com/rios0rios0/langforge` from `v1.1.12` to `v1.1.13`, `gitlab.com/gitlab-org/api/client-go/v3` from `v3.52.0` to `v3.53.0` and `golang.org/x/net` from `v0.62.0` to `v0.63.0`

### Fixed

- fixed tokens issued for another server reaching the public APIs: the `gh` CLI fallback asked for the token of its default host, which can be a GitHub Enterprise server, and now runs `gh auth token --hostname github.com`, and `GITLAB_TOKEN` or `GL_TOKEN` is now declined when `GITLAB_HOST` or `GL_HOST` names a server other than `gitlab.com`

### Removed

- removed the `glab auth token` fallback for GitLab credentials, which never worked because `glab` has no `auth token` command: GitLab authenticates through `GITLAB_TOKEN` or `GL_TOKEN` alone, and the error no longer suggests `glab auth login`

## [0.10.17] - 2026-11-18

### Changed

- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.2` to `v0.5.3`, `github.com/rios0rios0/gitforge/v4` from `v4.3.2` to `v4.4.0`, `github.com/rios0rios0/langforge` from `v1.1.11` to `v1.1.12`, `github.com/sergi/go-diff` from `v1.4.0` to `v1.4.5` and `gitlab.com/gitlab-org/api/client-go/v3` from `v3.51.0` to `v3.52.0`

## [0.10.16] - 2026-11-16

### Changed

- changed the Go module `github.com/spf13/pflag` from `v1.0.10` to `v1.1.0`
- changed the Go module `gitlab.com/gitlab-org/api/client-go/v3` from `v3.43.0` to `v3.51.0`
- changed the Go modules `github.com/rios0rios0/gitforge/v4` from `v4.3.1` to `v4.3.2` and `github.com/rios0rios0/langforge` from `v1.1.10` to `v1.1.11`
- changed the Go modules `golang.org/x/mod` from `v0.42.0` to `v0.43.0`, `golang.org/x/oauth2` from `v0.37.0` to `v0.38.0` and `golang.org/x/sys` from `v0.49.0` to `v0.50.0`
- changed the Go version from `1.27.3` to `1.27.4`

## [0.10.15] - 2026-11-04

### Changed

- changed `dev repo sync` and `dev gist sync` to fetch before touching the working tree and to refresh `origin/HEAD` with `git remote set-head origin --auto`, so a renamed or switched default branch is followed (and created from `origin` when it was never checked out locally) and a failed fetch no longer leaves the repository on a `wip/` branch
- changed the gist provider and the fork resolver from `github.com/google/go-github/v66` to `github.com/google/go-github/v93`, building their clients with the new options constructor and reporting a client that cannot be built as an error
- changed the Go module `go.yaml.in/yaml/v3` from `v3.0.5` to `v3.0.6`
- changed the Go module `golang.org/x/net` from `v0.61.0` to `v0.62.0`
- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.1` to `v0.5.2` and `github.com/rios0rios0/langforge` from `v1.1.9` to `v1.1.10`
- moved the agent instructions from `CLAUDE.md` to `AGENTS.md`, keeping a `CLAUDE.md` that imports it, and refreshed `AGENTS.md`, `.github/copilot-instructions.md` and the code-review skill to drop the live `repo sync` smoke test, list the missing interfaces and describe the credential chain

### Fixed

- fixed `dev repo sync`, `dev repo prune`, `dev repo fork-sync`, `dev repo worktree`, and `dev gist sync` treating `main` as the default branch of repositories without `origin/HEAD`, and using a deleted branch after a remote renamed its default; the default branch is now detected per repository (the recorded `origin/HEAD` while its branch exists, then the remote itself, then `main` or `master` only when present), and a repository whose default branch cannot be determined is reported as failed instead of being synced or pruned against a guess

## [0.10.14] - 2026-10-21

### Changed

- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.0` to `v0.5.1`, `github.com/rios0rios0/gitforge/v4` from `v4.2.10` to `v4.3.1` and `github.com/rios0rios0/langforge` from `v1.1.8` to `v1.1.9`
- changed the Go version from `1.27.2` to `1.27.3`

## [0.10.13] - 2026-10-14

### Changed

- changed the Go module `golang.org/x/net` from `v0.59.0` to `v0.61.0`
- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.4.7` to `v0.5.0` and `github.com/rios0rios0/langforge` from `v1.1.7` to `v1.1.8`
- changed the Go modules `golang.org/x/mod` from `v0.41.0` to `v0.42.0` and `golang.org/x/sys` from `v0.48.0` to `v0.49.0`
- changed the Go version from `1.27.1` to `1.27.2`

## [0.10.12] - 2026-10-07

### Changed

- changed `install.sh` to stop using `local`, which POSIX `sh` does not define, so the script runs under any POSIX shell and passes ShellCheck
- changed the gitforge dependency from `github.com/rios0rios0/gitforge` `v1.0.0` to `github.com/rios0rios0/gitforge/v4` `v4.2.10`: the unsuffixed module path never resolved past `v1.0.0`, which is why this repository stayed on it while gitforge released up to `v4.2.9`
- changed the Go module dependencies to their latest versions

### Fixed

- fixed `install.sh` ending in a 404 on 32-bit x86 and ARM machines, for a release asset that is never built: it now stops with a message that releases are published for amd64 and arm64 only
- fixed `install.sh` failing with a 404 for every pinned version: it prefixed the version given with `--version` or `DEV_TOOLKIT_VERSION` with a `v` that the release tags do not carry, so it now accepts `1.0.0` and `v1.0.0` alike
- fixed `install.sh` installing the Windows binary without its `.exe` extension, which left it unrunnable from PowerShell and cmd: it now installs `dev.exe` and checks for `unzip` before downloading
- fixed shell completion checking for a newer release: `completion`, which a shell runs from its startup file, and the `__complete` requests behind every TAB press each started a lookup that never answered before they exited, spending the day's update check where nobody could see it

## [0.10.11] - 2026-09-30

### Fixed

- fixed Azure CLI authentication for Azure DevOps organizations in a different tenant from the default Azure subscription
- fixed canonical HTTP header casing in the Azure tenant discovery tests to satisfy CI lint checks

## [0.10.10] - 2026-09-10

### Changed

- changed the Go module dependencies to their latest versions

## [0.10.9] - 2026-09-09

### Changed

- changed the Go module dependencies to their latest versions

## [0.10.8] - 2026-09-08

### Changed

- changed both `chlog new` examples in the AI-assistant instruction block of `CLAUDE.md` and `.github/copilot-instructions.md` to `--body '<past-tense description>'`: changelog bodies here are written in simple past tense, and the body is single-quoted because it carries backticks that a double-quoted shell argument would command-substitute, and added the line telling the reader to write an apostrophe inside the single-quoted body as `'\''`, since bodies here carry possessives, and switched the 4 other hand-written `chlog new` examples in `CONTRIBUTING.md`, `.github/pull_request_template.md`, `.github/pull_request_template/default.md`, and `.github/skills/code-review/SKILL.md` to the same single-quoted body argument
- changed the Go module dependencies to their latest versions

## [0.10.7] - 2026-09-07

### Fixed

- declared test files as test sources for SonarCloud Automatic Analysis so duplicated test setup no longer fails the quality gate
- fixed the SonarCloud `go:S4036` security hotspots by resolving the `git`, `docker`, `ssh` and `sh` binaries once per process through one audited helper and running them by absolute path, which also reports a missing tool clearly instead of an empty error

## [0.10.6] - 2026-09-04

### Changed

- changed the Go module dependencies to their latest versions

## [0.10.5] - 2026-09-03

### Changed

- changed the Go module dependencies to their latest versions

## [0.10.4] - 2026-09-02

### Changed

- changed the Go version to `1.27.1` and updated all module dependencies

## [0.10.3] - 2026-09-01

### Changed

- changed the Go module dependencies to their latest versions

## [0.10.2] - 2026-08-29

### Changed

- changed the Go module dependencies to their latest versions

## [0.10.1] - 2026-08-28

### Changed

- changed the Claude workflows to call the reusable workflows in `rios0rios0/pipelines` instead of `rios0rios0/.github`, which is where every other reusable workflow and composite action already lives, and renamed them to `claude-review.yaml` and `claude-mention.yaml`, matching the `reusable-claude-review.yaml` / `reusable-claude-mention.yaml` definitions they call
- changed the Go module dependencies to their latest versions

### Fixed

- restored the `.changes/unreleased/` directory with a `.gitkeep`, so the release tooling keeps recognising this project as [chlog](https://github.com/luizjhonata/chlog)-based after a release consumes the last fragment. Git tracks files rather than directories, so the bump commit that removed the final fragment removed the directory too, and the next run read the empty `[Unreleased]` section as "nothing to release"
- restored the `id-token: write` permission on both Claude workflow callers. Without it the caller grants less than the reusable workflow declares, which GitHub rejects before the job starts -- runs ended in `startup_failure`. The action needs the scope because `setupGitHubToken()` exchanges a GitHub OIDC token for the GitHub App token it posts with, unless a `github_token` is passed explicitly.

### Removed

- removed the unused `id-token: write` permission from the Claude workflow callers, and changed `claude-review.yaml`'s display name to `Claude Review` so it matches its file name and its `Claude Mention` sibling. `anthropics/claude-code-action` needs `id-token: write` only for workload identity federation or the Bedrock / Vertex / Foundry OIDC paths; these authenticate with `claude_code_oauth_token`, so the scope allowed minting OIDC tokens for any audience without ever being used.

## [0.10.0] - 2026-08-26

### Added

- added a tailored `code-review` skill under `.github/skills/` so GitHub Copilot reviews changes against the [rios0rios0/guide](https://github.com/rios0rios0/guide/wiki) standards and this repository's own load-bearing invariants
- added credential resolution through the provider's own CLI, so an already authenticated `gh`, `az`, or `glab` covers the provider API calls and no second token has to be exported. Credentials now come from a `CredentialResolver` chain instead of a bare `os.Getenv`: the provider's token environment variable first (an explicitly exported token still wins), then `gh auth token`, `az account get-access-token` scoped to the Azure DevOps resource, or `glab auth token`. Codeberg has no widely installed official CLI and stays environment-only. When nothing can authenticate, the error now names every option rather than only the first one that failed. Cloning and syncing were already over SSH, so `dev repo clone` on a machine with SSH keys and `gh auth login` needs nothing else

### Changed

- changed the changelog to [chlog](https://github.com/luizjhonata/chlog) fragments: a change now writes its own YAML file under `.changes/unreleased/` through `chlog new --kind <Kind> --body "..."`, and `CHANGELOG.md` is GENERATED from them at release time by `chlog batch auto && chlog merge`. That is the one thing a single shared file cannot do — two branches each adding an entry no longer touch the same lines, so a rebase that used to conflict on `CHANGELOG.md` now conflicts on nothing. The `[Unreleased]` section was empty, so nothing had to be carried across. AutoBump already reads the fragments directly, so the release flow is unchanged.
- changed the Go module dependencies to their latest versions

### Fixed

- fixed the `main` pipeline, which every repository's `sast:gitleaks` job had been failing since the code-review skill landed: the skill's own security bullet listed credential prefixes verbatim to warn against writing them, and the scanner's second pass matches those prefixes on their own, so the warning tripped the rule it was describing. The bullet now names the vendors instead, and the commit that carried the original wording is allowlisted by fingerprint in `.gitleaksignore`, because the scan walks the whole history reachable from `HEAD` and no edit at the tip can clear a past commit. No credential was ever committed.
- fixed the documented minimum Go toolchain in `CONTRIBUTING.md`, which still said 1.26+ while `go.mod` requires `go 1.27.0`

### Removed

- removed the stale "update the version in `src/main.go`" item from the bump pull request checklist: there is no `src/` directory, and the build version is injected by the `Makefile` through `-X main.version=$(VERSION)` from the latest Git tag, so there is nothing to edit by hand

## [0.9.9] - 2026-08-25

### Changed

- changed the Go module dependencies to their latest versions

## [0.9.8] - 2026-08-24

### Changed

- changed struct literals and `errors.As` calls to the Go 1.27 forms required by the `modernize` linter
- changed the Go module dependencies to their latest versions
- changed the Go version to `1.27.0` and updated all module dependencies
- refreshed `.github/copilot-instructions.md` to require Go 1.27+ matching `go.mod`

## [0.9.7] - 2026-08-17

### Changed

- changed the Go module dependencies to their latest versions

## [0.9.6] - 2026-08-16

### Changed

- changed the Go module dependencies to their latest versions

## [0.9.5] - 2026-08-15

### Changed

- changed `langforge` to `v1.0.0`, which makes Dart/Flutter projects detectable by every `dev project` command -- this crosses a MAJOR boundary, but both breaking changes (the per-ecosystem `Provider` structs replaced by `repositories.CompositeProvider`, and `javagradle.RuntimeManager`/`javamaven.RuntimeManager` merged into a shared `java.RuntimeManager`) only affect callers naming those concrete types, which this project never did
- changed the Go version to `1.26.6` and updated all module dependencies

## [0.9.4] - 2026-08-13

### Changed

- changed the Go module dependencies to their latest versions

## [0.9.3] - 2026-08-11

### Changed

- changed the Go module dependencies to their latest versions

## [0.9.2] - 2026-07-30

### Changed

- changed the Go module dependencies to their latest versions

## [0.9.1] - 2026-07-27

### Changed

- changed the Go module dependencies to their latest versions

## [0.9.0] - 2026-07-23

### Added

- added `dev repo worktree list` to report every linked Git worktree under a directory together with the reason it is disposable or protected
- added `dev repo worktree prune` to remove linked worktrees that outlived their purpose: stale registrations whose directory is gone, worktrees living outside the scanned root, worktrees whose branch is merged into the default branch, and worktrees whose upstream branch was deleted on the remote
- added a `--prune-worktrees` flag to `dev repo clone` that runs the same worktree cleanup pass after the clone workflow

### Fixed

- fixed `dev repo worktree` marking every worktree as living outside the root when the root directory was given as a relative path (e.g. `./backend`): Git reports absolute worktree paths, and `filepath.Rel` fails when only one side is relative, so `isInsideRoot` classified all of them as disposable. The root is now resolved to an absolute path, and an uncomparable path is treated as inside the root so it is never reported as disposable
- fixed `make test` and `make sast` leaving generated reports (`reports/`, `coverage.txt`, `coverage.xml`, `cobertura.xml`, `junit.xml`) as untracked files by adding them to `.gitignore`
- fixed linked Git worktrees being invisible to every repository workflow: `ScanFlatRepos`, `ScanNestedRepos`, and `FindAllRepos` required `.git` to be a directory, but a linked worktree stores `.git` as a file, so worktrees were silently skipped by `clone`, `sync`, `prune`, and the remaining repo commands. Worktrees are deliberately kept out of the clone remote-vs-local diff -- they are extra checkouts of repositories that do exist on the remote, so deleting them as "extra" would corrupt the parent repository's metadata -- and are handled by the dedicated `worktree` commands instead
- fixed the unanchored `dev-toolkit` entry in `.gitignore` also matching the `cmd/dev-toolkit/` source directory, which made any newly added file there impossible to commit; all entries are now anchored to the repository root

## [0.8.17] - 2026-07-16

### Changed

- changed the Go module dependencies to their latest versions

### Security

- hardened directory permissions from `0o750` to owner-only `0o700` in the SAST report and Git clone helpers and their test fixtures, resolving the Semgrep `incorrect-default-permission` CI failures (a directory needs the owner execute bit, so the rule's `0o600` file threshold is documented as inapplicable and suppressed per line)

## [0.8.16] - 2026-07-14

### Changed

- changed the Go module dependencies to their latest versions

## [0.8.15] - 2026-07-13

### Changed

- changed the Go module dependencies to their latest versions

## [0.8.14] - 2026-07-10

### Changed

- changed the Go module dependencies to their latest versions
- changed the Go version to `1.26.5` and updated all module dependencies

## [0.8.13] - 2026-07-03

### Changed

- changed the Go module dependencies to their latest versions

## [0.8.12] - 2026-07-02

### Changed

- changed the Go module dependencies to their latest versions

### Security

- replaced `secrets: inherit` with an explicit `CLAUDE_CODE_OAUTH_TOKEN` pass-through in the Claude Code workflows to satisfy the `secrets-inherit` least-privilege check

## [0.8.11] - 2026-06-18

### Changed

- changed the Go module dependencies to their latest versions

## [0.8.10] - 2026-06-09

### Changed

- changed the Go module dependencies to their latest versions

## [0.8.9] - 2026-06-03

### Changed

- changed the Go version to `1.26.4` and updated all module dependencies

## [0.8.8] - 2026-05-25

### Changed

- changed the Go module dependencies to their latest versions

## [0.8.7] - 2026-05-22

### Changed

- changed the Go module dependencies to their latest versions

## [0.8.6] - 2026-05-20

### Changed

- changed the Go module dependencies to their latest versions

## [0.8.5] - 2026-05-19

### Changed

- changed the Go module dependencies to their latest versions
- refreshed `.github/copilot-instructions.md` to document gist commands, missing repo subcommands (prune, failover, restore), `dev version`, and Codeberg authentication

## [0.8.4] - 2026-05-08

### Changed

- changed the Go version to `1.26.3` and updated all module dependencies

### Fixed

- fixed `golangci-lint` `modernize` finding in `RunStopWithDeps` by replacing the manual reverse loop with `slices.Backward`
- fixed `ListMergedBranches` to strip the worktree `+ ` prefix from `git branch --merged` output, so branches checked out in another worktree are no longer skipped during prune
- fixed all `golangci-lint` `goconst` findings by extracting repeated string literals (provider names, log field keys, status categories, Docker `prune`/`--force` flags, language identifiers) into package-level constants

## [0.8.3] - 2026-05-03

### Changed

- changed the Go module dependencies to their latest versions

## [0.8.2] - 2026-05-01

### Changed

- changed the Go module dependencies to their latest versions

## [0.8.1] - 2026-04-30

### Changed

- changed `cmd/devforge/` directory to `cmd/dev-toolkit/`
- changed Go module path from `github.com/rios0rios0/devforge` to `github.com/rios0rios0/dev-toolkit` to align with the convention that reserves the `forge` suffix for libraries (`gitforge`, `langforge`, `cliforge`)
- changed install script environment variable prefix from `DEVFORGE_*` to `DEV_TOOLKIT_*`
- changed project name from `devforge` to `dev-toolkit` (binary remains `dev`)
- changed the Go module dependencies to their latest versions

## [0.8.0] - 2026-04-29

### Added

- added `dev gist clone` command -- discovers GitHub gists for a user and clones missing ones via SSH in parallel, where the user-supplied root directory is the owner directory (`gist.github.com/<owner>`) and each gist lands at `<root-dir>/<slug>`. The slug is derived from the gist description (or the gist ID when blank); colliding slugs are disambiguated with a short ID suffix
- added `dev gist sync` command -- fetches and rebases all gist repositories one level under the root directory, preserving uncommitted work via WIP branches (same workflow as `dev repo sync`)
- added `GistProviderStub` test double for unit testing the gist workflow
- added `internal/gist` package with `Provider` interface, `GitHubProvider` implementation backed by `go-github`, slug derivation, `AssignKeys` collision handling, scanner, and clone/sync orchestration
- added `repo.SSHPreflightHost` for verifying SSH access to a host that is not registered in the provider registry (used by gist commands to preflight `gist.github.com`)

### Changed

- changed the Go module dependencies to their latest versions

## [0.7.7] - 2026-04-28

### Changed

- refreshed `CLAUDE.md` and `.github/copilot-instructions.md` to document commands, packages, and design patterns added in v0.3.0–v0.7.0 (system utilities, Codeberg support, SAST orchestration, mirror/failover/restore, cliforge self-update)

## [0.7.6] - 2026-04-24

### Changed

- changed the Go module dependencies to their latest versions

## [0.7.5] - 2026-04-23

### Fixed

- fixed `dev repo prune` only scanning the top-level directory (e.g. missing nested repos like `org/project/repo`) -- it now walks the directory tree recursively using `FindAllRepos`, matching the behavior of `dev repo sync`

## [0.7.4] - 2026-04-22

### Fixed

- fixed `dev project use` emitting `gvm use go<X.Y>` for 2-segment `go.mod` directives (e.g. `go 1.26`), which gvm rejects with a misleading "It doesn't look like Go has been installed" error -- the command now resolves the highest installed patch via `gvm list` and falls back to a clean `[dev]` install hint when no match exists
- fixed `dev project use` emitting an install hint containing unescaped `<patch>` placeholder that would break when copy-pasted into a shell due to `<`/`>` redirection parsing -- the hint now points users to `gvm listall | grep '^go<X.Y>\.'` so they can pick a valid patch version
- fixed `dev project use` leaking the internal `_dev_go` helper variable into the caller's shell after `eval` -- the emitted command now `unset`s it once the switch or hint has run
- fixed `dev project use` producing the same misleading gvm error when the exact 3-segment Go version from `go.mod` is not yet installed -- the command now guards the `gvm use` call with a presence check and prints a `[dev] gvm install go<version>` hint instead

## [0.7.3] - 2026-04-19

### Changed

- changed the Go module dependencies to their latest versions

## [0.7.2] - 2026-04-17

### Changed

- changed the Go module dependencies to their latest versions

## [0.7.1] - 2026-04-16

### Changed

- changed the Go module dependencies to their latest versions

## [0.7.0] - 2026-04-15

### Added

- added `dev system cleanup` command -- reclaims disk space by clearing Go, Node, Python, Gradle, JetBrains, Terra, and SDKMAN caches, pruning obsolete Claude Code and cursor-agent binary versions, and wiping transient Claude Code state, while preserving credentials, shell history, and installed SDK runtimes
- added `RemoveAll` to the `FileSystem` interface with a `DefaultFileSystem` implementation and matching support in `FileSystemStub`

### Changed

- changed the Go version to `1.26.2` and updated all module dependencies

## [0.6.0] - 2026-04-14

### Added

- added automatic version check on CLI startup using `CheckForUpdates()`

### Changed

- changed the Go module dependencies to their latest versions

## [0.5.0] - 2026-04-03

### Added

- added `dev project lint` command -- detects language and runs lint commands via `langforge`
- added `dev project sast` command -- runs the full SAST suite (CodeQL, Semgrep, Trivy, Hadolint, Gitleaks) with per-tool failure isolation and embedded default configs
- added `dev project test` command -- detects language and runs test commands via `langforge`
- added `dev repo fork-sync` command -- syncs forked repositories with their upstream parent, auto-detects forks via provider API, configures `upstream` remote automatically, and creates a `fork-sync/upstream` branch on conflict for manual resolution
- added `dev self-update` command -- downloads and installs the latest release from GitHub with `--dry-run` and `--force` flags
- added `dev version` command -- prints the current version to stdout for script/pipe compatibility
- added `ForkResolver` interface and GitHub implementation for resolving fork parent repository info via the GitHub API
- added `ForkResolverStub` test double and `WithFork` builder method for fork-related testing

### Changed

- changed `cliforge` import paths from `cliforge/selfupdate` to `cliforge/pkg/selfupdate` after upstream package restructuring
- changed `DefaultCommandRunner.RunInteractive` to use `sh -c` for proper shell operator support (redirection, pipes)
- changed per-repo logging in parallel operations to run inside goroutines for progressive feedback
- changed the Go module dependencies to their latest versions

### Fixed

- fixed `RestoreAfterSync` to stay on the default branch after a successful sync

## [0.4.0] - 2026-03-31

### Added

- added `dev system clear-history` command -- removes shell history files and leftover dotfiles
- added `dev system clear-logs` command -- removes log files older than 5 days from `/var/log` (Linux only)
- added `dev system top5size` command -- shows the top 5 largest items in a directory
- added `Runner` and `FileSystem` interfaces in `internal/system/` with test doubles for testability
- added platform detection (`IsAndroid`, `IsLinux`) via `runtime.GOOS` for conditional command registration

### Changed

- changed the Go module dependencies to their latest versions

## [0.3.0] - 2026-03-30

### Added

- added `dev repo failover` command — switches all repos from GitHub to Codeberg as primary remote
- added `dev repo mirror` command — creates Codeberg pull mirrors for all repositories via the Forgejo migration API
- added `dev repo restore` command — restores GitHub as primary remote after a failover
- added `NewLogger` factory in `internal/repo/logger.go` for creating isolated `logrus` instances
- added Codeberg provider support (`codeberg.org` path detection, `CODEBERG_TOKEN`, SSH host mapping)
- added structured `logrus` logging to the `repo` package (`clone`, `sync`, `prune`) with per-repo real-time visibility during parallel operations

### Changed

- changed `DiscoverRepos`, `ParallelClone`, `HandleExtraRepos`, and `PromptDeleteExtra` to use structured `logrus` logging
- changed `gitforge` dependency to latest main branch commit with Codeberg provider support
- changed `main.go` `logrus` import alias from `log` to `logger`
- changed `PreflightFunc` signature to accept `logger.FieldLogger` instead of `io.Writer`
- changed clone workflow to log each repository's URL and target directory in real-time during parallel clone
- changed the Go module dependencies to their latest versions

### Fixed

- fixed SSH preflight to detect successful authentication from stderr output instead of relying on exit codes, resolving false failures with Azure DevOps (which returns exit code 255 on success)

### Removed

- removed `Logf` helper function from `provider.go` in favor of structured `logrus` logging
- removed unused `SSHFailCode` constant

## [0.2.0] - 2026-03-25

### Added

- added `.dev.yaml` dependency orchestration — `dev project start` and `dev project stop` recursively resolve and start/stop project dependencies in topological order
- added `dev docker ips` command — lists IP addresses of all running Docker containers
- added `dev docker reset` command — stops all containers and prunes containers, volumes, networks, and build cache
- added `dev project build` command — detects language and runs build commands via `langforge`
- added `dev project info` command — detects language and displays SDK, version, and available commands
- added `dev project info` dependency display — shows declared dependencies when `.dev.yaml` exists
- added `dev project start` command — detects language and runs start command via `langforge`
- added `dev project stop` command — detects language and runs stop command via `langforge`
- added `dev project use` command — detects required SDK version and prints shell commands to install/switch versions
- added `dev repo clone` command — discovers repos from Git providers, clones missing via SSH with parallel workers
- added `dev repo prune` command — deletes local branches merged into the default branch across repos
- added `dev repo sync` command — syncs all repos under a directory with fetch/rebase and WIP branch preservation
- added `gitforge` integration for multi-provider repository discovery (GitHub, Azure DevOps, GitLab)
- added `langforge` integration for automatic language detection (Go, Node, Python, Java, C#, Terraform)
- added comprehensive test suite with 81%+ coverage for all business logic
- added SSH alias clone URL support via gitforge
- added test infrastructure with `GitRunner` stub, `ForgeProvider` stub, `DockerRunner` stub, and `Repository` builder

### Changed

- changed `cmd/devforge/` to a thin CLI wiring layer delegating to `internal/repo/`
- changed architecture to extract business logic into `internal/repo/` with dependency injection for testability
- changed Go module path from `github.com/rios0rios0/versainit` to `github.com/rios0rios0/devforge`
- changed project name from `versainit` to `devforge` (binary: `dev`)

### Removed

- removed old `versainit` CLI code (`actions.go`, `clone.go`, `config.go`, `versainit.yaml`)

## [0.1.2] - 2026-03-19

### Changed

- changed the Go module dependencies to their latest versions
- changed version injection to use `ldflags` at build time instead of a hardcoded constant

## [0.1.1] - 2026-03-13

### Changed

- created missing boilerplate and documentation with `CLAUDE.md` file

## [0.1.0] - 2026-03-12

### Changed

- changed the Go version to `1.26.1` and updated all module dependencies
