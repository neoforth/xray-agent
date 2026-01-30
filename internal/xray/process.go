package xray

import (
	"os"
	"os/exec"
	"syscall"
)

type Process struct {
	cmd *exec.Cmd
}

func Start(binary, config string) (*Process, error) {
	cmd := exec.Command(binary, "-config", config)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &Process{cmd: cmd}, nil
}

func (p *Process) Wait() error {
	return p.cmd.Wait()
}

func (p *Process) Terminate() {
	_ = p.cmd.Process.Signal(syscall.SIGTERM)
}

func (p *Process) Kill() {
	_ = p.cmd.Process.Kill()
}
