package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveRuntimeFile_AcceptsFileInRuntime(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "Dockerfile")
	if err := os.WriteFile(target, []byte("FROM scratch\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := resolveRuntimeFile(dir, "Dockerfile")
	if err != nil {
		t.Fatalf("resolveRuntimeFile: %v", err)
	}
	if got != target {
		t.Errorf("got %q, want %q", got, target)
	}
}

func TestResolveRuntimeFile_AcceptsNestedFile(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "agent-home")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(sub, "README.md")
	if err := os.WriteFile(target, []byte("# hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := resolveRuntimeFile(dir, "agent-home/README.md")
	if err != nil {
		t.Fatalf("resolveRuntimeFile: %v", err)
	}
	if got != target {
		t.Errorf("got %q, want %q", got, target)
	}
}

func TestResolveRuntimeFile_RejectsParentEscape(t *testing.T) {
	dir := t.TempDir()
	if _, err := resolveRuntimeFile(dir, "../etc/passwd"); err == nil {
		t.Fatal("want error for parent escape, got nil")
	} else if !strings.Contains(err.Error(), "escapes") {
		t.Errorf("error = %v, want it to mention 'escapes'", err)
	}
}

func TestResolveRuntimeFile_RejectsAbsolutePath(t *testing.T) {
	dir := t.TempDir()
	if _, err := resolveRuntimeFile(dir, "/etc/passwd"); err == nil {
		t.Fatal("want error for absolute path, got nil")
	}
}

func TestResolveRuntimeFile_RejectsDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "agent-home"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := resolveRuntimeFile(dir, "agent-home"); err == nil {
		t.Fatal("want error for directory, got nil")
	} else if !strings.Contains(err.Error(), "directory") {
		t.Errorf("error = %v, want it to mention 'directory'", err)
	}
}

func TestResolveRuntimeFile_RejectsMissingFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := resolveRuntimeFile(dir, "nope.txt"); err == nil {
		t.Fatal("want error for missing file, got nil")
	}
}

func TestResolveRuntimeFile_RejectsSymlinkEscape(t *testing.T) {
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "secret")
	if err := os.WriteFile(outsideFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	link := filepath.Join(dir, "leak")
	if err := os.Symlink(outsideFile, link); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	if _, err := resolveRuntimeFile(dir, "leak"); err == nil {
		t.Fatal("want error for symlink escape, got nil")
	} else if !strings.Contains(err.Error(), "escapes") {
		t.Errorf("error = %v, want it to mention 'escapes'", err)
	}
}

func TestResolveRuntimeFile_AllowsSymlinkInsideRuntime(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.txt")
	if err := os.WriteFile(target, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.txt")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	got, err := resolveRuntimeFile(dir, "link.txt")
	if err != nil {
		t.Fatalf("resolveRuntimeFile: %v", err)
	}
	if got != link {
		t.Errorf("got %q, want %q (the link path, not the resolved target)", got, link)
	}
}
