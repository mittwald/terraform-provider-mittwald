package providerutil

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func TestAppendWaitError(t *testing.T) {
	cases := []struct {
		name         string
		err          error
		wantWarnings int
		wantErrors   int
	}{
		{name: "no error", err: nil},
		{name: "deadline exceeded", err: context.DeadlineExceeded, wantWarnings: 1},
		{name: "wrapped deadline exceeded", err: fmt.Errorf("polling: %w", context.DeadlineExceeded), wantWarnings: 1},
		{name: "other error", err: errors.New("database is in error state"), wantErrors: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := diag.Diagnostics{}
			AppendWaitError(&d, tc.err, "timeout", "timeout detail", "error")

			if got := d.WarningsCount(); got != tc.wantWarnings {
				t.Errorf("expected %d warnings, got %d", tc.wantWarnings, got)
			}

			if got := d.ErrorsCount(); got != tc.wantErrors {
				t.Errorf("expected %d errors, got %d", tc.wantErrors, got)
			}
		})
	}
}
