package sandbox

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureWorkspaceDirCreatesIntentSubdir(t *testing.T) {
	root := t.TempDir()
	b := &DockerBackend{cfg: DockerConfig{WorkspaceRoot: root}}
	if err := b.ensureWorkspaceDir("3", "/workspace/i19"); err != nil {
		t.Fatalf("ensureWorkspaceDir: %v", err)
	}
	info, err := os.Stat(filepath.Join(root, "3", "i19"))
	if err != nil {
		t.Fatalf("intent dir not created: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("intent dir is not a directory")
	}
}

func TestEnsureWorkspaceDirSkipsTaskRoot(t *testing.T) {
	root := t.TempDir()
	b := &DockerBackend{cfg: DockerConfig{WorkspaceRoot: root}}
	if err := b.ensureWorkspaceDir("3", "/workspace"); err != nil {
		t.Fatalf("ensureWorkspaceDir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "3", "workspace")); err == nil {
		t.Fatal("task root must not gain a 'workspace' subdir")
	}
}

func TestEnsureWorkspaceDirSkipsNestedAndTraversal(t *testing.T) {
	root := t.TempDir()
	b := &DockerBackend{cfg: DockerConfig{WorkspaceRoot: root}}
	if err := b.ensureWorkspaceDir("3", "/workspace/a/b"); err != nil {
		t.Fatalf("ensureWorkspaceDir: %v", err)
	}
	if err := b.ensureWorkspaceDir("3", "/workspace/../escape"); err != nil {
		t.Fatalf("ensureWorkspaceDir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "escape")); err == nil {
		t.Fatal("traversal must not create dirs outside the task dir")
	}
}
