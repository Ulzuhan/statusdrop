package tests

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestGoVetClean(t *testing.T) {
	if os.Getenv("IN_SUBPROCESS_RUNNER") != "" {
		t.Skip("skipping in subprocess runner")
	}
	cmd := exec.Command("go", "vet", "./...")
	cmd.Dir = ".."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go vet failed: %v\nOutput:\n%s", err, string(out))
	}
	if len(bytes.TrimSpace(out)) != 0 {
		t.Fatalf("go vet produced warnings:\n%s", string(out))
	}
}

func TestStatementCoverageThreshold(t *testing.T) {
	if os.Getenv("IN_SUBPROCESS_RUNNER") != "" {
		t.Skip("skipping in subprocess runner")
	}

	projectDir, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("abs path: %v", err)
	}
	covFile := filepath.Join(projectDir, "coverage.out")

	// Run coverage across all packages with coverpkg=./...
	cmd := exec.Command("go", "test", "-count=1", "-coverprofile="+covFile, "-coverpkg=./...", "./...")
	cmd.Dir = projectDir
	cmd.Env = append(os.Environ(), "IN_SUBPROCESS_RUNNER=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go test -coverprofile failed: %v\nOutput:\n%s", err, string(out))
	}

	// Run go tool cover -func
	funcCmd := exec.Command("go", "tool", "cover", "-func="+covFile)
	funcCmd.Dir = projectDir
	funcOut, err := funcCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go tool cover -func failed: %v\nOutput:\n%s", err, string(funcOut))
	}

	lines := strings.Split(string(funcOut), "\n")
	var totalLine string
	for _, l := range lines {
		if strings.HasPrefix(l, "total:") {
			totalLine = l
		} else if strings.Contains(l, "0.0%") || strings.Contains(l, "50.0%") {
			t.Logf("Low coverage: %s", l)
		}
	}
	if totalLine == "" {
		t.Fatalf("no total coverage line in output:\n%s", string(funcOut))
	}

	fields := strings.Fields(totalLine)
	if len(fields) < 3 {
		t.Fatalf("unexpected total line: %q", totalLine)
	}
	pctStr := strings.TrimSuffix(fields[len(fields)-1], "%")
	pct, err := strconv.ParseFloat(pctStr, 64)
	if err != nil {
		t.Fatalf("failed to parse coverage percent %q: %v", pctStr, err)
	}

	t.Logf("Total statement coverage: %.1f%% (required: >= 81.4%%)", pct)
	if pct < 81.4 {
		t.Fatalf("statement coverage %.1f%% is below required threshold 81.4%%", pct)
	}
}

func TestStandaloneProductionBinaryBuild(t *testing.T) {
	if os.Getenv("IN_SUBPROCESS_RUNNER") != "" {
		t.Skip("skipping in subprocess runner")
	}

	projectDir, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("abs path: %v", err)
	}
	binPath := filepath.Join(projectDir, "statusdrop")
	_ = os.Remove(binPath)

	cmd := exec.Command("go", "build", "-ldflags=-s -w", "-o", binPath, "./cmd/statusdrop")
	cmd.Dir = projectDir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("CGO_ENABLED=0 go build failed: %v\nOutput:\n%s", err, string(out))
	}

	info, err := os.Stat(binPath)
	if err != nil {
		t.Fatalf("failed to stat built binary: %v", err)
	}

	sizeMB := float64(info.Size()) / (1024 * 1024)
	t.Logf("Production binary built successfully: %s (%.2f MB, %d bytes)", binPath, sizeMB, info.Size())

	if info.Size() < 5*1024*1024 || info.Size() > 25*1024*1024 {
		t.Fatalf("binary size unexpected: %.2f MB", sizeMB)
	}

	// Verify pure Go / no CGO by inspecting with file command or symbols
	fileCmd := exec.Command("file", binPath)
	fileOut, err := fileCmd.CombinedOutput()
	if err == nil {
		t.Logf("file command output: %s", strings.TrimSpace(string(fileOut)))
	}
}
