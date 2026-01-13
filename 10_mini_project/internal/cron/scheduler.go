package cron

import (
	"log"

	"todo_api/internal/repository"

	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	cron     *cron.Cron
	todoRepo repository.TodoRepository
}

func NewScheduler(todoRepo repository.TodoRepository) *Scheduler {
	return &Scheduler{
		cron:     cron.New(cron.WithSeconds()),
		todoRepo: todoRepo,
	}
}

func (s *Scheduler) Start() {
	// Run every day at midnight - check overdue todos
	s.cron.AddFunc("0 0 0 * * *", func() {
		log.Println("[CRON] Checking overdue todos...")
		count, err := s.todoRepo.CountOverdue()
		if err != nil {
			log.Printf("[CRON] Error counting overdue: %v", err)
			return
		}
		log.Printf("[CRON] Found %d overdue todos", count)
	})

	// Run every hour - cleanup job (example)
	s.cron.AddFunc("0 0 * * * *", func() {
		log.Println("[CRON] Running hourly cleanup...")
		// Add cleanup logic here
	})

	// Run every 5 minutes - health check (example)
	s.cron.AddFunc("0 */5 * * * *", func() {
		log.Println("[CRON] Health check...")
	})

	s.cron.Start()
	log.Println("✅ Cron scheduler started")
}

func (s *Scheduler) Stop() {
	s.cron.Stop()
	log.Println("🛑 Cron scheduler stopped")
}
