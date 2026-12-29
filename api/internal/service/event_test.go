package service

import (
	"math"
	"slices"
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	valid := Event{EventID: "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c", DeveloperID: "dev-123",
		Tool: "devin", Quantity: 12.5, CostUSD: 0, Timestamp: "2026-12-15T08:30:00.12-03:00"}
	for _, tc := range []struct {
		name   string
		event  Event
		fields []string
	}{
		{"válido com fuso e custo zero", valid, nil},
		{"todos inválidos", Event{CostUSD: -1}, []string{"event_id", "developer_id", "tool", "quantity", "cost_usd", "timestamp"}},
		{"instante futuro", Event{valid.EventID, valid.DeveloperID, "copilot", 1, 0, "2026-12-15T12:00:00.000001Z"}, []string{"timestamp"}},
		{"pessoa em branco e custo ausente", Event{valid.EventID, " ", "bedrock", 1, math.NaN(), valid.Timestamp}, []string{"developer_id", "cost_usd"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, problems := Validate(tc.event, now)
			var fields []string
			for _, problem := range problems {
				fields = append(fields, problem.Field)
			}
			if !slices.Equal(fields, tc.fields) {
				t.Fatalf("campos = %v, esperado %v", fields, tc.fields)
			}
			if len(problems) == 0 && result.Timestamp != "2026-12-15T11:30:00.120Z" {
				t.Fatalf("timestamp = %s", result.Timestamp)
			}
		})
	}
}
