package main

import (
	"os"
	"path/filepath"
	"slices"

	"github.com/rios0rios0/cliforge/pkg/selfupdate"
	"github.com/rios0rios0/dev-toolkit/internal/docker"
	"github.com/rios0rios0/dev-toolkit/internal/gist"
	"github.com/rios0rios0/dev-toolkit/internal/project"
	"github.com/rios0rios0/dev-toolkit/internal/repo"
	"github.com/rios0rios0/dev-toolkit/internal/system"
	logger "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

//nolint:gochecknoglobals // build-time variables set via ldflags
var (
	version    = "dev"
	repoOwner  = "rios0rios0"
	repoName   = "dev-toolkit"
	binaryName = "dev"
)

// runUpdateCheck performs the cliforge update check, skipping local dev builds and
// the commands checksForUpdates leaves out.
func runUpdateCheck(command *cobra.Command) {
	if version == "dev" || !checksForUpdates(command) {
		return
	}
	selfupdate.NewCommand(repoOwner, repoName, binaryName, version).CheckForUpdates()
}

// checksForUpdates reports whether running command also checks for a newer
// release. The self-update and version subcommands skip it, to avoid redundant
// GitHub API calls and to keep `dev version` as stdout-only for script/pipe
// compatibility, and so does
// shell completion: `completion` runs from a shell's startup file every time a
// shell starts, and cobra's hidden `__complete` on every TAB press. Both exit at
// once, so a lookup started there would never be read and would only use up the
// day's update check. `completion bash` is named `bash`, so a command is judged
// by its ancestor directly under the root.
func checksForUpdates(command *cobra.Command) bool {
	for command.HasParent() && command.Parent().HasParent() {
		command = command.Parent()
	}
	return !slices.Contains([]string{
		"self-update", "version", "completion", cobra.ShellCompRequestCmd,
	}, command.Name())
}

func main() {
	rootCmd := &cobra.Command{
		Use:     "dev",
		Version: version,
		Short:   "Developer workspace toolkit",
		PersistentPreRun: func(cmd *cobra.Command, _ []string) {
			runUpdateCheck(cmd)
		},
		Run: func(cmd *cobra.Command, _ []string) {
			_ = cmd.Help()
		},
	}

	repoCmd := &cobra.Command{
		Use:   "repo",
		Short: "Repository management commands",
	}
	repoCmd.AddCommand(newCloneCmd())
	repoCmd.AddCommand(newSyncCmd())
	repoCmd.AddCommand(newForkSyncCmd())
	repoCmd.AddCommand(newPruneCmd())
	repoCmd.AddCommand(newWorktreeCmd())
	repoCmd.AddCommand(newMirrorCmd())
	repoCmd.AddCommand(newFailoverCmd())
	repoCmd.AddCommand(newRestoreCmd())

	projectCmd := &cobra.Command{
		Use:   "project",
		Short: "Project language detection and management commands",
	}
	projectCmd.AddCommand(newProjectStartCmd())
	projectCmd.AddCommand(newProjectBuildCmd())
	projectCmd.AddCommand(newProjectLintCmd())
	projectCmd.AddCommand(newProjectTestCmd())
	projectCmd.AddCommand(newProjectSASTCmd())
	projectCmd.AddCommand(newProjectStopCmd())
	projectCmd.AddCommand(newProjectInfoCmd())
	projectCmd.AddCommand(newProjectUseCmd())

	gistCmd := &cobra.Command{
		Use:   "gist",
		Short: "GitHub gist management commands",
	}
	gistCmd.AddCommand(newGistCloneCmd())
	gistCmd.AddCommand(newGistSyncCmd())

	dockerCmd := &cobra.Command{
		Use:   "docker",
		Short: "Docker environment management commands",
	}
	dockerCmd.AddCommand(newDockerIPsCmd())
	dockerCmd.AddCommand(newDockerResetCmd())

	systemCmd := &cobra.Command{
		Use:   "system",
		Short: "System utility commands",
	}
	systemCmd.AddCommand(newSystemTop5SizeCmd())
	systemCmd.AddCommand(newSystemClearHistoryCmd())
	systemCmd.AddCommand(newSystemCleanupCmd())
	if system.IsLinux() {
		systemCmd.AddCommand(newSystemClearLogsCmd())
	}

	rootCmd.AddCommand(repoCmd)
	rootCmd.AddCommand(gistCmd)
	rootCmd.AddCommand(projectCmd)
	rootCmd.AddCommand(dockerCmd)
	rootCmd.AddCommand(systemCmd)
	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newSelfUpdateCmd())

	if err := rootCmd.Execute(); err != nil {
		logger.Fatal(err)
	}
}

