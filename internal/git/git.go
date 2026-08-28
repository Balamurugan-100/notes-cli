package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Git struct {
	notesDir string
}

func New(root string) *Git {
	return &Git{notesDir: filepath.Join(root, ".notes")}
}

func (g *Git) Init() error {
	return g.run("init")
}

func (g *Git) AddRemote(name, url string) error {
	return g.run("remote", "add", name, url)
}

func (g *Git) SetRemoteURL(name, url string) error {
	return g.run("remote", "set-url", name, url)
}

func (g *Git) Status() (string, error) {
	return g.output("status")
}

func (g *Git) Fetch() error {
	return g.run("fetch", "origin")
}

func (g *Git) Pull() error {
	branch, err := g.output("branch", "--show-current")
	if err != nil {
		return g.run("pull", "--rebase", "--autostash")
	}
	branch = strings.TrimSpace(branch)
	if branch == "" {
		return g.run("pull", "--rebase", "--autostash")
	}
	return g.run("pull", "--rebase", "--autostash", "origin", branch)
}

func (g *Git) Push() error {
	branch, err := g.output("branch", "--show-current")
	if err != nil {
		return g.run("push")
	}
	return g.run("push", "--set-upstream", "origin", strings.TrimSpace(branch))
}

func (g *Git) Stash() error {
	return g.run("stash")
}

func (g *Git) StashPop() error {
	return g.run("stash", "pop")
}

func (g *Git) AddAll() error {
	return g.run("add", "-A")
}

func (g *Git) Commit(msg string) error {
	return g.run("commit", "-m", msg)
}

func (g *Git) Sync() error {
	if err := g.AddAll(); err != nil {
		return fmt.Errorf("git add: %w", err)
	}

	// check if there's anything to commit
	status, _ := g.output("status", "--porcelain")
	if strings.TrimSpace(status) == "" {
		fmt.Println("nothing to commit")
	} else {
		if err := g.Commit("sync: update notes"); err != nil {
			return fmt.Errorf("git commit: %w", err)
		}
		fmt.Println("committed")
	}

	if !g.HasRemote() {
		fmt.Println("no remote configured, skipping push")
		return nil
	}

	// fetch and rebase onto remote to avoid non-fast-forward pushes
	if err := g.Fetch(); err != nil {
		return fmt.Errorf("git fetch: %w", err)
	}

	branch, err := g.output("branch", "--show-current")
	if err != nil || strings.TrimSpace(branch) == "" {
		branch = "master"
	} else {
		branch = strings.TrimSpace(branch)
	}

	// if remote branch doesn't exist yet, just push
	if _, err := g.output("rev-parse", "--verify", "origin/"+branch); err != nil {
		if err := g.Push(); err != nil {
			return fmt.Errorf("git push: %w", err)
		}
		fmt.Println("pushed")
		return nil
	}

	// rebase will be a no-op if already up-to-date
	fmt.Printf("rebasing onto origin/%s...\n", branch)
	if err := g.run("rebase", "origin/"+branch); err != nil {
		_ = g.run("rebase", "--abort")
		return fmt.Errorf("rebase failed: conflicts detected in %s - resolve manually (notes are encrypted personal data, refusing to auto-discard edits): %w", g.notesDir, err)
	}

	if err := g.Push(); err != nil {
		return fmt.Errorf("git push: %w", err)
	}
	fmt.Println("pushed")
	return nil
}

func (g *Git) IsRepo() bool {
	return g.run("rev-parse", "--git-dir") == nil
}

func (g *Git) run(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.notesDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "GIT_EDITOR=true", "EDITOR=true", "VISUAL=true")
	return cmd.Run()
}

func (g *Git) output(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.notesDir
	cmd.Env = append(os.Environ(), "GIT_EDITOR=true", "EDITOR=true", "VISUAL=true")
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func (g *Git) HasRemote() bool {
	out, err := g.output("remote")
	if err != nil {
		return false
	}
	return strings.TrimSpace(out) != ""
}
