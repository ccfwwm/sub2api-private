package service

import (
	"context"
	"time"
)

func (h *OpsJobHeartbeat) overdue(now time.Time) bool {
	if h.scheduleDisabled || h.LastSuccessAt == nil {
		return false
	}
	if h.NextDueAt != nil {
		return now.After(*h.NextDueAt)
	}
	return now.Sub(*h.LastSuccessAt) > 15*time.Minute
}

func (s *OpsService) setJobDeadlines(ctx context.Context, jobs []*OpsJobHeartbeat) {
	for _, job := range jobs {
		if job == nil || job.LastSuccessAt == nil {
			continue
		}
		origin := *job.LastSuccessAt
		var next time.Time
		switch job.JobName {
		case opsAggDailyJobName:
			next = origin.Add(opsAggDailyInterval)
		case opsAggHourlyJobName:
			next = origin.Add(opsAggHourlyInterval)
		case opsMetricsCollectorJobName:
			next = origin.Add((&OpsMetricsCollector{settingRepo: s.settingRepo}).getInterval())
		case opsAlertEvaluatorJobName:
			if s.settingRepo != nil {
				next = origin.Add((&OpsAlertEvaluatorService{opsService: s}).getInterval())
			}
		case opsCleanupJobName:
			if s.settingRepo == nil {
				continue
			}
			settings, err := s.GetOpsAdvancedSettings(ctx)
			if err != nil || settings == nil {
				continue
			}
			job.scheduleDisabled = !settings.DataRetention.CleanupEnabled
			if job.scheduleDisabled {
				continue
			}
			loc := time.Local
			if s.cfg != nil && s.cfg.Timezone != "" {
				if tz, err := time.LoadLocation(s.cfg.Timezone); err == nil {
					loc = tz
				}
			}
			if schedule, err := opsCleanupCronParser.Parse(settings.DataRetention.CleanupSchedule); err == nil {
				next = schedule.Next(origin.In(loc))
			}
		case opsScheduledReportJobName:
			next = origin.Add(opsScheduledReportTickInterval)
		}
		if !next.IsZero() {
			due := next.Add(15 * time.Minute)
			job.NextDueAt = &due
		}
	}
}
