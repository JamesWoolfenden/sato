package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// buildSato compiles the real binary so the exit status of the actual entry
// point can be observed.
func buildSato(t *testing.T) string {
	t.Helper()

	bin := filepath.Join(t.TempDir(), "sato-test.exe")

	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}

	return bin
}

func exitCode(t *testing.T, err error) int {
	t.Helper()

	if err == nil {
		return 0
	}

	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}

	t.Fatalf("could not run binary: %v", err)

	return -1
}

func TestParseFailureExitsNonZero(t *testing.T) {
	bin := buildSato(t)
	dir := t.TempDir()

	bad := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(bad, []byte("Resources: [unterminated"), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := map[string][]string{
		"missing file": {"parse", "-f", filepath.Join(dir, "missing.yaml"), "-d", filepath.Join(dir, "out1")},
		"invalid file": {"parse", "-f", bad, "-d", filepath.Join(dir, "out2")},
	}

	for name, args := range cases {
		args := args

		t.Run(name, func(t *testing.T) {
			err := exec.Command(bin, args...).Run()
			if code := exitCode(t, err); code == 0 {
				t.Fatalf("sato %v exited 0, want non-zero", args)
			}
		})
	}
}

func TestParseSuccessExitsZero(t *testing.T) {
	bin := buildSato(t)
	dest := t.TempDir()

	out, err := exec.Command(bin, "parse", "-f", "examples/template.yaml", "-d", dest).CombinedOutput()
	if code := exitCode(t, err); code != 0 {
		t.Fatalf("valid parse exited %d\n%s", code, out)
	}
}

func TestBisectFailureExitsNonZero(t *testing.T) {
	bin := buildSato(t)
	dir := t.TempDir()

	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := map[string][]string{
		"missing file": {"bisect", "-f", filepath.Join(dir, "missing.json"), "-d", filepath.Join(dir, "out1")},
		"invalid file": {"bisect", "-f", bad, "-d", filepath.Join(dir, "out2")},
	}

	for name, args := range cases {
		args := args

		t.Run(name, func(t *testing.T) {
			err := exec.Command(bin, args...).Run()
			if code := exitCode(t, err); code == 0 {
				t.Fatalf("sato %v exited 0, want non-zero", args)
			}
		})
	}
}

func TestBisectSuccessExitsZero(t *testing.T) {
	bin := buildSato(t)
	dest := t.TempDir()

	out, err := exec.Command(bin, "bisect", "-f", "examples/arm/smallest.json", "-d", dest).CombinedOutput()
	if code := exitCode(t, err); code != 0 {
		t.Fatalf("valid bisect exited %d\n%s", code, out)
	}
}
