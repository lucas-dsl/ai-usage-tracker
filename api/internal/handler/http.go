package handler

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"math"
	"net/http"
	"time"

	"github.com/lucas-dsl/ai-usage-tracker/api/internal/service"
)

type Store interface {
	Save(context.Context, service.Event) error
	Health(context.Context) error
}

type API struct {
	store  Store
	logger *slog.Logger
}

func New(store Store, logger *slog.Logger) http.Handler {
	api := API{store, logger}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /events", api.create)
	mux.HandleFunc("GET /health", api.health)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		mux.ServeHTTP(w, r)
		logger.Info("requisição", "method", r.Method, "path", r.URL.Path, "duration", time.Since(start))
	})
}

func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

// Um campo ausente, nulo ou com tipo incorreto usa o valor inválido indicado.
// Assim todos os campos passam pela validação, mesmo após um erro de tipo.
func field[T any](fields map[string]json.RawMessage, key string, invalid T) T {
	var value *T
	if json.Unmarshal(fields[key], &value) != nil || value == nil {
		return invalid
	}
	return *value
}

func (api API) create(w http.ResponseWriter, r *http.Request) {
	var fields map[string]json.RawMessage
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if decoder.Decode(&fields) != nil || fields == nil || decoder.Decode(new(any)) != io.EOF {
		respond(w, 400, map[string]any{"errors": []service.FieldError{{Field: "body", Message: "envie um objeto JSON válido"}}})
		return
	}
	e, problems := service.Validate(service.Event{
		EventID: field(fields, "event_id", ""), DeveloperID: field(fields, "developer_id", ""),
		Tool: field(fields, "tool", ""), Timestamp: field(fields, "timestamp", ""),
		Quantity: field(fields, "quantity", math.NaN()), CostUSD: field(fields, "cost_usd", math.NaN()),
	}, time.Now())
	if len(problems) > 0 {
		respond(w, 400, map[string]any{"errors": problems})
		return
	}
	if err := api.store.Save(r.Context(), e); err != nil {
		api.logger.Error("gravação do evento", "error", err)
		respond(w, 500, map[string]string{"error": "falha ao gravar evento"})
		return
	}
	respond(w, 201, e)
}

func (api API) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := api.store.Health(ctx); err != nil {
		api.logger.Error("consulta à tabela", "error", err)
		respond(w, 503, map[string]string{"status": "indisponível"})
		return
	}
	respond(w, 200, map[string]string{"status": "ok"})
}
