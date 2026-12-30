package provider

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// Ignored files, such as provider binaries under .terraform, can take gigabytes.
// They must not be read to find out whether the worktree is clean, so an ignored
// file that cannot be opened must not matter.
func TestIsClean_doesNotReadIgnoredFiles(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read files regardless of their mode")
	}

	dir := t.TempDir()
	write := func(name string, mode os.FileMode) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(".terraform/\n"), mode); err != nil {
			t.Fatal(err)
		}
	}

	repo, err := git.PlainInit(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	write(".gitignore", 0644)
	wt, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := wt.Add(".gitignore"); err != nil {
		t.Fatal(err)
	}
	_, err = wt.Commit("test commit", &git.CommitOptions{
		Author: &object.Signature{Name: "Terraform User", Email: "terraform@example.com", When: time.Now()},
	})
	if err != nil {
		t.Fatal(err)
	}

	write("stack/.terraform/providers/provider", 0000)
	clean, err := IsClean(repo)
	if err != nil {
		t.Fatal(err)
	}
	if !clean {
		t.Error("an ignored file must not make the worktree dirty")
	}

	write("stack/main.tf", 0644)
	clean, err = IsClean(repo)
	if err != nil {
		t.Fatal(err)
	}
	if clean {
		t.Error("an untracked file must make the worktree dirty")
	}
}