func newCloneCmd() *cobra.Command {
	var dryRun bool
	var includeArchived bool
	var pruneWorktrees bool

	cmd := &cobra.Command{
		Use:   "clone <ssh-alias> [root-dir]",
		Short: "Clone missing repositories from a Git provider",
		Long: `Discovers repositories from the Git provider, compares with local directories,
clones missing repos via SSH, and optionally removes extra local repos. Before
removing one it asks, naming the credential the provider did not return it for:
a token that cannot see a repository leaves it out just as a deletion does.

Linked worktrees are not part of that comparison: they are extra checkouts of
repositories that do exist on the remote. Pass --prune-worktrees to also run the
worktree cleanup pass (the same one as "dev repo worktree prune") afterwards.`,
		Args: cobra.RangeArgs(1, repo.MaxCloneArgs()),
		RunE: func(_ *cobra.Command, args []string) error {
			sshAlias := args[0]
			rootDir, _ := os.Getwd()
			if len(args) > 1 {
				rootDir = args[1]
			}
			rootDir = filepath.Clean(rootDir)

			providerName, owner, detectErr := repo.DetectProviderAndOwner(rootDir)
			if detectErr != nil {
				return detectErr
			}
			provider, credentialSource, resolveErr := repo.ResolveProviderForOwner(providerName, owner)
			if resolveErr != nil {
				return resolveErr
			}

			return repo.RunClone(repo.CloneConfig{
				RootDir:          rootDir,
				SSHAlias:         sshAlias,
				DryRun:           dryRun,
				IncludeArchived:  includeArchived,
				PruneWorktrees:   pruneWorktrees,
				Provider:         provider,
				CredentialSource: credentialSource,
				Runner:           &repo.DefaultGitRunner{},
				Output:           os.Stderr,
				Input:            os.Stdin,
			})
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show what would be done without making changes")
	cmd.Flags().BoolVar(&includeArchived, "include-archived", false, "include archived repositories")
	cmd.Flags().BoolVar(&pruneWorktrees, "prune-worktrees", false,
		"also clean up disposable linked worktrees after cloning")

	return cmd
}

func newSyncCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "sync [root-dir]",
		Short: "Sync all repositories under a directory",
		Long: `For each repository found under the root directory, fetches all remotes,
rebases the default branch, and preserves any uncommitted work via WIP commits.
The default branch is detected per repository from the remote's HEAD, never
assumed to be main; a repository whose default branch cannot be detected is
reported as failed and left untouched.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			rootDir, _ := os.Getwd()
			if len(args) > 0 {
				rootDir = args[0]
			}
			rootDir = filepath.Clean(rootDir)
			return repo.RunSync(rootDir, &repo.DefaultGitRunner{}, os.Stderr)
		},
	}
}

func newForkSyncCmd() *cobra.Command {
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "fork-sync [root-dir]",
		Short: "Sync forked repositories with their upstream parent",
		Long: `For each forked repository under the root directory, fetches the upstream
parent, rebases the tracking branch, and pushes to origin. If rebase conflicts
occur, creates a fork-sync/upstream branch and pushes it for manual resolution.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			rootDir, _ := os.Getwd()
			if len(args) > 0 {
				rootDir = args[0]
			}
			rootDir = filepath.Clean(rootDir)

			providerName := mustDetectProvider(rootDir)
			provider, forkResolver, credentialSource, resolveErr := repo.ResolveForkSync(providerName)
			if resolveErr != nil {
				return resolveErr
			}

			return repo.RunForkSync(repo.ForkSyncConfig{
				RootDir:          rootDir,
				DryRun:           dryRun,
				Provider:         provider,
				Resolver:         forkResolver,
				CredentialSource: credentialSource,
				Runner:           &repo.DefaultGitRunner{},
				Output:           repo.NewLogger(os.Stderr),
			})
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show what would be done without making changes")

	return cmd
}

func newPruneCmd() *cobra.Command {
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "prune [root-dir]",
		Short: "Delete local branches that have been merged into the default branch",
		Long: `For each repository found one level deep under the root directory,
lists local branches merged into the default branch and deletes them.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			rootDir, _ := os.Getwd()
			if len(args) > 0 {
				rootDir = args[0]
			}
			rootDir = filepath.Clean(rootDir)
			return repo.RunPrune(rootDir, &repo.DefaultGitRunner{}, dryRun, os.Stderr)
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show which branches would be deleted without deleting them")

	return cmd
}

func newWorktreeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "worktree",
		Short: "Inspect and clean up linked Git worktrees",
	}
	cmd.AddCommand(newWorktreeListCmd())
	cmd.AddCommand(newWorktreePruneCmd())
	return cmd
}

func newWorktreeListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list [root-dir]",
		Short: "List linked worktrees and whether they are disposable",
		Long: `For each repository found under the root directory, lists every linked
worktree together with the reason it is either disposable or protected.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return repo.RunWorktreeList(rootDirFromArgs(args), &repo.DefaultGitRunner{}, os.Stderr)
		},
	}
}

