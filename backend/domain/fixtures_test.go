package domain

import (
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The corpus, read out of the SQL that ships.
//
// The tests below are about what this app finds, and what it finds is decided
// by the corpus. Building a corpus in Go for them to use would test the tests:
// the shipped rows would be free to say anything, and a row nothing produces or
// a code with no row would both go unnoticed. So the corpus comes out of
// db/seed/reference.sql, which is the file the product applies on every start.

// seedFile reads a file from db/seed, relative to backend/domain, which is where
// `go test` runs.
func seedFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../../db/seed/" + name)
	if err != nil {
		t.Fatalf("read db/seed/%s: %v", name, err)
	}
	return string(data)
}

var (
	constructInsert = regexp.MustCompile(`(?s)INSERT INTO construct_rule \([^)]*\)\s*VALUES\s*\((.*?)\)\s*ON CONFLICT`)
	settingInsert   = regexp.MustCompile(`(?s)INSERT INTO trace_setting \([^)]*\)\s*VALUES\s*\((.*?)\)\s*ON CONFLICT`)
)

// sqlValues splits the VALUES list of one statement into its fields, keeping a
// single-quoted string whole and collapsing its doubled quotes.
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

// seedConstructs reads the shipped corpus.
func seedConstructs(t *testing.T) []Construct {
	t.Helper()
	sql := seedFile(t, "reference.sql")
	matches := constructInsert.FindAllStringSubmatch(sql, -1)
	if len(matches) == 0 {
		t.Fatal("db/seed/reference.sql carries no INSERT INTO construct_rule")
	}
	out := make([]Construct, 0, len(matches))
	for i, m := range matches {
		v := sqlValues(m[1])
		if len(v) != 8 {
			t.Fatalf("construct %d has %d values, want 8: %q", i, len(v), m[1])
		}
		tier, err := strconv.Atoi(v[4])
		if err != nil {
			t.Fatalf("construct %s has an unreadable tier %q", v[1], v[4])
		}
		out = append(out, Construct{
			ID: int64(i + 1), Code: v[1], Title: v[2],
			Disposition: Disposition(v[3]), Tier: Tier(tier),
			LeavesOpen: v[5], Guidance: v[6],
			Active: true, Source: Source(v[7]),
		})
	}
	return out
}

// seedSettings reads the shipped operational defaults.
func seedSettings(t *testing.T) []Setting {
	t.Helper()
	sql := seedFile(t, "reference.sql")
	matches := settingInsert.FindAllStringSubmatch(sql, -1)
	if len(matches) == 0 {
		t.Fatal("db/seed/reference.sql carries no INSERT INTO trace_setting")
	}
	out := make([]Setting, 0, len(matches))
	for i, m := range matches {
		v := sqlValues(m[1])
		if len(v) != 6 {
			t.Fatalf("setting %d has %d values, want 6: %q", i, len(v), m[1])
		}
		value, err := strconv.ParseInt(v[4], 10, 64)
		if err != nil {
			t.Fatalf("setting %s has an unreadable value %q", v[1], v[4])
		}
		out = append(out, Setting{
			ID: int64(i + 1), Key: v[1], Label: v[2], Unit: v[3],
			ValueInt: value, Source: Source(v[5]),
		})
	}
	return out
}

func seedCorpus(t *testing.T) ConstructSet {
	t.Helper()
	return NewConstructSet(seedConstructs(t))
}

func TestTheCorpusAndTheReaderKnowTheSameCodes(t *testing.T) {
	corpus := map[string]bool{}
	for _, c := range seedConstructs(t) {
		if corpus[c.Code] {
			t.Errorf("%s is in db/seed/reference.sql twice", c.Code)
		}
		corpus[c.Code] = true
	}
	reader := map[string]bool{}
	for _, c := range AllConstructCodes {
		if reader[c] {
			t.Errorf("%s is in AllConstructCodes twice", c)
		}
		reader[c] = true
	}
	for code := range corpus {
		if !reader[code] {
			t.Errorf("db/seed/reference.sql carries %s, which nothing in this package produces", code)
		}
	}
	for code := range reader {
		if !corpus[code] {
			t.Errorf("this package produces %s, which no corpus row can explain, re-grade or switch off", code)
		}
	}
}

