package queries

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jbrusegaard/graph-struct-manager-docs/examples/internal/testdb"
	"github.com/jbrusegaard/graph-struct-manager/comparator"
	"github.com/jbrusegaard/graph-struct-manager/gremlin/driver"
	"github.com/jbrusegaard/graph-struct-manager/gsmtypes"
)

// seedPeople creates the page's three people — alice (28), bob (35), and
// carol (19) — and registers each vertex's cleanup before anything else can
// fail, so a mid-seed error cannot leak vertices.
func seedPeople(t *testing.T, db *driver.GremlinDriver) []Person {
	t.Helper()
	specs := []Person{
		{Name: "alice", Age: 28},
		{Name: "bob", Age: 35},
		{Name: "carol", Age: 19},
	}
	seeded := make([]Person, 0, len(specs))
	for _, spec := range specs {
		p := spec
		if err := driver.Create(db, &p); err != nil {
			t.Fatalf("seed: create %s: %v", p.Name, err)
		}
		id := p.ID
		t.Cleanup(func() {
			// gremlingo v3.7.4 Iterate returns a channel, not an error.
			if err := <-db.G().V(id).Drop().Iterate(); err != nil {
				t.Errorf("cleanup: drop person %v: %v", id, err)
			}
		})
		seeded = append(seeded, p)
	}
	return seeded
}

// personNames renders the names in result order.
func personNames(people []Person) []string {
	names := make([]string, 0, len(people))
	for _, p := range people {
		names = append(names, p.Name)
	}
	return names
}

// capturingLogger records warnings so tests can assert on driver warnings.
type capturingLogger struct {
	mu       sync.Mutex
	warnings []string
}

func (l *capturingLogger) Debugf(string, ...any) {}
func (l *capturingLogger) Infof(string, ...any)  {}
func (l *capturingLogger) Errorf(string, ...any) {}

func (l *capturingLogger) Warnf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.warnings = append(l.warnings, fmt.Sprintf(format, args...))
}

func (l *capturingLogger) countContaining(substr string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, w := range l.warnings {
		if strings.Contains(w, substr) {
			n++
		}
	}
	return n
}

// openCapturingDB opens a second driver with a warning-capturing logger,
// for the tests that pin warning behavior.
func openCapturingDB(t *testing.T) (*driver.GremlinDriver, *capturingLogger) {
	t.Helper()
	if os.Getenv("GSM_LIVE") != "1" {
		t.Skip("set GSM_LIVE=1 and docker compose up -d")
	}
	url := os.Getenv("GSM_TEST_URL")
	if url == "" {
		url = "ws://localhost:8182"
	}
	logger := &capturingLogger{}
	db, err := driver.Open(url, driver.Config{Logger: logger})
	if err != nil {
		t.Fatalf("open gremlin driver at %s: %v", url, err)
	}
	t.Cleanup(db.Close)
	return db, logger
}

func TestWhereEq(t *testing.T) {
	db := testdb.OpenTestDB(t)
	people := seedPeople(t, db)

	found, err := FindByName(db, "alice")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	if found.ID != people[0].ID || found.Name != "alice" || found.Age != 28 {
		t.Errorf("FindByName returned %+v, want alice (%v)", found, people[0].ID)
	}

	_, err = FindByName(db, "dave")
	if !errors.Is(err, gsmtypes.ErrNotFound) {
		t.Errorf("FindByName(missing) error = %v, want gsmtypes.ErrNotFound", err)
	}
}