func newWorktreePruneCmd() *cobra.Command {
	var dryRun bool
	var assumeYes bool

	cmd := &cobra.Command{
		Use:   "prune [root-dir]",
		Short: "Remove disposable linked worktrees",
		Long: `For each repository found under the root directory, removes linked worktrees
that are no longer useful: stale registrations whose directory is gone, worktrees
living outside the root directory, worktrees whose branch is merged into the
default branch, and worktrees whose upstream branch was deleted on the remote.

Removal always goes through "git worktree remove", so the parent repository's
metadata stays consistent. Worktrees that are locked, on a detached HEAD, hold
uncommitted changes, or hold unpushed commits are never removed. Each removal is
confirmed interactively unless --yes is given.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return repo.RunWorktreePrune(repo.WorktreePruneConfig{
				RootDir:   rootDirFromArgs(args),
				DryRun:    dryRun,
				AssumeYes: assumeYes,
				Runner:    &repo.DefaultGitRunner{},
				Output:    os.Stderr,
				Input:     os.Stdin,
			})
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show which worktrees would be removed without removing them")
	cmd.Flags().BoolVar(&assumeYes, "yes", false, "remove without prompting for confirmation")

	return cmd
}

// rootDirFromArgs resolves the optional root-dir argument, defaulting to the
// current working directory. The result is absolute so it can be compared against
// the absolute paths git reports for worktrees.
func rootDirFromArgs(args []string) string {
	rootDir, _ := os.Getwd()
	if len(args) > 0 {
		rootDir = args[0]
	}
	if abs, err := filepath.Abs(rootDir); err == nil {
		return abs
	}
	return filepath.Clean(rootDir)
}

func newGistCloneCmd() *cobra.Command {
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "clone <ssh-alias> [root-dir]",
		Short: "Clone missing GitHub gists for a user",
		Long: `Discovers gists from GitHub for the owner inferred from the root path
(.../gist.github.com/<owner>), compares with local directories, and clones
missing gists via SSH. Each gist lands directly under that directory at
<root-dir>/<slug>, where the slug is derived from the gist description
(or the gist ID when blank).`,
		Args: cobra.RangeArgs(1, gist.MaxCloneArgs()),
		RunE: func(_ *cobra.Command, args []string) error {
			sshAlias := args[0]
			rootDir, _ := os.Getwd()
			if len(args) > 1 {
				rootDir = args[1]
			}
			rootDir = filepath.Clean(rootDir)

			owner, ownerErr := gist.DetectOwner(rootDir)
			if ownerErr != nil {
				return ownerErr
			}

			provider, credentialSource, providerErr := gist.ResolveProvider()
			if providerErr != nil {
				return providerErr
			}

			return gist.RunClone(gist.CloneConfig{
				RootDir:          rootDir,
				Owner:            owner,
				SSHAlias:         sshAlias,
				DryRun:           dryRun,
				Provider:         provider,
				CredentialSource: credentialSource,
				Runner:           &repo.DefaultGitRunner{},
				Output:           os.Stderr,
			})
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show what would be done without making changes")

	return cmd
}

func newGistSyncCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "sync [root-dir]",
		Short: "Sync all GitHub gists under a directory",
		Long: `For each gist repository found under the root directory, fetches all
remotes, rebases the default branch, and preserves uncommitted work via
WIP commits (same workflow as 'dev repo sync').`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			rootDir, _ := os.Getwd()
			if len(args) > 0 {
				rootDir = args[0]
			}
			rootDir = filepath.Clean(rootDir)
			return gist.RunSync(rootDir, &repo.DefaultGitRunner{}, os.Stderr)
		},
	}
}

func newProjectConfig(args []string) project.Config {
	repoPath := ""
	if len(args) > 0 {
		repoPath = args[0]
	}
	return project.Config{
		RepoPath:     repoPath,
		Detector:     project.NewDefaultLanguageDetector(),
		ConfigReader: &project.FileConfigReader{},
		Runner: &project.DefaultCommandRunner{
			Stdin:  os.Stdin,
			Stdout: os.Stdout,
			Stderr: os.Stderr,
		},
		Output: os.Stderr,
	}
}

func newProjectStartCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "start [path]",
		Short: "Detect language and run the project start command",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return project.RunStartWithDeps(newProjectConfig(args))
		},
	}
}

func newProjectBuildCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "build [path]",
		Short: "Detect language and run the project build commands",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return project.RunBuild(newProjectConfig(args))
		},
	}
}

func newProjectLintCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "lint [path]",
		Short: "Detect language and run the project lint commands",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return project.RunLint(newProjectConfig(args))
		},
	}
}

func newProjectTestCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "test [path]",
		Short: "Detect language and run the project test commands",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return project.RunTest(newProjectConfig(args))
		},
	}
}

func newProjectSASTCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "sast [path]",
		Short: "Detect language and run SAST security analysis tools",
		Long: `Runs the full SAST (Static Application Security Testing) suite:
CodeQL, Semgrep, Trivy, Hadolint, and Gitleaks.

Each tool runs independently -- failures in one tool do not prevent others from running.
Reports are written to build/reports/<tool>/.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return project.RunSAST(newProjectConfig(args))
		},
	}
}

func newProjectStopCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stop [path]",
		Short: "Detect language and run the project stop command",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return project.RunStopWithDeps(newProjectConfig(args))
		},
	}
}

func newProjectInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "info [path]",
		Short: "Detect language and show project information",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return project.RunInfo(newProjectConfig(args))
		},
	}
}

func newProjectUseCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "use [path]",
		Short: "Detect language and print shell commands to switch to the required SDK version",
		Long: `Reads the required SDK version from project files (go.mod, .nvmrc, pyproject.toml),
compares with the currently installed version, and prints shell commands to stdout.

Use with eval to switch versions in the current shell:
  eval "$(dev project use .)"

Or define a shell function:
  dev-use() { eval "$(dev project use "${1:-.}")"; }`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			cfg := newProjectConfig(args)
			cfg.Stdout = os.Stdout
			cfg.Output = os.Stderr
			return project.RunUse(cfg)
		},
	}
}

func newDockerIPsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ips",
		Short: "List IP addresses of all running Docker containers",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return docker.RunIPs(&docker.DefaultRunner{}, os.Stdout)
		},
	}
}

func newDockerResetCmd() *cobra.Command {
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "reset",
		Short: "Stop all containers and prune all Docker resources",
		Long: `Stops all running containers, then prunes stopped containers,
volumes, networks, and the build cache.`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return docker.RunReset(&docker.DefaultRunner{}, dryRun, os.Stderr)
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show what would be done without making changes")

	return cmd
}

