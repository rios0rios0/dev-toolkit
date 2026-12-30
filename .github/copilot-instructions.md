# Dev-Toolkit

Dev-Toolkit is a Go-based CLI tool (binary: `dev`) that manages Git repositories across multiple providers and bootstraps projects by detecting their language. It consolidates gitforge (Git hosting abstractions) and langforge (language detection) into a single workspace toolkit.

## Working Effectively

### Prerequisites
- **Go 1.27+**: Required for building. Check with `go version`.

### Bootstrap and Build
- `make build` -- builds the `dev` binary in `bin/` directory. Takes ~1 second.
- `make run` -- builds and runs the tool showing help output.
- `make debug` -- builds without optimizations for debugging.
- `make build-musl` -- builds a fully static binary using musl-gcc (requires musl toolchain).
- `make install` -- builds and copies binary to `~/.local/bin/dev`.

### Testing
- `make lint` -- lint via external pipelines repo.
- `make test` -- test via external pipelines repo.
- `make sast` -- SAST security suite via external pipelines repo.
- `go fmt ./...` -- format all Go code. Always run before committing.
- `go vet ./...` -- static analysis. Always run before committing.

### Running the Application
- Build first: `make build`
- Basic usage: `./bin/dev --help`
- Clone repos: `./bin/dev repo clone mine ~/Development/github.com/rios0rios0`
- Sync repos: `./bin/dev repo sync ~/Development/github.com/rios0rios0`
- Fork sync: `./bin/dev repo fork-sync ~/Development/github.com/rios0rios0`
- Prune branches: `./bin/dev repo prune ~/Development/github.com/rios0rios0`
- List worktrees: `./bin/dev repo worktree list ~/Development/github.com/rios0rios0`
- Prune worktrees: `./bin/dev repo worktree prune ~/Development/github.com/rios0rios0`
- Mirror to Codeberg: `./bin/dev repo mirror mine ~/Development/github.com/rios0rios0`
- Failover to Codeberg: `./bin/dev repo failover ~/Development/github.com/rios0rios0`
- Restore from failover: `./bin/dev repo restore ~/Development/github.com/rios0rios0`
- Clone gists: `./bin/dev gist clone mine ~/Development/gist.github.com/rios0rios0`
- Sync gists: `./bin/dev gist sync ~/Development/gist.github.com/rios0rios0`
- Project commands: `./bin/dev project {info,use,start,build,lint,test,sast,stop} .`
- Docker: `./bin/dev docker {ips,reset}`
- System: `./bin/dev system {cleanup,clear-history,clear-logs,top5size}`
- Self-update: `./bin/dev self-update` (installs the latest release once its checksums and build provenance check out; `DEV_ATTESTATION` sets what happens when `gh` cannot verify it)
- Version: `./bin/dev version`

## Validation

### After a Code Change, Check These Scenarios
1. **Build validation**: `make build` should complete in ~1 second without errors.
2. **Help commands**: Test `./bin/dev --help` and help for any modified subcommand.
3. **Clone dry-run**: `./bin/dev repo clone mine --dry-run ~/Development/github.com/rios0rios0`
4. **Project info**: `./bin/dev project info .` (verifies language detection)
5. **Worktree dry-run**: `./bin/dev repo worktree prune --dry-run ~/Development/github.com/rios0rios0`

`repo sync`, `repo failover`, `repo restore`, and `gist sync` have no `--dry-run`: they rebase, make WIP commits, push, or rename remotes in every repository under the root, so do not run them as smoke tests against a real workspace.

## Project Structure

### Key Files and Directories
- `cmd/dev-toolkit/main.go` -- All CLI wiring (Cobra commands, dependency construction, update check)
- `internal/repo/` -- Repository operations: clone, sync, fork-sync, prune, worktree, mirror, failover, restore
- `internal/project/` -- Language-aware commands: start, build, lint, test, sast, stop, use, info
- `internal/docker/` -- Docker management: container IPs, environment reset
- `internal/gist/` -- Gist operations: clone, sync (GitHub gists via SSH with description-derived slugs)
- `internal/system/` -- System utilities: cleanup, clear-history, clear-logs, top5size
- `internal/executable/` -- Locates external tools (git, docker, ssh, sh) on PATH once per process; runners execute the resolved absolute path
- `internal/testutil/` -- Test doubles (stubs) and builders for all interfaces
- `install.sh` -- Installer for GitHub releases, which verifies each archive's checksum and build provenance; `self_update_attestation_test.go` holds its `SIGNER_WORKFLOW` and `BUNDLED_SINCE` to `selfUpdateAttestation`, and it takes its attestation mode from `--attestation`, `DEV_TOOLKIT_ATTESTATION` or `DEV_ATTESTATION`, in that order
- `Makefile` -- Build targets and development commands