func TestWhereChain(t *testing.T) {
	db := testdb.OpenTestDB(t)
	seedPeople(t, db)

	got, err := AdultsNamed(db, "carol", 18)
	if err != nil {
		t.Fatalf("AdultsNamed: %v", err)
	}
	if len(got) != 1 || got[0].Name != "carol" {
		t.Errorf("AdultsNamed(carol, 18) = %v, want [carol]", personNames(got))
	}

	// The second condition must actually filter: carol is under 20.
	got, err = AdultsNamed(db, "carol", 20)
	if err != nil {
		t.Fatalf("AdultsNamed: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("AdultsNamed(carol, 20) = %v, want []", personNames(got))
	}

	got, err = AdultsNamed(db, "bob", 30)
	if err != nil {
		t.Fatalf("AdultsNamed: %v", err)
	}
	if len(got) != 1 || got[0].Name != "bob" {
		t.Errorf("AdultsNamed(bob, 30) = %v, want [bob]", personNames(got))
	}
}

func TestWhereTraversal(t *testing.T) {
	db := testdb.OpenTestDB(t)
	seedPeople(t, db)

	got, err := PeopleBetweenAge(db, 18, 30)
	if err != nil {
		t.Fatalf("PeopleBetweenAge: %v", err)
	}
	if !slices.Equal(personNames(got), []string{"alice", "carol"}) &&
		!slices.Equal(personNames(got), []string{"carol", "alice"}) {
		t.Errorf("PeopleBetweenAge(18, 30) = %v, want [alice carol] in some order", personNames(got))
	}

	got, err = PeopleBetweenAge(db, 30, 40)
	if err != nil {
		t.Fatalf("PeopleBetweenAge: %v", err)
	}
	if len(got) != 1 || got[0].Name != "bob" {
		t.Errorf("PeopleBetweenAge(30, 40) = %v, want [bob]", personNames(got))
	}
}

func TestSelect(t *testing.T) {
	db := testdb.OpenTestDB(t)
	people := seedPeople(t, db)

	got, err := ListNames(db)
	if err != nil {
		t.Fatalf("ListNames: %v", err)
	}
	if len(got) != len(people) {
		t.Fatalf("ListNames returned %d people, want %d", len(got), len(people))
	}
	wantNames := []string{"alice", "bob", "carol"}
	for _, p := range got {
		if !slices.Contains(wantNames, p.Name) {
			t.Errorf("ListNames returned unexpected name %q", p.Name)
		}
		if p.Age != 0 {
			t.Errorf("ListNames: %s Age = %d, want 0 (age was not selected)", p.Name, p.Age)
		}
		if p.ID == nil {
			t.Errorf("ListNames: %s has no ID; the ID must always be fetched", p.Name)
		}
	}
}

func TestLabels(t *testing.T) {
	db := testdb.OpenTestDB(t)
	seedPeople(t, db)

	got, err := PeopleUnderLabel(db, "person")
	if err != nil {
		t.Fatalf("PeopleUnderLabel: %v", err)
	}
	if len(got) != 3 {
		t.Errorf("PeopleUnderLabel(person) returned %d people, want 3", len(got))
	}
}

func TestDedup(t *testing.T) {
	db := testdb.OpenTestDB(t)
	people := seedPeople(t, db)

	// Repeating an ID: the traversal surfaces the vertex once per occurrence,
	// and Dedup collapses the repeats to one row per vertex.
	plain, err := PeopleWithIDs(db, people[0].ID, people[0].ID, people[1].ID)
	if err != nil {
		t.Fatalf("PeopleWithIDs: %v", err)
	}
	if len(plain) != 3 {
		t.Errorf("PeopleWithIDs(dup ids) returned %d people (%v), want 3 (duplicate kept)",
			len(plain), personNames(plain))
	}
	deduped, err := UniquePeople(db, people[0].ID, people[0].ID, people[1].ID)
	if err != nil {
		t.Fatalf("UniquePeople: %v", err)
	}
	if len(deduped) != 2 {
		t.Errorf("UniquePeople(dup ids) returned %d people (%v), want 2",
			len(deduped), personNames(deduped))
	}
}

func TestLimit(t *testing.T) {
	db := testdb.OpenTestDB(t)
	seedPeople(t, db)

	got, err := Youngest(db, 2)
	if err != nil {
		t.Fatalf("Youngest: %v", err)
	}
	if len(got) != 2 || got[0].Name != "carol" || got[1].Name != "alice" {
		t.Errorf("Youngest(2) = %v, want [carol alice]", personNames(got))
	}
}

func TestOffsetRange(t *testing.T) {
	db, logger := openCapturingDB(t)
	seedPeople(t, db)

	// Age-ordered list is carol(19), alice(28), bob(35).
	middle, err := MiddleAges(db)
	if err != nil {
		t.Fatalf("MiddleAges: %v", err)
	}
	if len(middle) != 2 || middle[0].Name != "alice" || middle[1].Name != "bob" {
		t.Errorf("MiddleAges = %v, want [alice bob]", personNames(middle))
	}

	page, err := Page(db, 1, 2)
	if err != nil {
		t.Fatalf("Page: %v", err)
	}
	if len(page) != 2 || page[0].Name != "alice" || page[1].Name != "bob" {
		t.Errorf("Page(1, 2) = %v, want [alice bob]", personNames(page))
	}

	// Range after Offset is dropped with a warning: the result is the
	// skip-only stream, not the range.
	got, err := driver.Model[Person](db).
		OrderBy("age", driver.Asc).
		Offset(1).
		Range(1, 3).
		Find()
	if err != nil {
		t.Fatalf("offset-then-range: %v", err)
	}
	if len(got) != 2 || got[0].Name != "alice" || got[1].Name != "bob" {
		t.Errorf("Offset(1).Range(1, 3) = %v, want [alice bob] (range ignored)", personNames(got))
	}
	if n := logger.countContaining("Range should not be used with offset"); n != 1 {
		t.Errorf("offset-then-range warned %d times with %q, want exactly 1",
			n, "Range should not be used with offset")
	}
}

func TestOrderBy(t *testing.T) {
	db := testdb.OpenTestDB(t)
	seedPeople(t, db)

	got, err := ByAgeDesc(db)
	if err != nil {
		t.Fatalf("ByAgeDesc: %v", err)
	}
	if len(got) != 3 || got[0].Name != "bob" || got[1].Name != "alice" || got[2].Name != "carol" {
		t.Errorf("ByAgeDesc = %v, want [bob alice carol]", personNames(got))
	}
}

func TestFindTakeCount(t *testing.T) {
	db := testdb.OpenTestDB(t)
	people := seedPeople(t, db)

	all, err := ListPeople(db)
	if err != nil {
		t.Fatalf("ListPeople: %v", err)
	}
	if len(all) != len(people) {
		t.Errorf("ListPeople returned %d people, want %d", len(all), len(people))
	}

	first, err := FirstPerson(db)
	if err != nil {
		t.Fatalf("FirstPerson: %v", err)
	}
	if first.Name != "alice" || first.ID != people[0].ID {
		t.Errorf("FirstPerson = %+v, want alice (%v)", first, people[0].ID)
	}

	count, err := CountPeople(db)
	if err != nil {
		t.Fatalf("CountPeople: %v", err)
	}
	if count != len(people) {
		t.Errorf("CountPeople = %d, want %d", count, len(people))
	}
}

func TestIDLookup(t *testing.T) {
	db := testdb.OpenTestDB(t)
	people := seedPeople(t, db)

	got, err := PersonByID(db, people[1].ID)
	if err != nil {
		t.Fatalf("PersonByID: %v", err)
	}
	if got.ID != people[1].ID || got.Name != "bob" || got.Age != 35 {
		t.Errorf("PersonByID(%v) = %+v, want bob", people[1].ID, got)
	}

	_, err = PersonByID(db, "no-such-vertex-id")
	if !errors.Is(err, gsmtypes.ErrNotFound) {
		t.Errorf("PersonByID(missing) error = %v, want gsmtypes.ErrNotFound", err)
	}
}

func TestIDsFilter(t *testing.T) {
	db := testdb.OpenTestDB(t)
	people := seedPeople(t, db)

	got, err := PeopleWithIDs(db, people[0].ID, people[2].ID)
	if err != nil {
		t.Fatalf("PeopleWithIDs: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("PeopleWithIDs returned %d people, want 2", len(got))
	}
	names := personNames(got)
	if !slices.Contains(names, "alice") || !slices.Contains(names, "carol") {
		t.Errorf("PeopleWithIDs = %v, want [alice carol] in some order", names)
	}

	// No IDs narrows nothing: the query scans the whole label.
	got, err = PeopleWithIDs(db)
	if err != nil {
		t.Fatalf("PeopleWithIDs: %v", err)
	}
	if len(got) != len(people) {
		t.Errorf("PeopleWithIDs() returned %d people, want %d", len(got), len(people))
	}
}

func TestSubTraversal(t *testing.T) {
	db := testdb.OpenTestDB(t)
	people := seedPeople(t, db)

	topic := Topic{Title: "graphs"}
	if err := driver.Create(db, &topic); err != nil {
		t.Fatalf("create topic: %v", err)
	}
	t.Cleanup(func() {
		if err := <-db.G().V(topic.ID).Drop().Iterate(); err != nil {
			t.Errorf("cleanup: drop topic %v: %v", topic.ID, err)
		}
	})

	edges := []SubscribesTo{
		{Weight: 1.5}, // alice
		{Weight: 3.0}, // carol
	}
	endpoints := []any{people[0].ID, people[2].ID}
	for i, e := range edges {
		edge := e
		if err := driver.CreateEdge(db, &edge, endpoints[i], topic.ID); err != nil {
			t.Fatalf("create edge: %v", err)
		}
		id := edge.ID
		t.Cleanup(func() {
			if err := <-db.G().E(id).Drop().Iterate(); err != nil {
				t.Errorf("cleanup: drop edge %v: %v", id, err)
			}
		})
	}

	rows, err := CountSubscribedTopics(db)
	if err != nil {
		t.Fatalf("CountSubscribedTopics: %v", err)
	}
	counts := map[string]int{}
	for _, row := range rows {
		counts[row.Name] = row.TopicCount
	}
	if counts["alice"] != 1 || counts["bob"] != 0 || counts["carol"] != 1 {
		t.Errorf("topic counts = %v, want alice 1, bob 0, carol 1", counts)
	}
}

func TestScopes(t *testing.T) {
	db := testdb.OpenTestDB(t)
	seedPeople(t, db)

	got, err := AdultsUnder(db, 30)
	if err != nil {
		t.Fatalf("AdultsUnder: %v", err)
	}
	names := personNames(got)
	slices.Sort(names)
	if !slices.Equal(names, []string{"alice", "carol"}) {
		t.Errorf("AdultsUnder(30) = %v, want [alice carol] in some order", names)
	}

	// Nil scopes are ignored, so a single bad scope cannot drop the chain.
	got, err = driver.Model[Person](db).
		Scopes(nil, adultOnly, nil).
		Find()
	if err != nil {
		t.Fatalf("Scopes with nils: %v", err)
	}
	if len(got) != 3 {
		t.Errorf("Scopes(nil, adultOnly, nil) = %v, want all three people", personNames(got))
	}
}

// pins v0.6.5 behavior; revisit at update pass.
// Count runs the query's full step pipeline — including Limit — so a limited
// query counts the limited stream, not the label.
func TestCountHonorsLimit(t *testing.T) {
	db := testdb.OpenTestDB(t)

	// Six throwaway people with unique names keep the count scoped to this
	// test regardless of what else lives under the person label.
	names := []string{"limit-1", "limit-2", "limit-3", "limit-4", "limit-5", "limit-6"}
	for _, name := range names {
		p := Person{Name: name, Age: 20}
		if err := driver.Create(db, &p); err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		id := p.ID
		t.Cleanup(func() {
			if err := <-db.G().V(id).Drop().Iterate(); err != nil {
				t.Errorf("cleanup: drop %v: %v", id, err)
			}
		})
	}

	scoped := func() *driver.Query[Person] {
		return driver.Model[Person](db).Where("name", comparator.IN, names)
	}

	total, err := scoped().Count()
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	if total != 6 {
		t.Fatalf("scoped Count = %d, want 6", total)
	}

	limited, err := scoped().Limit(5).Count()
	if err != nil {
		t.Fatalf("Count after Limit: %v", err)
	}
	if limited != 5 {
		t.Errorf("Count after Limit(5) = %d, want 5 (Count honors Limit)", limited)
	}
}

// pins v0.6.5 behavior; revisit at update pass.
// CONTAINS with a non-string value drops the condition entirely, so the
// query returns the unfiltered set instead of matching nothing.
func TestContainsNonStringNoOp(t *testing.T) {
	db := testdb.OpenTestDB(t)
	seedPeople(t, db)

	unfiltered, err := driver.Model[Person](db).
		Where("name", comparator.CONTAINS, 42).
		Find()
	if err != nil {
		t.Fatalf("CONTAINS non-string: %v", err)
	}
	if len(unfiltered) != 3 {
		t.Errorf("CONTAINS 42 returned %d people (%v), want the unfiltered set of 3",
			len(unfiltered), personNames(unfiltered))
	}

	filtered, err := driver.Model[Person](db).
		Where("name", comparator.CONTAINS, "li").
		Find()
	if err != nil {
		t.Fatalf("CONTAINS string: %v", err)
	}
	if len(filtered) != 1 || filtered[0].Name != "alice" {
		t.Errorf(`CONTAINS "li" = %v, want [alice]`, personNames(filtered))
	}
}

// pins v0.6.5 behavior; revisit at update pass.
// A numeric property loaded into a string field renders as its decimal text
// ("28"), not Go's rune conversion ("28" would become a control character).
func TestNumericStringLoad(t *testing.T) {
	db := testdb.OpenTestDB(t)
	seedPeople(t, db)

	views, err := AgeViews(db)
	if err != nil {
		t.Fatalf("AgeViews: %v", err)
	}
	ages := map[string]string{}
	for _, v := range views {
		ages[v.Name] = v.Age
	}
	for name, want := range map[string]string{
		"alice": "28",
		"bob":   "35",
		"carol": "19",
	} {
		if ages[name] != want {
			t.Errorf("AgeViews[%s] = %q, want %q (decimal text, not rune mojibake)", name, ages[name], want)
		}
	}
}

// pins v0.6.5 behavior; revisit at update pass.
// The "Select was already defined" warning fires when the model has NO
// pre-selected fields (unmapped-properties models) — the opposite of what
// its message says — and never fires for normal tagged models, even when
// Select is called repeatedly.
func TestSelectWarningDirection(t *testing.T) {
	db, logger := openCapturingDB(t)
	seedPeople(t, db)

	got, err := driver.Model[Person](db).Select("name").Select("age").Find()
	if err != nil {
		t.Fatalf("double Select: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("double Select returned %d people, want 3", len(got))
	}
	for _, p := range got {
		if p.Name != "" {
			t.Errorf("double Select: %s Name = %q, want \"\" (only age was selected last)", p.Name, p.Name)
		}
		if p.Age == 0 {
			t.Errorf("double Select: Age = 0 for every row; age should be selected")
		}
	}
	if n := logger.countContaining("Select"); n != 0 {
		t.Errorf("normal model Select warned %d time(s); want none", n)
	}

	// An unmapped-properties model starts with an empty fetch list, so its
	// first Select triggers the "already defined" warning.
	if _, err := driver.Model[UnmappedPerson](db).Select("name").Find(); err != nil {
		t.Fatalf("unmapped Select: %v", err)
	}
	if n := logger.countContaining("Select was already defined"); n != 1 {
		t.Errorf("unmapped model Select warned %d time(s); want exactly 1", n)
	}
}

// UnmappedPerson implements gsmtypes.UnmappedPropertiesType, which makes the
// driver start its query with an empty selected-field list.
type UnmappedPerson struct {
	gsmtypes.Vertex
	Name   string         `gremlin:"name"`
	Extras map[string]any `gremlin:"-"`
}

func (u *UnmappedPerson) SetUnmappedProperties(properties map[string]any) {
	u.Extras = properties
}
