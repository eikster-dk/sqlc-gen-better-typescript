package effect4

import (
	"strings"
	"testing"

	"github.com/eikster-dk/sqlc-gen-better-typescript/toolbelt/logger"
	"github.com/eikster-dk/sqlc-gen-better-typescript/toolbelt/models"
)

// TestEffect4_Repro_TimeColumnsMapToNativeDate documents current behaviour:
// date, timestamp and timestamptz map to Schema.Date (native JS Date) for both
// params and results, and there is no option to emit Effect DateTime schemas.
// See testdata/timestamp-native-date/README.md.
func TestEffect4_Repro_TimeColumnsMapToNativeDate(t *testing.T) {
	e := New(defaultConfig())
	log := logger.New(false)
	queries := []models.Query{{
		Name: "ListEventsSince", Command: ":many", Filename: "events.sql",
		SQL:    "SELECT event_day, local_at, occurred_at FROM events WHERE occurred_at >= $1",
		Params: []models.Param{{Name: "since", Position: 1, Type: models.SqlType{Name: "timestamptz"}}},
		Results: []models.ResultField{
			{Name: "event_day", OriginalName: "event_day", Type: models.SqlType{Name: "date"}},
			{Name: "local_at", OriginalName: "local_at", Type: models.SqlType{Name: "timestamp"}},
			{Name: "occurred_at", OriginalName: "occurred_at", Type: models.SqlType{Name: "timestamptz"}},
		},
	}}

	files, err := buildEffect(e, &models.Catalog{}, queries, log, "1.0.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	request := findFile(files, "EventsRepositoryRequest.ts")
	if request == nil {
		t.Fatal("expected EventsRepositoryRequest.ts in output")
	}
	if !strings.Contains(string(request.Content), "since: Schema.Date,") {
		t.Errorf("expected timestamptz param to map to Schema.Date, got:\n%s", request.Content)
	}

	response := findFile(files, "EventsRepositoryResponse.ts")
	if response == nil {
		t.Fatal("expected EventsRepositoryResponse.ts in output")
	}
	for _, want := range []string{
		"event_day: Schema.Date,",
		"local_at: Schema.Date,",
		"occurred_at: Schema.Date,",
	} {
		if !strings.Contains(string(response.Content), want) {
			t.Errorf("expected response to contain %q, got:\n%s", want, response.Content)
		}
	}

	for _, f := range files {
		if strings.Contains(string(f.Content), "DateTime") {
			t.Errorf("expected no Effect DateTime schema today, found one in %s", f.Name)
		}
	}
}
