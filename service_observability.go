package main

import (
	"context"
)

// GetBoxLogs returns recent structured log lines for a box, capped at limit.
func (s *SandboxService) GetBoxLogs(id string, limit int) ([]LogView, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	entries, err := s.client.Logs(ctx, id, 0, limit)
	if err != nil {
		return nil, err
	}
	views := make([]LogView, 0, len(entries))
	for _, e := range entries {
		views = append(views, LogView{
			Timestamp: e.Timestamp, Level: e.Level, Source: e.Source, Message: e.Message,
		})
	}
	return views, nil
}

// GetBoxRuns returns the run history for a box, newest first.
func (s *SandboxService) GetBoxRuns(id string) ([]RunView, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	runs, err := s.client.ListBoxRuns(ctx, id)
	if err != nil {
		return nil, err
	}
	views := make([]RunView, 0, len(runs))
	for _, r := range runs {
		views = append(views, RunView{
			ID: r.ID, Type: r.Type, Status: r.Status, Prompt: r.Prompt, Model: r.Model,
			InputTokens: r.InputTokens, OutputTokens: r.OutputTokens, CostUSD: r.CostUSD,
			DurationMs: r.DurationMs, ErrorMessage: r.ErrorMessage,
			CreatedAt: r.CreatedAt, CompletedAt: r.CompletedAt,
		})
	}
	return views, nil
}
