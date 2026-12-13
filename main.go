// vim:shiftwidth=8:noexpandtab:foldmethod=marker:

package main

import (
	"bufio"
	"fmt"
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
	exeDir := filepath.Dir(exePath)

	// The run file decides the config directory: the current directory when it
	// has one, otherwise the executable's own directory. The .env file is
	// loaded from that same directory, so a stray .env elsewhere is ignored.
	runFile := pickFile(nameEasyRun+".run", cwd, exeDir)
	envFile := filepath.Join(filepath.Dir(runFile), nameEasyRun+".env")

	// The .env file is optional; a missing or malformed one is only a warning.
	if err = gotenv.OverLoad(envFile); err != nil {
		fmt.Println("\x1b[33mWarning/gotenv.OverLoad()\x1b[0m:", err)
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

	cmd := exec.Command(args[0], append(args[1:], os.Args[1:]...)...)
	cmd.Env = os.Environ()
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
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

// pickFile returns <cwd>/<name> when the current directory has it, otherwise
// <exeDir>/<name>. The caller reports any error from reading the result.
func pickFile(name, cwd, exeDir string) string {
	if cwd != "" {
		if path := filepath.Join(cwd, name); fileExists(path) {
			return path
		}
	}
	return filepath.Join(exeDir, name)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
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
