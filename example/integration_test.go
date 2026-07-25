package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestExampleLoadsNativeLibrary(t *testing.T) {
	packageDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("get package directory: %v", err)
	}

	tempDir := t.TempDir()
	libraryPath := filepath.Join(tempDir, "libhello.so")
	binaryPath := filepath.Join(tempDir, "fakejni-example")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	runTestCommand(t, ctx, tempDir, filepath.Join(packageDir, "java", "build.sh"), libraryPath)
	runTestCommand(t, ctx, packageDir, "go", "build", "-o", binaryPath, ".")
	output := runTestCommand(t, ctx, packageDir, binaryPath, "-library", libraryPath)

	for _, expected := range [][]byte{
		[]byte("JNI OnLoad CALL"),
		[]byte("[DEBUG] Releasing Hello from Go!"),
		[]byte("Hello, Hello from Go!"),
	} {
		if !bytes.Contains(output, expected) {
			t.Errorf("example output %q does not contain %q", output, expected)
		}
	}
}

func runTestCommand(t *testing.T, ctx context.Context, dir, name string, args ...string) []byte {
	t.Helper()

	command := exec.CommandContext(ctx, name, args...)
	command.Dir = dir
	output, err := command.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("%s timed out: %v\n%s", name, ctx.Err(), output)
	}
	if err != nil {
		t.Fatalf("%s failed: %v\n%s", name, err, output)
	}
	return output
}