func newMirrorCmd() *cobra.Command {
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "mirror <ssh-alias> [source-dir]",
		Short: "Create Codeberg pull mirrors for all repositories",
		Long: `For each repository under the source directory, creates a pull mirror
on Codeberg via the Forgejo migration API and adds a 'codeberg' remote locally.

Requires the CODEBERG_TOKEN environment variable. No GitHub token is read:
Codeberg pulls each repository from its public GitHub address.`,
		Args: cobra.RangeArgs(1, repo.MaxMirrorArgs()),
		RunE: func(_ *cobra.Command, args []string) error {
			sshAlias := args[0]
			sourceDir, _ := os.Getwd()
			if len(args) > 1 {
				sourceDir = args[1]
			}
			sourceDir = filepath.Clean(sourceDir)

			targetProvider, targetCredentialSource, targetErr := repo.ResolveMirrorTarget()
			if targetErr != nil {
				return targetErr
			}

			return repo.RunMirror(repo.MirrorConfig{
				SourceDir:              sourceDir,
				SSHAlias:               sshAlias,
				DryRun:                 dryRun,
				TargetProvider:         targetProvider,
				TargetCredentialSource: targetCredentialSource,
				Runner:                 &repo.DefaultGitRunner{},
				Output:                 repo.NewLogger(os.Stderr),
			})
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show what would be done without making changes")

	return cmd
}

func newFailoverCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "failover [root-dir]",
		Short: "Switch all repos from GitHub to Codeberg as primary remote",
		Long: `For each repository that has a 'codeberg' remote, renames 'origin' to 'github'
and 'codeberg' to 'origin'. This makes all tooling use Codeberg during GitHub outages.

Use 'dev repo restore' to switch back after GitHub recovers.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			rootDir, _ := os.Getwd()
			if len(args) > 0 {
				rootDir = args[0]
			}
			rootDir = filepath.Clean(rootDir)
			return repo.RunFailover(repo.FailoverConfig{
				RootDir: rootDir,
				Runner:  &repo.DefaultGitRunner{},
				Output:  repo.NewLogger(os.Stderr),
			})
		},
	}
}

func newRestoreCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "restore [root-dir]",
		Short: "Restore GitHub as primary remote after a failover",
		Long: `For each repository in failover state (has 'github' remote), pushes any
Codeberg-only commits to GitHub, then renames remotes back to normal
('origin' -> 'codeberg', 'github' -> 'origin').`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			rootDir, _ := os.Getwd()
			if len(args) > 0 {
				rootDir = args[0]
			}
			rootDir = filepath.Clean(rootDir)
			return repo.RunRestore(repo.RestoreConfig{
				RootDir: rootDir,
				Runner:  &repo.DefaultGitRunner{},
				Output:  repo.NewLogger(os.Stderr),
			})
		},
	}
}

func newSystemTop5SizeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "top5size [dir]",
		Short: "Show the top 5 largest items in a directory",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			dir, _ := os.Getwd()
			if len(args) > 0 {
				dir = args[0]
			}
			dir = filepath.Clean(dir)
			return system.RunTop5Size(
				&system.DefaultRunner{},
				&system.DefaultFileSystem{},
				dir,
				!system.IsAndroid(),
				os.Stdout,
			)
		},
	}
}

func newSystemClearHistoryCmd() *cobra.Command {
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "clear-history",
		Short: "Clear shell history and leftover dotfiles",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return system.RunClearHistory(&system.DefaultFileSystem{}, dryRun, os.Stderr)
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show what would be removed without removing")

	return cmd
}

func newSystemCleanupCmd() *cobra.Command {
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "cleanup",
		Short: "Reclaim disk space by clearing caches and obsolete tool downloads",
		Long: `Cleans up caches, transient downloads, and obsolete tool-version
artifacts under $HOME. Credentials, configs, shell history, and installed
SDK runtimes are never touched.`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return system.RunCleanup(system.CleanupConfig{
				Runner: &system.DefaultRunner{},
				FS:     &system.DefaultFileSystem{},
				DryRun: dryRun,
				Output: os.Stderr,
			})
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show what would be removed without removing")

	return cmd
}

func newSystemClearLogsCmd() *cobra.Command {
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "clear-logs",
		Short: "Remove log files older than 5 days from /var/log (requires sudo)",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return system.RunClearLogs(&system.DefaultRunner{}, dryRun, os.Stderr)
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show what would be removed without removing")

	return cmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show dev-toolkit version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			cmd.Printf("%s\n", version)
		},
	}
}

func newSelfUpdateCmd() *cobra.Command {
	var dryRun, force bool

	cmd := &cobra.Command{
		Use:   "self-update",
		Short: "Update dev-toolkit to the latest version",
		Long: "Download the latest version of dev-toolkit from GitHub releases and install it once the archive " +
			"matches the release's checksums and gh attestation verify proves its build provenance. " +
			"DEV_ATTESTATION (auto, require or skip) sets what happens when gh cannot verify it.",
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			c := selfupdate.NewCommand(repoOwner, repoName, binaryName, version).
				WithAttestation(selfUpdateAttestation())
			return c.Execute(dryRun, force)
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show what would be updated without performing it")
	cmd.Flags().BoolVar(&force, "force", false, "skip confirmation prompts")

	return cmd
}

func mustDetectProvider(rootDir string) string {
	providerName, _, err := repo.DetectProviderAndOwner(rootDir)
	if err != nil {
		logger.Fatal(err)
	}
	return providerName
}
