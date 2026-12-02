package apiext

import (
	"context"
	"errors"
	"testing"

	"github.com/mittwald/api-client-go/mittwaldv2/generated/schemas/databasev2"
	"github.com/mittwald/terraform-provider-mittwald/internal/apiutils"
)

func TestCheckDatabaseReady(t *testing.T) {
	cases := []struct {
		name            string
		status          databasev2.DatabaseStatus
		actualVersion   string
		expectedVersion string
		wantRetry       bool
		wantErr         bool
	}{
		{name: "ready with expected version", status: databasev2.DatabaseStatusReady, actualVersion: "8.4", expectedVersion: "8.4"},
		{name: "ready without expected version", status: databasev2.DatabaseStatusReady, actualVersion: "8.0", expectedVersion: ""},
		{name: "ready with outdated version", status: databasev2.DatabaseStatusReady, actualVersion: "8.0", expectedVersion: "8.4", wantRetry: true},
		{name: "migrating", status: databasev2.DatabaseStatusMigrating, actualVersion: "8.4", expectedVersion: "8.4", wantRetry: true},
		{name: "pending", status: databasev2.DatabaseStatusPending, actualVersion: "8.4", expectedVersion: "8.4", wantRetry: true},
		{name: "error", status: databasev2.DatabaseStatusError, actualVersion: "8.4", expectedVersion: "8.4", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkDatabaseReady(context.Background(), "db-id", tc.status, tc.actualVersion, tc.expectedVersion)

			want := outcomeOf(tc.wantRetry, tc.wantErr)
			if got := classifyPollErr(err); got != want {
				t.Fatalf("expected outcome %q, got %q (err: %v)", want, got, err)
			}
		})
	}
}

func outcomeOf(retry, terminal bool) string {
	switch {
	case retry:
		return "retry"
	case terminal:
		return "error"
	default:
		return "ok"
	}
}

func classifyPollErr(err error) string {
	return outcomeOf(errors.Is(err, apiutils.ErrPollShouldRetry), err != nil)
}
