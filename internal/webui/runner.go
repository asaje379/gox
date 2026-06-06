package webui

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"sync"
)

type LogEvent struct {
	Stream  string `json:"stream"`
	Message string `json:"message"`
}

type Runner interface {
	Run(context.Context, []string, func(LogEvent)) error
}

type ExecRunner struct {
	Executable string
}

func NewExecRunner(executable string) ExecRunner {
	return ExecRunner{Executable: executable}
}

func (r ExecRunner) Run(ctx context.Context, args []string, emit func(LogEvent)) error {
	executable := r.Executable
	if executable == "" {
		var err error
		executable, err = os.Executable()
		if err != nil {
			return err
		}
	}

	command := exec.CommandContext(ctx, executable, args...)
	stdout, err := command.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := command.StderrPipe()
	if err != nil {
		return err
	}
	if err := command.Start(); err != nil {
		return err
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go scanPipe(&wg, stdout, "stdout", emit)
	go scanPipe(&wg, stderr, "stderr", emit)
	wg.Wait()
	return command.Wait()
}

func scanPipe(wg *sync.WaitGroup, reader io.Reader, stream string, emit func(LogEvent)) {
	defer wg.Done()
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		emit(LogEvent{Stream: stream, Message: scanner.Text()})
	}
	if err := scanner.Err(); err != nil && !errors.Is(err, io.EOF) {
		emit(LogEvent{Stream: "stderr", Message: err.Error()})
	}
}
