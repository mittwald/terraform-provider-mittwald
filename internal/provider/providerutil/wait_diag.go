package providerutil

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// AppendWaitError reports an error returned by a readiness waiter that runs
// after a change has already been applied to a remote object.
//
// Running out of time is reported as a warning (with timeoutSummary and
// timeoutDetail) instead of an error: the change has already been applied, and
// a hard failure would abort the operation before the state is written. The
// object's actual state is picked up by the read that follows. Any other error
// is reported as an error with errSummary.
func AppendWaitError(d *diag.Diagnostics, err error, timeoutSummary, timeoutDetail, errSummary string) {
	if err == nil {
		return
	}

	if errors.Is(err, context.DeadlineExceeded) {
		d.AddWarning(timeoutSummary, timeoutDetail)
		return
	}

	d.AddError(errSummary, err.Error())
}
