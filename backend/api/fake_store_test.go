package api

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Sreenivas-Sadhu-Prabhakara/downstream/backend/domain"
)

// A store that is a map.
//
// The point of declaring the interface in backend/domain is that this package
// can be tested without a database at all: these tests are about status codes,
// request shapes and the boundary's own rules, and a real database would only
// make them slower and more likely to fail for reasons that are not the
// handlers'.
type fakeStore struct {
	mu         sync.Mutex
	constructs map[string]domain.Construct
	settings   map[string]domain.Setting
	traces     map[int64]domain.Trace
	nextID     int64

	// failWith, when set, is returned by every method, so the 500 path can be
	// exercised without breaking anything.
	failWith error
}

// newFakeStore builds a store carrying the corpus that actually ships, read out
// of db/seed/reference.sql. A handler test against an invented corpus would
// prove nothing about the app that runs.
func newFakeStore(t *testing.T) *fakeStore {
	t.Helper()
	fs := &fakeStore{
		constructs: map[string]domain.Construct{},
		settings:   map[string]domain.Setting{},
		traces:     map[int64]domain.Trace{},
		nextID:     1,
	}
	for i, c := range seedConstructs(t) {
		c.ID = int64(i + 1)
		c.Active = true
		c.Source = domain.SourceSeed
		c.UpdatedAt = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		fs.constructs[c.Code] = c
	}
	for i, s := range seedSettings(t) {
		s.ID = int64(i + 1)
		s.Source = domain.SourceSeed
		s.UpdatedAt = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		fs.settings[s.Key] = s
	}
	return fs
}

func (f *fakeStore) check() error {
	if f.failWith != nil {
		return f.failWith
	}
	return nil
}

