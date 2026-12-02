package mysqldatabaseresource

import "time"

const (
	// DefaultUpdateTimeout is the default timeout for updating a MySQL
	// database. Most of it is spent waiting for the database to become ready
	// again after an in-place version upgrade, whose duration depends on the
	// size of the database.
	DefaultUpdateTimeout = 30 * time.Minute

	// updateTimeoutHint is appended to diagnostics that are caused by an
	// exhausted update timeout, to point users at the knob they can turn.
	updateTimeoutHint = "If this happens regularly, increase the `timeouts.update` value on this resource."
)
