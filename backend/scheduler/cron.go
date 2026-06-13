package scheduler

import (
	"priceiq-backend/utils"

	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	cron   *cron.Cron
	logger *utils.Logger
}

func NewScheduler(logger *utils.Logger) *Scheduler {
	return &Scheduler{
		cron:   cron.New(cron.WithSeconds()),
		logger: logger,
	}
}

func (s *Scheduler) AddJob(spec string, name string, fn func()) error {
	_, err := s.cron.AddFunc(spec, func() {
		s.logger.Info("Cron job started", "job", name)
		fn()
		s.logger.Info("Cron job completed", "job", name)
	})
	if err != nil {
		return err
	}
	s.logger.Info("Cron job registered", "job", name, "schedule", spec)
	return nil
}

func (s *Scheduler) Start() {
	s.cron.Start()
	s.logger.Info("Scheduler started")
}

func (s *Scheduler) Stop() {
	s.cron.Stop()
	s.logger.Info("Scheduler stopped")
}
