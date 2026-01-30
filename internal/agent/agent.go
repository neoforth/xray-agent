package agent

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/neoforth/xray-agent/internal/model"
	"github.com/neoforth/xray-agent/internal/reconcile"
	"github.com/neoforth/xray-agent/internal/repository"
	"github.com/neoforth/xray-agent/internal/traffic"
	"github.com/neoforth/xray-agent/internal/xray"
)

type Agent struct {
	cfg Config

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	supervisor *xray.Supervisor
}

func New(cfg Config) *Agent {
	ctx, cancel := context.WithCancel(context.Background())
	return &Agent{cfg: cfg, ctx: ctx, cancel: cancel}
}

func (a *Agent) Start() error {
	db, err := repository.NewDB(a.cfg.DB)
	if err != nil {
		return err
	}

	userRepo := repository.NewMySQLUserRepo(db)

	sup := xray.NewSupervisor(a.cfg.Supervisor)
	if err := sup.Start(a.ctx); err != nil {
		return err
	}
	a.supervisor = sup

	trafficRepo := repository.NewMySQLTrafficRepo(db)

	a.wg.Add(1)
	go a.userLoop(userRepo)

	return nil
}

func (a *Agent) userLoop(userRepo repository.UserRepository) {
	defer a.wg.Done()

	cached := map[string]model.UserState{}
	exec := reconcile.NewXrayExecutor(
		a.cfg.Supervisor.GRPCAddress,
		a.cfg.DefaultInbound,
	)

	if a.cfg.ReconcileOnStart {
		a.runReconcile(userRepo, exec, cached)
	}

	ticker := time.NewTicker(a.cfg.UserSyncInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			a.runReconcile(userRepo, exec, cached)
		case <-a.supervisor.Restarted():
			a.runReconcile(userRepo, exec, cached)
		case <-a.ctx.Done():
			return
		}
	}
}

func (a *Agent) runReconcile(
	repo repository.UserRepository,
	exec reconcile.UserExecutor,
	cached map[string]model.UserState,
) {
	dbUsers, err := repo.LoadAllUsers(a.ctx)
	if err != nil {
		log.Println(err)
		return
	}
	latest := convertUsers(dbUsers)
	reconcile.Reconcile(a.ctx, exec, latest, cached)
}

func (a *Agent) Stop() {
	a.cancel()
	a.wg.Wait()
	if a.supervisor != nil {
		a.supervisor.Stop()
	}
}

func (a *Agent) trafficLoop(
	repo repository.TrafficRepository,
) {
	defer a.wg.Done()

	ticker := time.NewTicker(a.cfg.TrafficInterval)
	defer ticker.Stop()

	collector := traffic.NewCollector(
		a.cfg.Supervisor.GRPCAddress,
	)

	billing := traffic.NewBilling(
		repo,
		reconcile.NewXrayExecutor(
			a.cfg.Supervisor.GRPCAddress,
			a.cfg.DefaultInbound,
		),
		a.cfg.TrafficMultiplier,
		a.cfg.EnforceTraffic,
	)

	for {
		select {
		case <-ticker.C:
			stats, err := collector.Collect(a.ctx)
			if err != nil {
				log.Println("[traffic] collect failed:", err)
				continue
			}
			billing.Process(a.ctx, stats)

		case <-a.ctx.Done():
			log.Println("[traffic] stopped")
			return
		}
	}
}
