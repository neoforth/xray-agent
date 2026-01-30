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
	return &Agent{
		cfg:    cfg,
		ctx:    ctx,
		cancel: cancel,
	}
}

func (a *Agent) Start() error {
	// ---------- DB ----------
	db, err := repository.NewDB(a.cfg.DB)
	if err != nil {
		return err
	}

	userRepo := repository.NewMySQLUserRepo(db)
	trafficRepo := repository.NewMySQLTrafficRepo(db)

	// ---------- Xray Supervisor ----------
	sup := xray.NewSupervisor(a.cfg.Supervisor)
	if err := sup.Start(a.ctx); err != nil {
		return err
	}
	a.supervisor = sup

	// ---------- User reconcile loop ----------
	a.wg.Add(1)
	go a.userLoop(userRepo)

	// ---------- Traffic loop ----------
	a.wg.Add(1)
	go a.trafficLoop(trafficRepo)

	return nil
}

func (a *Agent) userLoop(
	userRepo repository.UserRepository,
) {
	defer a.wg.Done()

	cached := make(map[string]model.UserState)

	executor := reconcile.NewXrayExecutor(
		a.cfg.Supervisor.GRPCAddress,
		a.cfg.DefaultInbound,
	)

	// 启动即 reconcile
	if a.cfg.ReconcileOnStart {
		a.runReconcile(userRepo, executor, cached)
	}

	ticker := time.NewTicker(a.cfg.UserSyncInterval)
	defer ticker.Stop()

	restartCh := a.supervisor.Restarted()

	for {
		select {
		case <-ticker.C:
			log.Println("[reconcile] periodic")
			a.runReconcile(userRepo, executor, cached)

		case <-restartCh:
			log.Println("[reconcile] xray restarted")
			a.runReconcile(userRepo, executor, cached)

		case <-a.ctx.Done():
			log.Println("[reconcile] stopped")
			return
		}
	}
}

func (a *Agent) runReconcile(
	userRepo repository.UserRepository,
	exec reconcile.UserExecutor,
	cached map[string]model.UserState,
) {
	dbUsers, err := userRepo.LoadAllUsers(a.ctx)
	if err != nil {
		log.Println("[reconcile] load users failed:", err)
		return
	}

	latest := convertUsers(dbUsers)
	reconcile.Reconcile(a.ctx, exec, latest, cached)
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

	disabler := traffic.NewXrayUserDisabler(
		a.cfg.Supervisor.GRPCAddress,
	)

	billing := traffic.NewBilling(
		repo,
		disabler,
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

func (a *Agent) Stop() {
	a.cancel()
	a.wg.Wait()

	if a.supervisor != nil {
		a.supervisor.Stop()
	}
}
