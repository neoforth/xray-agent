package xray

import (
	"context"
	"log"
	"net"
	"time"
)

type SupervisorConfig struct {
	BinaryPath          string
	ConfigPath          string
	GRPCAddress         string
	ForceRestartOnStart bool
	StartTimeout        time.Duration
	RestartDelay        time.Duration
	MaxRestartAttempts  int
}

type Supervisor struct {
	cfg       SupervisorConfig
	process   *Process
	restarts  int
	restartCh chan struct{}
	stopCh    chan struct{}
}

func NewSupervisor(cfg SupervisorConfig) *Supervisor {
	return &Supervisor{
		cfg:       cfg,
		restartCh: make(chan struct{}, 1),
		stopCh:    make(chan struct{}),
	}
}

func (s *Supervisor) Restarted() <-chan struct{} {
	return s.restartCh
}

func (s *Supervisor) Start(ctx context.Context) error {
	if err := s.startXray(ctx); err != nil {
		return err
	}
	go s.monitor(ctx)
	return nil
}

func (s *Supervisor) startXray(ctx context.Context) error {
	p, err := Start(s.cfg.BinaryPath, s.cfg.ConfigPath)
	if err != nil {
		return err
	}
	s.process = p

	timeout := time.After(s.cfg.StartTimeout)
	for {
		select {
		case <-timeout:
			return context.DeadlineExceeded
		default:
			if grpcReady(s.cfg.GRPCAddress) {
				return nil
			}
			time.Sleep(300 * time.Millisecond)
		}
	}
}

func grpcReady(addr string) bool {
	c, err := net.DialTimeout("tcp", addr, 300*time.Millisecond)
	if err != nil {
		return false
	}
	_ = c.Close()
	return true
}

func (s *Supervisor) monitor(ctx context.Context) {
	err := s.process.Wait()
	select {
	case <-s.stopCh:
		return
	default:
		log.Println("[xray] exited:", err)
	}

	s.restarts++
	if s.cfg.MaxRestartAttempts > 0 && s.restarts > s.cfg.MaxRestartAttempts {
		return
	}

	time.Sleep(s.cfg.RestartDelay)
	if err := s.startXray(ctx); err == nil {
		select {
		case s.restartCh <- struct{}{}:
		default:
		}
	}
}

func (s *Supervisor) Stop() {
	close(s.stopCh)
	if s.process != nil {
		s.process.Terminate()
	}
}
