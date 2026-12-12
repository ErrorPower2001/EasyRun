package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestPickFileProjectTakesOver(t *testing.T) {
	project := t.TempDir()
	exeDir := t.TempDir()

	projectRun := filepath.Join(project, "EasyRun.run")
	writeFile(t, projectRun, "probe.exe\n")
	writeFile(t, filepath.Join(project, "EasyRun.env"), "MODE=project\n")
	writeFile(t, filepath.Join(exeDir, "EasyRun.run"), "probe.exe\n")
	writeFile(t, filepath.Join(exeDir, "EasyRun.env"), "MODE=exe\n")

	if got := pickFile("EasyRun.run", project, exeDir); got != projectRun {
		t.Errorf("run file = %q, want %q", got, projectRun)
	}
}

// A .env without a .run does not take over; the run file alone decides the
// directory, and the .env is loaded from that same directory.
func TestPickFileEnvOnlyProjectIsIgnored(t *testing.T) {
	project := t.TempDir()
	exeDir := t.TempDir()

	writeFile(t, filepath.Join(project, "EasyRun.env"), "MODE=project\n")
	exeRun := filepath.Join(exeDir, "EasyRun.run")
	writeFile(t, exeRun, "probe.exe\n")
	writeFile(t, filepath.Join(exeDir, "EasyRun.env"), "MODE=exe\n")

	if got := pickFile("EasyRun.run", project, exeDir); got != exeRun {
		t.Errorf("run file = %q, want %q", got, exeRun)
	}
}

func TestPickFileFallsBackToExeDir(t *testing.T) {
	project := t.TempDir()
	exeDir := t.TempDir()

	exeRun := filepath.Join(exeDir, "EasyRun.run")
	writeFile(t, exeRun, "probe.exe\n")
	writeFile(t, filepath.Join(exeDir, "EasyRun.env"), "MODE=exe\n")

	if got := pickFile("EasyRun.run", project, exeDir); got != exeRun {
		t.Errorf("run file = %q, want %q", got, exeRun)
	}
}

// A missing file is not an error: the exe path is returned so the reader
// reports it.
func TestPickFileMissingReturnsExePath(t *testing.T) {
	project := t.TempDir()
	exeDir := t.TempDir()
	want := filepath.Join(exeDir, "EasyRun.run")

	if got := pickFile("EasyRun.run", project, exeDir); got != want {
		t.Errorf("run file = %q, want %q", got, want)
	}
}

func TestPickFileSameDirectory(t *testing.T) {
	dir := t.TempDir()
	runFile := filepath.Join(dir, "llama.run")
	writeFile(t, runFile, "llama-server.exe\n")

	if got := pickFile("llama.run", dir, dir); got != runFile {
		t.Errorf("run file = %q, want %q", got, runFile)
	}
}

func TestProgramName(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{filepath.Join("C:", "tools", "EasyRun.exe"), "EasyRun"},
		{filepath.Join("C:", "tools", "llama"), "llama"},
		{filepath.Join("C:", "tools", "llama.bar.exe"), "llama.bar"},
		{"EasyRun.exe", "EasyRun"},
	}
	for _, tc := range tests {
		if got := programName(tc.path); got != tc.want {
			t.Errorf("programName(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestReadRunFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "EasyRun.run")
	content := "# comment\n\nprobe.exe\n--models-dir 'C:\\Users\\pcx\\models\\'\n"
	writeFile(t, path, content)

	args, err := readRunFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"probe.exe", "--models-dir", `C:\Users\pcx\models\`}
	if !reflect.DeepEqual(args, want) {
		t.Errorf("args = %#v, want %#v", args, want)
	}
}
