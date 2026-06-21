package cmd

import (
	"reflect"
	"testing"
)

func TestResolveEditor_VisualOverridesEditor(t *testing.T) {
	getenv := func(k string) string {
		switch k {
		case "VISUAL":
			return "code --wait"
		case "EDITOR":
			return "vim"
		}
		return ""
	}
	got, err := resolveEditor(getenv)
	if err != nil {
		t.Fatalf("resolveEditor: %v", err)
	}
	want := []string{"code", "--wait"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("argv = %v, want %v", got, want)
	}
}

func TestResolveEditor_FallsBackToEditor(t *testing.T) {
	getenv := func(k string) string {
		if k == "EDITOR" {
			return "vim"
		}
		return ""
	}
	got, err := resolveEditor(getenv)
	if err != nil {
		t.Fatalf("resolveEditor: %v", err)
	}
	if !reflect.DeepEqual(got, []string{"vim"}) {
		t.Errorf("argv = %v, want [vim]", got)
	}
}

func TestResolveEditor_SkipsBlankVisual(t *testing.T) {
	getenv := func(k string) string {
		switch k {
		case "VISUAL":
			return "   "
		case "EDITOR":
			return "nano"
		}
		return ""
	}
	got, err := resolveEditor(getenv)
	if err != nil {
		t.Fatalf("resolveEditor: %v", err)
	}
	if !reflect.DeepEqual(got, []string{"nano"}) {
		t.Errorf("argv = %v, want [nano]", got)
	}
}

func TestResolveEditor_ErrorsWhenUnset(t *testing.T) {
	getenv := func(string) string { return "" }
	if _, err := resolveEditor(getenv); err == nil {
		t.Fatal("resolveEditor: want error when no editor env set, got nil")
	}
}

func TestResolveEditor_MultiFlag(t *testing.T) {
	getenv := func(k string) string {
		if k == "EDITOR" {
			return "emacs -nw -Q"
		}
		return ""
	}
	got, err := resolveEditor(getenv)
	if err != nil {
		t.Fatalf("resolveEditor: %v", err)
	}
	want := []string{"emacs", "-nw", "-Q"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("argv = %v, want %v", got, want)
	}
}
