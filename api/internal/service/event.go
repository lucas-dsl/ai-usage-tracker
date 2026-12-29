package service

import (
	"math"
	"regexp"
	"strings"
	"time"
)

const TimestampLayout = "2006-01-02T15:04:05.000Z"

var uuid = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")

type Event struct {
	EventID     string  `json:"event_id" dynamodbav:"event_id"`
	DeveloperID string  `json:"developer_id" dynamodbav:"developer_id"`
	Tool        string  `json:"tool" dynamodbav:"tool"`
	Quantity    float64 `json:"quantity" dynamodbav:"quantity"`
	CostUSD     float64 `json:"cost_usd" dynamodbav:"cost_usd"`
	Timestamp   string  `json:"timestamp" dynamodbav:"timestamp"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func Validate(e Event, now time.Time) (Event, []FieldError) {
	var problems []FieldError
	if !uuid.MatchString(e.EventID) {
		problems = append(problems, FieldError{"event_id", "informe um UUID válido"})
	}
	if strings.TrimSpace(e.DeveloperID) == "" {
		problems = append(problems, FieldError{"developer_id", "informe a pessoa desenvolvedora"})
	}
	switch e.Tool {
	case "devin", "copilot", "bedrock":
	default:
		problems = append(problems, FieldError{"tool", "use devin, copilot ou bedrock"})
	}
	if !(e.Quantity > 0) || math.IsInf(e.Quantity, 0) {
		problems = append(problems, FieldError{"quantity", "informe um número maior que zero"})
	}
	if !(e.CostUSD >= 0) || math.IsInf(e.CostUSD, 0) {
		problems = append(problems, FieldError{"cost_usd", "informe um custo maior ou igual a zero"})
	}
	at, err := time.Parse(time.RFC3339Nano, e.Timestamp)
	if err != nil || at.After(now) {
		problems = append(problems, FieldError{"timestamp", "informe uma data ISO-8601 com fuso, até o instante atual"})
	} else {
		e.Timestamp = at.UTC().Format(TimestampLayout)
	}
	e.EventID = strings.ToLower(e.EventID)
	return e, problems
}