func TestEveryShippedRowIsCompleteAndInsideTheScalesItDeclares(t *testing.T) {
	rows := seedConstructs(t)
	if len(rows) == 0 {
		t.Fatal("the corpus is empty")
	}
	for _, c := range rows {
		if !c.Disposition.Known() {
			t.Errorf("%s ships with the disposition %q, which is not one of the three", c.Code, c.Disposition)
		}
		if !c.Tier.Known() {
			t.Errorf("%s ships at tier %d, outside the four-way scale", c.Code, c.Tier)
		}
		if strings.TrimSpace(c.Title) == "" {
			t.Errorf("%s ships with no title", c.Code)
		}
		if strings.TrimSpace(c.LeavesOpen) == "" {
			t.Errorf("%s ships without saying what it leaves open, which is the field this app exists for", c.Code)
		}
		if strings.TrimSpace(c.Guidance) == "" {
			t.Errorf("%s ships with no guidance", c.Code)
		}
		if c.Source != SourceSeed {
			t.Errorf("%s ships as %q, want 'seed'", c.Code, c.Source)
		}
		// Nothing in this corpus is presented as coming from a source, and a
		// row that quoted one would be a claim no test backs. Checking for the
		// giveaway words is cheap and catches the drift before it ships.
		lowered := strings.ToLower(c.Title + " " + c.LeavesOpen)
		for _, giveaway := range []string{"ecma-376", "iso/iec", "section 18.", "the specification says"} {
			if strings.Contains(lowered, giveaway) {
				t.Errorf("%s reads as if it were quoting a source (%q); the corpus ships uncited", c.Code, giveaway)
			}
		}
	}
}

func TestEveryShippedSettingIsOneTheDomainUses(t *testing.T) {
	known := map[string]int64{
		SettingMaxWorkbookBytes: DefaultMaxWorkbookBytes,
		SettingMaxFormulaCells:  DefaultMaxFormulaCells,
		SettingMaxDepth:         DefaultMaxDepth,
		SettingMaxFindings:      DefaultMaxFindings,
	}
	rows := seedSettings(t)
	if len(rows) != len(known) {
		t.Fatalf("the seed carries %d settings and the domain uses %d", len(rows), len(known))
	}
	for _, s := range rows {
		want, ok := known[s.Key]
		if !ok {
			t.Errorf("the seed carries the setting %q, which nothing reads", s.Key)
			continue
		}
		// The shipped value and the fallback the domain uses when the row is
		// missing have to agree, or a database that has not been seeded yet
		// behaves differently from one that has, silently.
		if s.ValueInt != want {
			t.Errorf("%s ships at %d and the fallback in the domain is %d", s.Key, s.ValueInt, want)
		}
		if errs := ValidateSettingValue(s.Key, s.ValueInt); !errs.OK() {
			t.Errorf("%s ships at a value the app would refuse: %v", s.Key, errs)
		}
	}
}

// sortedCodes is a stable list of the codes in a slice of findings, for
// comparing what a trace found against what a test expects.
func sortedCodes(findings []TraceFinding) []string {
	out := make([]string, 0, len(findings))
	for _, f := range findings {
		out = append(out, f.ConstructCode)
	}
	sort.Strings(out)
	return out
}

// locations renders one output of a report as "Sheet!Cell code" lines, in the
// order the report produced them, which is what a test asserts against.
func locations(findings []TraceFinding) []string {
	out := make([]string, 0, len(findings))
	for _, f := range findings {
		out = append(out, f.Location()+" "+f.ConstructCode)
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
