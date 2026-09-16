package domain

import "context"

// Store is everything this app needs from persistence, declared here and
// implemented in backend/store. The dependency points inward: this package never
// sees the implementation, so the workbook reader and the trace above can be
// tested with no database at all.
//
// Every method takes a context and a profile id first. The profile id is always
// passed, even though one person runs this on one machine, because every query
// filters on it and every foreign key is composite on it — a single-column
// reference to a parent row does not enforce tenancy, and a schema that can be
// wrong about whose data it returned is a schema worth not having.
//
// A row belonging to another profile comes back as ErrNotFound, never as a
// permission error: the caller must not be able to tell the two apart.
//
// Any write through this interface sets the row's source to 'user' and leaves it
// there. There is no method that sets a row back to 'seed'.
type Store interface {
	// ListConstructs returns the construct corpus, ordered by code.
	// Switched-off rows are included only when includeInactive is true.
	ListConstructs(ctx context.Context, profileID int64, includeInactive bool) ([]Construct, error)

	// GetConstruct returns one corpus row by its code, switched off or not.
	GetConstruct(ctx context.Context, profileID int64, code string) (Construct, error)

	// UpdateConstruct replaces the editable fields of one corpus row and marks
	// the row as the user's, permanently.
	UpdateConstruct(ctx context.Context, profileID int64, code string, in ConstructUpdate) (Construct, error)

	// SetConstructActive switches one corpus row off or back on and marks the
	// row as the user's. Switching off is how a row is taken out of use;
	// deleting it would only invite the next reference seed to put it back.
	SetConstructActive(ctx context.Context, profileID int64, code string, active bool) (Construct, error)

	// ListSettings returns the tracer's operational settings, ordered by key.
	ListSettings(ctx context.Context, profileID int64) ([]Setting, error)

	// UpdateSetting replaces one setting's value and marks the row as the
	// user's.
	UpdateSetting(ctx context.Context, profileID int64, key string, valueInt int64) (Setting, error)

	// ListTraces returns saved traces, newest first, without their findings and
	// without the workbooks they were made from.
	ListTraces(ctx context.Context, profileID int64, limit int) ([]Trace, error)

	// GetTrace returns one saved trace with its findings and the workbook it
	// was made from.
	GetTrace(ctx context.Context, profileID int64, id int64) (Trace, error)

	// CreateTrace saves a trace together with the findings it was produced
	// with. The findings are passed in rather than recomputed here: a saved
	// trace is a snapshot of what the corpus said on the day, and recomputing it
	// on read would let an edit to a corpus row silently rewrite a trace
	// somebody has already acted on.
	CreateTrace(ctx context.Context, profileID int64, in TraceInput, rep Report, findings []TraceFinding) (Trace, error)
}

// DefaultProfileID is the profile a single-machine install uses. Migration 0001
// creates it.
const DefaultProfileID int64 = 1