### Key Design Patterns
- **Mapper pattern**: All provider detection uses maps (no switch/case), including Codeberg
- **Parallel execution**: Goroutines with semaphore channel for controlled concurrency
- **SSH preflight**: Verifies SSH connectivity before batch cloning
- **WIP branches**: Preserves dirty state during sync via temporary commits
- **Extra-repo prompt**: `repo clone` asks before deleting a local repository the provider did not return, saying it was not returned for the credential in use and naming that credential's source (a narrower token hides repositories just as a deletion does); only `y` deletes. The `--dry-run` and non-interactive warnings and `gist clone`'s warning about a local gist explain it with the same phrase, `repo.NotReturnedFor`
- **Default branch detection**: Ordered rules find each repo's default branch -- `origin/HEAD` only while its branch still exists, then `git ls-remote --symref`, then `main`/`master` only when present -- and `ErrDefaultBranchNotFound` fails the repo instead of a guess; `repo sync` fetches first and refreshes `origin/HEAD` with `git remote set-head origin --auto`
- **Worktree rule tables**: Ordered guard/removal rule slices classify linked worktrees; guards (locked, detached, dirty, unpushed) always win over removal rules
- **Dependency injection**: All business logic accepts interfaces for testability
- **External tool resolution**: `executable.Resolve` is the single place that looks the fixed toolchain (`git`, `docker`, `ssh`, `sh`) up on the user's PATH; those runners execute the resolved absolute path instead of a bare tool name (SonarCloud `go:S4036`). `system.DefaultRunner` still takes the binary from its caller, and the provider CLIs (`gh`, `az`) are looked up and run by absolute path inside gitforge's credential chain
- **SAST orchestration**: Per-tool failure isolation with embedded default configs
- **Platform gating**: System commands conditionally registered via `runtime.GOOS`
- **Automatic update check**: On startup via cliforge (skipped for `version`, `self-update`, shell completion, dev builds)

### Authentication
| Provider | Environment Variables | CLI Fallback |
|----------|----------------------|--------------|
| GitHub | `GH_TOKEN` or `GITHUB_TOKEN`, declined when `GITHUB_SERVER_URL`, `GITHUB_API_URL` or a `*.ghe.com` `GH_HOST` names another GitHub server | `gh auth token --hostname github.com` |
| Azure DevOps | `AZURE_DEVOPS_EXT_PAT` or `SYSTEM_ACCESSTOKEN` | `az account get-access-token` |
| GitLab | `GITLAB_TOKEN` or `GL_TOKEN`, declined (best effort) when `GITLAB_HOST`, `GITLAB_URI`, `GL_HOST`, `GITLAB_API_HOST`, `GITLAB_REPO`, `GL_URL`, `GITLAB_URL`, `GL_API_URL`, `GITLAB_BASE_URL` or GitLab CI's `CI_SERVER_*`/`CI_API_V4_URL` names a server other than `gitlab.com` | None (`glab` has no `auth token` command) |
| Codeberg | `CODEBERG_TOKEN` | None |

Credentials come from gitforge's shared chain (`gitforge/v4/pkg/credentials`); dev-toolkit only
maps its provider names to gitforge `ServiceType`s in `internal/repo/credential.go`. Explicit
environment tokens take precedence. Repository cloning uses `ResolveProviderForOwner`, which sends
the owner as the request's `Organization`, so gitforge discovers the Azure DevOps organization's
tenant before requesting an Azure CLI token with `--tenant`. Discovery uses an unauthenticated
request and does not follow sign-in redirects. Git transfers retain their existing SSH
authentication; `repo sync` does not need an API token.

The functions without a resolver argument get the default chain from `newCredentialResolver`,
a factory that only the non-parallel `credential_internal_test.go` replaces, to pin the owner
`ResolveProviderForOwner` sends for every registered provider.
`repo fork-sync` goes through `ResolveForkSync`, which refuses a provider without fork
resolution (all but GitHub) before asking for any credential, then builds both of its clients
from one.
`repo mirror` goes through `ResolveMirrorTarget`, which asks for the Codeberg credential alone:
Codeberg pulls each repository from its public address, so no GitHub token is involved.
Every resolve function also returns the credential's `Source` (never the token), and
`repo clone`, `repo fork-sync`, `repo mirror` and `gist clone` log it at Info in a `credential`
field.

<!-- chlog:start -->
## Changelog (chlog) — MANDATORY

If the repository you are working in uses chlog (a `.chlog.yaml` or `.chlog.yml`
config file, or a `.changes/` directory, exists at the project root), the
following is binding and ALWAYS applies: whenever you make ANY change, you MUST
create a changelog fragment as part of the same change — automatically, without
being asked, before committing.

- Do NOT edit CHANGELOG.md directly; it is generated from fragments.
- Create the fragment with:
  `chlog new --kind <Kind> --body '<past-tense description>'`
- Write an apostrophe inside the single-quoted body as `'\''`.
- Valid kinds: Added, Changed, Deprecated, Removed, Fixed, Security
- Choose the kind that best matches the change (e.g., new feature → Added,
  bug fix → Fixed, behavior change → Changed, removal → Removed, security fix → Security).
- If the change is backward-INCOMPATIBLE with the public API (a breaking
  change), you MUST add the `--breaking` flag:
  `chlog new --kind <Kind> --breaking --body '<past-tense description>'`.
  This is the ONLY thing that triggers a major version bump — the kind alone
  never does (per SemVer, major = incompatible change). When unsure whether a
  change breaks compatibility, ask the user instead of guessing.
- Fragments are YAML files in `.changes/unreleased/`; stage them with your commit.
- `chlog check` fails the build when a fragment is missing — never skip it.
<!-- chlog:end -->
