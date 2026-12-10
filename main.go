// vim:shiftwidth=8:noexpandtab:foldmethod=marker:

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/buildkite/shellwords"
	"github.com/subosito/gotenv"
)

func main() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt)
	go func() {
		for {
			<-sigChan
		}
	}()

	exePath, err := os.Executable()
	if err != nil {
		fmt.Println("\x1b[31mError/os.Executable()\x1b[0m:", err)
		os.Exit(1)
	}
	nameEasyRun := programName(exePath)
	cwd, _ := os.Getwd()

	runFile, envFile, err := findConfig(nameEasyRun, cwd, filepath.Dir(exePath))
	if err != nil {
		fmt.Println("\x1b[31mError/findConfig()\x1b[0m:", err)
		os.Exit(1)
	}

	// The .env file is optional, but a malformed one is a configuration error.
	if err = gotenv.OverLoad(envFile); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			fmt.Println("\x1b[33mWarning/gotenv.OverLoad()\x1b[0m:", err)
		} else {
			fmt.Println("\x1b[31mError/gotenv.OverLoad()\x1b[0m:", err)
			os.Exit(1)
		}
	}

	args, err := readRunFile(runFile)
	if err != nil {
		fmt.Println("\x1b[31mError/readRunFile()\x1b[0m:", err)
		os.Exit(1)
	}
	if len(args) == 0 {
		fmt.Println("\x1b[31mError/run\x1b[0m: run file is empty or only comments")
		os.Exit(1)
	}

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = os.Environ()
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Println("\x1b[31mError/cmd.Run()\x1b[0m:", err)
		os.Exit(1)
	}
	os.Exit(0)
}

// programName is the executable's file name without its extension. Because it
// comes from os.Executable(), the same binary works as EasyRun.exe from PATH
// and as a renamed copy such as llama.exe next to its own llama.run/llama.env.
func programName(exePath string) string {
	base := filepath.Base(exePath)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// findConfig resolves <name>.run and <name>.env.
//
// <name>.run is required and anchors the config directory: the current
// directory is used when it has one, otherwise the executable's directory.
// <name>.env is optional and resolved separately: beside the chosen run file
// first, then beside the executable. A directory holding only a .env never
// takes over.
func findConfig(name, cwd, exeDir string) (runFile string, envFile string, err error) {
	runName := name + ".run"
	envName := name + ".env"

	runDir := cwd
	if cwd != "" && !sameDir(cwd, exeDir) {
		runFile = existingFile(filepath.Join(cwd, runName))
	}
	if runFile == "" {
		runDir = exeDir
		runFile = existingFile(filepath.Join(exeDir, runName))
	}
	if runFile == "" {
		searched := []string{exeDir}
		if cwd != "" && !sameDir(cwd, exeDir) {
			searched = append([]string{cwd}, searched...)
		}
		return "", "", fmt.Errorf("%s is required; not found in %s", runName, strings.Join(searched, ", "))
	}

	envFile = existingFile(filepath.Join(runDir, envName))
	if envFile == "" && !sameDir(runDir, exeDir) {
		envFile = existingFile(filepath.Join(exeDir, envName))
	}
	if envFile == "" {
		// Nothing to load; point the loader's warning at the preferred place.
		envFile = filepath.Join(runDir, envName)
	}

	return runFile, envFile, nil
}

func existingFile(path string) string {
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		return path
	}
	return ""
}

func sameDir(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

// readRunFile splits the run file into arguments, one command line per line.
// shellwords.SplitBatch keeps backslashes literal and accepts both quote
// styles; its only escape character is the cmd.exe caret (^).
func readRunFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var args []string
	lineNo := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts, err := shellwords.SplitBatch(line)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, lineNo, err)
		}
		args = append(args, parts...)
	}
	if err = scanner.Err(); err != nil {
		return nil, err
	}

	return args, nil
}