func (f *fakeStore) ListConstructs(_ context.Context, profileID int64, includeInactive bool) ([]domain.Construct, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.check(); err != nil {
		return nil, err
	}
	if profileID != domain.DefaultProfileID {
		return []domain.Construct{}, nil
	}
	out := []domain.Construct{}
	for _, c := range f.constructs {
		if c.Active || includeInactive {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out, nil
}

func (f *fakeStore) GetConstruct(_ context.Context, profileID int64, code string) (domain.Construct, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.check(); err != nil {
		return domain.Construct{}, err
	}
	c, ok := f.constructs[code]
	if !ok || profileID != domain.DefaultProfileID {
		return domain.Construct{}, fmt.Errorf("get construct: %w", domain.ErrNotFound)
	}
	return c, nil
}

func (f *fakeStore) UpdateConstruct(_ context.Context, profileID int64, code string, in domain.ConstructUpdate) (domain.Construct, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.check(); err != nil {
		return domain.Construct{}, err
	}
	c, ok := f.constructs[code]
	if !ok || profileID != domain.DefaultProfileID {
		return domain.Construct{}, fmt.Errorf("update construct: %w", domain.ErrNotFound)
	}
	c.Title = in.Title
	c.Tier = in.Tier
	c.LeavesOpen = in.LeavesOpen
	c.Guidance = in.Guidance
	c.Source = domain.SourceUser
	f.constructs[code] = c
	return c, nil
}

func (f *fakeStore) SetConstructActive(_ context.Context, profileID int64, code string, active bool) (domain.Construct, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.check(); err != nil {
		return domain.Construct{}, err
	}
	c, ok := f.constructs[code]
	if !ok || profileID != domain.DefaultProfileID {
		return domain.Construct{}, fmt.Errorf("set construct active: %w", domain.ErrNotFound)
	}
	c.Active = active
	c.Source = domain.SourceUser
	f.constructs[code] = c
	return c, nil
}

func (f *fakeStore) ListSettings(_ context.Context, profileID int64) ([]domain.Setting, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.check(); err != nil {
		return nil, err
	}
	if profileID != domain.DefaultProfileID {
		return []domain.Setting{}, nil
	}
	out := []domain.Setting{}
	for _, s := range f.settings {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

func (f *fakeStore) UpdateSetting(_ context.Context, profileID int64, key string, valueInt int64) (domain.Setting, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.check(); err != nil {
		return domain.Setting{}, err
	}
	s, ok := f.settings[key]
	if !ok || profileID != domain.DefaultProfileID {
		return domain.Setting{}, fmt.Errorf("update setting: %w", domain.ErrNotFound)
	}
	s.ValueInt = valueInt
	s.Source = domain.SourceUser
	f.settings[key] = s
	return s, nil
}

func (f *fakeStore) ListTraces(_ context.Context, profileID int64, limit int) ([]domain.Trace, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.check(); err != nil {
		return nil, err
	}
	out := []domain.Trace{}
	if profileID != domain.DefaultProfileID {
		return out, nil
	}
	for _, tr := range f.traces {
		summary := tr
		summary.Findings = nil
		summary.Workbook = nil
		out = append(out, summary)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (f *fakeStore) GetTrace(_ context.Context, profileID int64, id int64) (domain.Trace, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.check(); err != nil {
		return domain.Trace{}, err
	}
	tr, ok := f.traces[id]
	if !ok || profileID != domain.DefaultProfileID {
		return domain.Trace{}, fmt.Errorf("get trace: %w", domain.ErrNotFound)
	}
	return tr, nil
}

func (f *fakeStore) CreateTrace(_ context.Context, profileID int64, in domain.TraceInput, rep domain.Report, findings []domain.TraceFinding) (domain.Trace, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.check(); err != nil {
		return domain.Trace{}, err
	}
	for _, tr := range f.traces {
		if tr.Reference == in.Reference {
			return domain.Trace{}, fmt.Errorf("save trace: %w", domain.ErrDuplicate)
		}
	}
	tr := domain.Trace{
		ID: f.nextID, Reference: in.Reference, Title: in.Title,
		WorkbookName: in.WorkbookName, TracedOn: in.TracedOn,
		SelectionText: in.SelectionText, Workbook: in.Workbook,
		Provenance: domain.SourceUser, Findings: findings,
	}
	tr.CountsFrom(rep)
	f.nextID++
	f.traces[tr.ID] = tr
	_ = profileID
	return tr, nil
}

// --- the shipped corpus, read out of the SQL --------------------------------
//
// The same reader as backend/domain's tests. It is repeated here rather than
// exported because it is a test's business how it reads a fixture, and exporting
// it would put a SQL parser in the shipped binary.

var (
	constructInsert = regexp.MustCompile(`(?s)INSERT INTO construct_rule \([^)]*\)\s*VALUES\s*\((.*?)\)\s*ON CONFLICT`)
	settingInsert   = regexp.MustCompile(`(?s)INSERT INTO trace_setting \([^)]*\)\s*VALUES\s*\((.*?)\)\s*ON CONFLICT`)
)

func seedSQL(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../../db/seed/reference.sql")
	if err != nil {
		t.Fatalf("read db/seed/reference.sql: %v", err)
	}
	return string(data)
}

func sqlValues(list string) []string {
	var out []string
	var cur strings.Builder
	i := 0
	for i < len(list) {
		switch list[i] {
		case '\'':
			j := i + 1
			for j < len(list) {
				if list[j] == '\'' {
					if j+1 < len(list) && list[j+1] == '\'' {
						cur.WriteByte('\'')
						j += 2
						continue
					}
					break
				}
				cur.WriteByte(list[j])
				j++
			}
			i = j + 1
		case ',':
			out = append(out, strings.TrimSpace(cur.String()))
			cur.Reset()
			i++
		default:
			cur.WriteByte(list[i])
			i++
		}
	}
	out = append(out, strings.TrimSpace(cur.String()))
	return out
}

func seedConstructs(t *testing.T) []domain.Construct {
	t.Helper()
	matches := constructInsert.FindAllStringSubmatch(seedSQL(t), -1)
	if len(matches) == 0 {
		t.Fatal("db/seed/reference.sql carries no construct rows")
	}
	out := make([]domain.Construct, 0, len(matches))
	for _, m := range matches {
		v := sqlValues(m[1])
		if len(v) != 8 {
			t.Fatalf("a construct row has %d values, want 8", len(v))
		}
		tier, err := strconv.Atoi(v[4])
		if err != nil {
			t.Fatalf("construct %s has an unreadable tier %q", v[1], v[4])
		}
		out = append(out, domain.Construct{
			Code: v[1], Title: v[2], Disposition: domain.Disposition(v[3]),
			Tier: domain.Tier(tier), LeavesOpen: v[5], Guidance: v[6],
		})
	}
	return out
}

func seedSettings(t *testing.T) []domain.Setting {
	t.Helper()
	matches := settingInsert.FindAllStringSubmatch(seedSQL(t), -1)
	if len(matches) == 0 {
		t.Fatal("db/seed/reference.sql carries no setting rows")
	}
	out := make([]domain.Setting, 0, len(matches))
	for _, m := range matches {
		v := sqlValues(m[1])
		if len(v) != 6 {
			t.Fatalf("a setting row has %d values, want 6", len(v))
		}
		value, err := strconv.ParseInt(v[4], 10, 64)
		if err != nil {
			t.Fatalf("setting %s has an unreadable value %q", v[1], v[4])
		}
		out = append(out, domain.Setting{Key: v[1], Label: v[2], Unit: v[3], ValueInt: value})
	}
	return out
}
