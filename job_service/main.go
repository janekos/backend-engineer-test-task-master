package main

import (
	"log"
	"ticket-scoring-service/domain/config"
	"ticket-scoring-service/domain/db"
	"ticket-scoring-service/job_service/jobs"

	cron "github.com/robfig/cron/v3"
)

func main() {
	cfg := config.LoadConfig()

	database, err := db.OpenConnection(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.CloseConnection(database)

	db.RunMigrations(database)

	if err := jobs.JobAggregateRatingsByPeriod(database); err != nil {
		log.Printf("Warning: Initial job run failed: %v", err)
	}

	c := cron.New()

	c.AddFunc("0 0 * * *", func() {
		var lastErr error
		for i := 0; i < cfg.AggregationJobMaxRetries; i++ {
			if err := jobs.JobAggregateRatingsByPeriod(database); err != nil {
				lastErr = err
				log.Printf("Job attempt %d failed: %v", i+1, err)
				continue
			}
			log.Printf("Job completed successfully on attempt %d", i+1)
			return
		}

		log.Printf("Critical: JobAggregateRatingsByPeriod failed after %d retries. Last error: %v",
			cfg.AggregationJobMaxRetries, lastErr)
	})

	c.Start()
	log.Println("Job service started, waiting for scheduled jobs...")

	select {}
}
