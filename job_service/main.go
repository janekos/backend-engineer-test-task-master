package main

import (
	"ticket-scoring-service/domain/config"
	"ticket-scoring-service/domain/db"
	"ticket-scoring-service/job_service/jobs"

	cron "github.com/robfig/cron/v3"
)

func main() {
	cfg := config.LoadConfig()

	ddb := db.OpenConnection(cfg.DatabasePath)
	db.RunMigrations(ddb)

	// run jobs once on startup
	jobs.JobAggregateRatingsByPeriod(ddb)

	c := cron.New()

	c.AddFunc("0 0 * * *", func() {
		for i := 0; i < cfg.AggregationJobMaxRetries; i++ {
			if success := jobs.JobAggregateRatingsByPeriod(ddb); success {
				break
			}
		}

		panic("JobAggregateRatingsByPeriod: Failed to aggregate ratings by period")
	})

	c.Start()

	select {}
}
