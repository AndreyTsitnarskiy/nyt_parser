package scheduler

import (
	"log"
	"nytparser/internal/storage"
	"nytparser/pkg/utils"
	"time"
)

type Scheduler struct {
	storage     *storage.Storage
	sitemapURL  string
	minInterval int
	maxInterval int
	stopChan    chan bool
}

func New(storage *storage.Storage, sitemapURL string, minInterval, maxInterval int) *Scheduler {
	return &Scheduler{
		storage:     storage,
		sitemapURL:  sitemapURL,
		minInterval: minInterval,
		maxInterval: maxInterval,
		stopChan:    make(chan bool),
	}
}

func (s *Scheduler) Start() {
	log.Println("Starting scheduler...")

	// Запускаем сразу первую итерацию
	s.runIteration()

	// Затем по расписанию
	go s.schedule()
}

func (s *Scheduler) Stop() {
	s.stopChan <- true
}

func (s *Scheduler) schedule() {
	for {
		interval := utils.RandomInterval(s.minInterval, s.maxInterval)
		log.Printf("Next run in: %v", interval)

		select {
		case <-time.After(interval):
			s.runIteration()
		case <-s.stopChan:
			log.Println("Scheduler stopped")
			return
		}
	}
}

func (s *Scheduler) runIteration() {
	log.Println("Starting scheduled run...")

	// Обновляем новости из sitemap
	if err := s.storage.UpdateNewsFromSitemap(s.sitemapURL); err != nil {
		log.Printf("Error updating from sitemap: %v", err)
		return
	}

	// Парсим контент для новых новостей
	if err := s.storage.ParseNewsContent(50); err != nil {
		log.Printf("Error parsing news content: %v", err)
		return
	}

	log.Println("Scheduled run completed successfully")
}
