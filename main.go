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

	"github.com/google/shlex"
	"github.com/joho/godotenv"
)

func main() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt)
	go func() {
		for {
			<-sigChan
		}
	}()

	var err error

	programEasyRun := os.Args[0]
	nameEasyRun := filepath.Base(programEasyRun)
	extEasyRun := filepath.Ext(programEasyRun)

	var basenameEasyRun string
	if extEasyRun != "" {
		basenameEasyRun = nameEasyRun[:(len(nameEasyRun) - len(extEasyRun))]
	}

	env := (basenameEasyRun + ".env")
	err = godotenv.Overload(env)
	if err != nil {
		fmt.Println("\x1b[31mError/go-dotenv.Load()\x1b[0m:", err)
	}

	shimFile := (basenameEasyRun + ".run")
	file, err := os.Open(shimFile)
	if err != nil {
		fmt.Println("\x1b[31mError/os.Open()\x1b[0m:", err)
		os.Exit(1)
	}
	defer file.Close()

	var args []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts, err := shlex.Split(line)
		if err != nil {
			fmt.Println("\x1b[31mError/shlex.Split()\x1b[0m:", err)
			os.Exit(1)
		}
		args = append(args, parts...)
	}
	if err = scanner.Err(); err != nil {
		fmt.Println("\x1b[31mError/bufio.NewScanner()\x1b[0m:", err)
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

	// fmt.Printf("%s\n", basenameEasyRun)
}
