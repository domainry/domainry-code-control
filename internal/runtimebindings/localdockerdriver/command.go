package localdockerdriver

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

const maximumDockerOutput = 4 << 20

type commandRunner interface {
	Run(context.Context, []byte, ...string) ([]byte, error)
}

type dockerCLI struct {
	binary string
}

func openDockerCLI() (*dockerCLI, error) {
	binary, err := exec.LookPath("docker")
	if err != nil {
		return nil, errors.New("Docker CLI is unavailable")
	}
	return &dockerCLI{binary: binary}, nil
}

func (client *dockerCLI) Run(ctx context.Context, input []byte, arguments ...string) ([]byte, error) {
	if client == nil || client.binary == "" || ctx == nil {
		return nil, errors.New("Docker command is invalid")
	}
	command := exec.CommandContext(ctx, client.binary, arguments...)
	if input != nil {
		command.Stdin = bytes.NewReader(input)
	}
	stdout := &boundedBuffer{maximum: maximumDockerOutput}
	stderr := &boundedBuffer{maximum: 64 << 10}
	sensitiveInput := input != nil
	if sensitiveInput {
		defer stdout.Clear()
		defer stderr.Clear()
	}
	command.Stdout = stdout
	command.Stderr = stderr
	if err := command.Run(); err != nil {
		if sensitiveInput {
			return nil, errors.New("Docker command failed while delivering sensitive input")
		}
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = "Docker command failed"
		}
		return nil, fmt.Errorf("%s", message)
	}
	if sensitiveInput {
		return nil, nil
	}
	return bytes.TrimSpace(stdout.Bytes()), nil
}

type boundedBuffer struct {
	buffer  bytes.Buffer
	maximum int
}

func (buffer *boundedBuffer) Write(value []byte) (int, error) {
	if buffer.buffer.Len()+len(value) > buffer.maximum {
		return 0, errors.New("Docker command output is too large")
	}
	return buffer.buffer.Write(value)
}

func (buffer *boundedBuffer) Bytes() []byte  { return buffer.buffer.Bytes() }
func (buffer *boundedBuffer) String() string { return buffer.buffer.String() }
func (buffer *boundedBuffer) Clear() {
	value := buffer.buffer.Bytes()
	clear(value)
	buffer.buffer.Reset()
}
