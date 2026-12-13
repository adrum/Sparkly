package commands

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/schedule"

	"app/actions"
	"app/services"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	minutes := max(services.From(ctx).Builds.SyncInterval, 1)

	s.Job(actions.SyncCatalogJob{}).
		Cron(fmt.Sprintf("*/%d * * * *", minutes)).
		WithoutOverlappingFor(30 * time.Minute)
}
