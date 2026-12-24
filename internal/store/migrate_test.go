package store

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	. "github.com/onsi/gomega"
)

func Test_migrate(t *testing.T) {
	g := NewWithT(t)
	db := openDB(g, t)
	files := fstest.MapFS{
		"0001_widgets.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE widgets (id INTEGER PRIMARY KEY, name TEXT NOT NULL)"),
		},
	}

	g.Expect(migrate(t.Context(), db, files, fixedClock())).To(Succeed())

	// The table is there, and the ledger records the file with the sha256 of
	// its bytes and when it ran.
	_, err := db.ExecContext(t.Context(), "INSERT INTO widgets (name) VALUES ('one')")
	g.Expect(err).NotTo(HaveOccurred())

	applied, err := appliedMigrations(t.Context(), db)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(applied).To(HaveLen(1))
	carried, err := readMigrations(files)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(applied["0001_widgets.sql"]).To(Equal(carried[0].Sum))

	var at string
	row := db.QueryRowContext(t.Context(), "SELECT applied FROM schema_migrations")
	g.Expect(row.Scan(&at)).To(Succeed())
	g.Expect(at).To(Equal(FormatTime(fixedClock()())))

	// Running again applies nothing and reports nothing.
	g.Expect(migrate(t.Context(), db, files, fixedClock())).To(Succeed())
	applied, err = appliedMigrations(t.Context(), db)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(applied).To(HaveLen(1))
}

func Test_migrateAppliesInOrder(t *testing.T) {
	g := NewWithT(t)
	db := openDB(g, t)
	// 0002 depends on the table 0001 creates, so applying them out of order
	// fails rather than passing quietly. 0001 also holds two statements, which
	// is what a real schema migration looks like.
	files := fstest.MapFS{
		"0002_second.sql": &fstest.MapFile{
			Data: []byte("INSERT INTO widgets (name) VALUES ('from 0002')"),
		},
		"0001_first.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE widgets (id INTEGER PRIMARY KEY, name TEXT NOT NULL);\nCREATE INDEX widgets_name ON widgets (name);"),
		},
	}

	g.Expect(migrate(t.Context(), db, files, fixedClock())).To(Succeed())

	var name string
	row := db.QueryRowContext(t.Context(), "SELECT name FROM widgets")
	g.Expect(row.Scan(&name)).To(Succeed())
	g.Expect(name).To(Equal("from 0002"))

	// The index proves the second statement in 0001 ran, not only the first.
	var count int
	row = db.QueryRowContext(t.Context(), "SELECT count(*) FROM sqlite_master WHERE type = 'index' AND name = 'widgets_name'")
	g.Expect(row.Scan(&count)).To(Succeed())
	g.Expect(count).To(Equal(1))
}

func Test_migrateFromTwoProcessesAtOnce(t *testing.T) {
	g := NewWithT(t)
	// Two handles are two writers as far as SQLite is concerned. Both read an
	// empty ledger, so without a recheck inside the transaction the loser runs
	// CREATE TABLE against a schema the winner has already built.
	//
	// The ledger being created outside a transaction failed here too, as
	// SQLITE_BUSY on a read lock trying to upgrade, which busy_timeout does not
	// retry.
	path := filepath.Join(t.TempDir(), "eyeball.db")
	// Put the file into WAL first. Setting the journal mode on a database that
	// does not exist yet takes an exclusive lock, and two openers racing that
	// is a different race from the one under test. Conflating the two made this
	// fail about twice in ten runs.
	warm, err := sql.Open("sqlite", dsn(path))
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(warm.PingContext(t.Context())).To(Succeed())
	g.Expect(warm.Close()).To(Succeed())

	files := fstest.MapFS{
		"0001_widgets.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE widgets (id INTEGER PRIMARY KEY)"),
		},
	}

	const openers = 4
	var wg sync.WaitGroup
	errs := make([]error, openers)
	for i := range openers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			db, err := sql.Open("sqlite", dsn(path))
			if err != nil {
				errs[i] = err
				return
			}
			defer func() { _ = db.Close() }()
			db.SetMaxOpenConns(1)
			errs[i] = migrate(t.Context(), db, files, fixedClock())
		}()
	}
	wg.Wait()
	for i := range openers {
		g.Expect(errs[i]).NotTo(HaveOccurred())
	}

	// Applied once, recorded once.
	check, err := sql.Open("sqlite", dsn(path))
	g.Expect(err).NotTo(HaveOccurred())
	defer func() { _ = check.Close() }()
	var count int
	row := check.QueryRowContext(t.Context(), "SELECT count(*) FROM schema_migrations")
	g.Expect(row.Scan(&count)).To(Succeed())
	g.Expect(count).To(Equal(1))
}

// 0006 rebuilds the comments table. A comment written before it reads back
// after it, with its id, its reply and its delivery.
func Test_migrateKeepsCommentsThroughTheRebuild(t *testing.T) {
	g := NewWithT(t)
	db := openDB(g, t)
	all, err := readMigrations(migrationFS())
	g.Expect(err).NotTo(HaveOccurred())
	before := fstest.MapFS{}
	for _, m := range all {
		if m.Name < "0006" {
			before[m.Name] = &fstest.MapFile{Data: []byte(m.SQL)}
		}
	}
	g.Expect(migrate(t.Context(), db, before, fixedClock())).To(Succeed())
	at := "2026-08-26T04:05:06.000Z"
	rows := []string{
		"INSERT INTO projects (id, root, name, created) VALUES (1, '/tmp/p', 'p', '" + at + "')",
		"INSERT INTO reviews (id, project_id, agent, title, state, created, updated) VALUES (1, 1, 'a', 't', 'open', '" + at + "', '" + at + "')",
		"INSERT INTO rounds (id, review_id, number, note, base_commit, created) VALUES (1, 1, 1, 'n', '', '" + at + "')",
		"INSERT INTO comments (id, round_id, level, path, start_line, end_line, quoted, body, created, updated, reply, delivered) VALUES (7, 1, 'line', 'a.go', 3, 4, 'x', 'a point', '" + at + "', '" + at + "', 'done', '" + at + "')",
	}
	for _, q := range rows {
		_, err = db.ExecContext(t.Context(), q)
		g.Expect(err).NotTo(HaveOccurred(), q)
	}
	g.Expect(migrate(t.Context(), db, migrationFS(), fixedClock())).To(Succeed())
	var (
		id               int64
		body, reply, sub string
		start, end       int
	)
	row := db.QueryRowContext(t.Context(), "SELECT id, body, reply, submission, start_line, end_line FROM comments")
	g.Expect(row.Scan(&id, &body, &reply, &sub, &start, &end)).To(Succeed())
	g.Expect(id).To(Equal(int64(7)))
	g.Expect(body).To(Equal("a point"))
	g.Expect(reply).To(Equal("done"))
	g.Expect(sub).To(BeEmpty())
	g.Expect([]int{start, end}).To(Equal([]int{3, 4}))
}

// 0011 adds the old line and its side to comments with ALTER TABLE. A comment
// written before it, at any level, reads back unchanged with no old line, since
// the old line of a removed-row comment was never stored. The daemon applies
// this to a database that already holds reviews.
func Test_migrateKeepsCommentsWithNoOldLine(t *testing.T) {
	g := NewWithT(t)
	db := openDB(g, t)
	all, err := readMigrations(migrationFS())
	g.Expect(err).NotTo(HaveOccurred())
	before := fstest.MapFS{}
	for _, m := range all {
		if m.Name < "0011" {
			before[m.Name] = &fstest.MapFile{Data: []byte(m.SQL)}
		}
	}
	g.Expect(before).To(HaveKey("0010_working_copies.sql"))
	g.Expect(migrate(t.Context(), db, before, fixedClock())).To(Succeed())
	at := "2026-08-26T04:05:06.000Z"
	comment := func(id int, level, path, start, end, quoted string) string {
		return fmt.Sprintf(
			"INSERT INTO comments (id, round_id, level, path, start_line, end_line, quoted, body, created, updated, reply, delivered, submission) VALUES (%d, 1, '%s', %s, %s, %s, %s, 'point %d', '%s', '%s', 'done', '%s', 'k%d')",
			id,
			level,
			path,
			start,
			end,
			quoted,
			id,
			at,
			at,
			at,
			id,
		)
	}
	rows := []string{
		"INSERT INTO projects (id, root, name, created) VALUES (1, '/tmp/p', 'p', '" + at + "')",
		"INSERT INTO reviews (id, project_id, agent, title, state, created, updated) VALUES (1, 1, 'a', 't', 'open', '" + at + "', '" + at + "')",
		"INSERT INTO working_copies (id, project_id, root, created) VALUES (1, 1, '/tmp/p', '" + at + "')",
		"INSERT INTO rounds (id, review_id, number, note, base_commit, created, working_copy_id) VALUES (1, 1, 1, 'n', '', '" + at + "', 1)",
		comment(1, "review", "NULL", "NULL", "NULL", "NULL"),
		comment(2, "file", "'a.go'", "NULL", "NULL", "NULL"),
		comment(3, "line", "'a.go'", "3", "4", "'x'"),
		comment(4, "passage", "'a.md'", "5", "9", "'a passage'"),
		comment(100, "file", "'a.go'", "NULL", "NULL", "'\treturn nil'"),
	}
	for _, q := range rows {
		_, err = db.ExecContext(t.Context(), q)
		g.Expect(err).NotTo(HaveOccurred(), q)
	}
	g.Expect(migrate(t.Context(), db, migrationFS(), fixedClock())).To(Succeed())

	query := `SELECT id, level, coalesce(path, ''), coalesce(start_line, 0), coalesce(end_line, 0),
		coalesce(quoted, ''), body, reply, delivered, submission, old_line IS NULL, old_base
		FROM comments ORDER BY id`
	found, err := db.QueryContext(t.Context(), query)
	g.Expect(err).NotTo(HaveOccurred())
	defer func() { _ = found.Close() }()
	var got []string
	for found.Next() {
		var (
			id                                                  int
			level, path, quoted, body, reply, delivered, submit string
			start, end, base                                    int
			noOldLine                                           bool
		)
		g.Expect(found.Scan(&id, &level, &path, &start, &end, &quoted, &body, &reply, &delivered, &submit, &noOldLine, &base)).To(Succeed())
		g.Expect(noOldLine).To(BeTrue(), "comment %d", id)
		g.Expect(base).To(BeZero(), "comment %d", id)
		g.Expect(reply).To(Equal("done"))
		g.Expect(delivered).To(Equal(at))
		g.Expect(submit).To(Equal("k" + strconv.Itoa(id)))
		g.Expect(body).To(Equal("point " + strconv.Itoa(id)))
		got = append(got, strings.Join([]string{level, path, strconv.Itoa(start), strconv.Itoa(end), quoted}, "|"))
	}
	g.Expect(found.Err()).NotTo(HaveOccurred())
	g.Expect(got).To(Equal([]string{
		"review||0|0|",
		"file|a.go|0|0|",
		"line|a.go|3|4|x",
		"passage|a.md|5|9|a passage",
		"file|a.go|0|0|\treturn nil",
	}))

	// The columns are usable on the migrated database, and the constraints
	// are in force there as on a new one.
	stored := "INSERT INTO comments (round_id, level, path, body, created, updated, old_line, old_base) VALUES (1, 'file', 'a.go', 'new', '" + at + "', '" + at + "', 7, 1)"
	_, err = db.ExecContext(t.Context(), stored)
	g.Expect(err).NotTo(HaveOccurred())
	refused := "INSERT INTO comments (round_id, level, path, body, created, updated, old_base) VALUES (1, 'file', 'a.go', 'new', '" + at + "', '" + at + "', 1)"
	_, err = db.ExecContext(t.Context(), refused)
	g.Expect(err).To(HaveOccurred())
}

func Test_migrateLeavesAnExistingProjectUnflagged(t *testing.T) {
	g := NewWithT(t)
	db := openDB(g, t)
	all, err := readMigrations(migrationFS())
	g.Expect(err).NotTo(HaveOccurred())
	before := fstest.MapFS{}
	for _, m := range all {
		if m.Name < "0005" {
			before[m.Name] = &fstest.MapFile{Data: []byte(m.SQL)}
		}
	}
	g.Expect(migrate(t.Context(), db, before, fixedClock())).To(Succeed())
	_, err = db.ExecContext(t.Context(), "INSERT INTO projects (root, name, created) VALUES ('/tmp/older', 'older', '2026-08-26T04:05:06.000Z')")
	g.Expect(err).NotTo(HaveOccurred())

	// Whether a project registered before the column existed sat inside a
	// checkout was never recorded, so it reads as never seen inside one.
	g.Expect(migrate(t.Context(), db, migrationFS(), fixedClock())).To(Succeed())
	var flag int
	g.Expect(db.QueryRowContext(t.Context(), "SELECT inside_checkout FROM projects").Scan(&flag)).To(Succeed())
	g.Expect(flag).To(BeZero())
}

// 0010 makes every existing project a working copy at its own root, and points
// each round at its review's project's copy. The ids are not consecutive, so a
// migration that numbered copies afresh would point rounds at the wrong root.
func Test_migrateMovesEachProjectIntoAWorkingCopy(t *testing.T) {
	g := NewWithT(t)
	db := openDB(g, t)
	all, err := readMigrations(migrationFS())
	g.Expect(err).NotTo(HaveOccurred())
	before := fstest.MapFS{}
	for _, m := range all {
		if m.Name < "0010" {
			before[m.Name] = &fstest.MapFile{Data: []byte(m.SQL)}
		}
	}
	g.Expect(migrate(t.Context(), db, before, fixedClock())).To(Succeed())
	at := "2026-08-26T04:05:06.000Z"
	rows := []string{
		"INSERT INTO projects (id, root, name, created) VALUES (3, '/tmp/harbor', 'harbor', '" + at + "')",
		"INSERT INTO projects (id, root, name, created) VALUES (8, '/tmp/harbor-retry', 'harbor', '" + at + "')",
		"INSERT INTO reviews (id, project_id, agent, title, state, created, updated) VALUES (1, 8, 'a', 't', 'open', '" + at + "', '" + at + "')",
		"INSERT INTO reviews (id, project_id, agent, title, state, created, updated) VALUES (2, 3, 'a', 't', 'open', '" + at + "', '" + at + "')",
		"INSERT INTO rounds (id, review_id, number, note, base_commit, created) VALUES (1, 1, 1, 'n', '', '" + at + "')",
		"INSERT INTO rounds (id, review_id, number, note, base_commit, created) VALUES (2, 1, 2, 'n', '', '" + at + "')",
		"INSERT INTO rounds (id, review_id, number, note, base_commit, created) VALUES (3, 2, 1, 'n', '', '" + at + "')",
	}
	for _, q := range rows {
		_, err = db.ExecContext(t.Context(), q)
		g.Expect(err).NotTo(HaveOccurred(), q)
	}
	g.Expect(migrate(t.Context(), db, migrationFS(), fixedClock())).To(Succeed())

	query := `SELECT rd.id, c.root, p.root, p.repository IS NULL, c.main
		FROM rounds rd
		JOIN working_copies c ON c.id = rd.working_copy_id
		JOIN reviews r ON r.id = rd.review_id
		JOIN projects p ON p.id = r.project_id
		ORDER BY rd.id`
	found, err := db.QueryContext(t.Context(), query)
	g.Expect(err).NotTo(HaveOccurred())
	defer func() { _ = found.Close() }()
	var got []string
	for found.Next() {
		var (
			id                int64
			copyRoot, project string
			noRepo, main      bool
		)
		g.Expect(found.Scan(&id, &copyRoot, &project, &noRepo, &main)).To(Succeed())
		g.Expect(copyRoot).To(Equal(project), "round %d", id)
		g.Expect(noRepo).To(BeTrue(), "a repository needs git, which the migration cannot run")
		g.Expect(main).To(BeFalse(), "whether a copy is a main checkout needs git too")
		got = append(got, copyRoot)
	}
	g.Expect(found.Err()).NotTo(HaveOccurred())
	g.Expect(got).To(Equal([]string{"/tmp/harbor-retry", "/tmp/harbor-retry", "/tmp/harbor"}))
}

func Test_migrateRefusesAChangedFile(t *testing.T) {
	g := NewWithT(t)
	db := openDB(g, t)
	before := fstest.MapFS{
		"0001_widgets.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE widgets (id INTEGER PRIMARY KEY)"),
		},
	}
	g.Expect(migrate(t.Context(), db, before, fixedClock())).To(Succeed())

	after := fstest.MapFS{
		"0001_widgets.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE widgets (id INTEGER PRIMARY KEY, name TEXT)"),
		},
	}
	err := migrate(t.Context(), db, after, fixedClock())
	g.Expect(err).To(HaveOccurred())
	g.Expect(err.Error()).To(ContainSubstring("0001_widgets.sql"))
	g.Expect(err.Error()).To(ContainSubstring("changed after it ran"))
}

func Test_migrateRefusesADowngrade(t *testing.T) {
	g := NewWithT(t)
	db := openDB(g, t)
	newer := fstest.MapFS{
		"0001_widgets.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE widgets (id INTEGER PRIMARY KEY)"),
		},
		"0002_gadgets.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE gadgets (id INTEGER PRIMARY KEY)"),
		},
	}
	g.Expect(migrate(t.Context(), db, newer, fixedClock())).To(Succeed())

	// An older binary carries only the first file, so it is about to run
	// against a schema it does not know.
	older := fstest.MapFS{
		"0001_widgets.sql": newer["0001_widgets.sql"],
	}
	err := migrate(t.Context(), db, older, fixedClock())
	g.Expect(err).To(HaveOccurred())
	g.Expect(err.Error()).To(ContainSubstring("0002_gadgets.sql"))
	g.Expect(err.Error()).To(ContainSubstring("newer eyeball"))
}

func Test_migrateSkipsWhatIsNotSQL(t *testing.T) {
	g := NewWithT(t)
	// The embedded directory carries a README, which must not be handed to the
	// database as a statement.
	carried, err := readMigrations(migrationFS())
	g.Expect(err).NotTo(HaveOccurred())
	for _, m := range carried {
		g.Expect(m.Name).To(HaveSuffix(".sql"))
	}

	db := openDB(g, t)
	g.Expect(migrate(t.Context(), db, migrationFS(), fixedClock())).To(Succeed())
}

// fixedClock returns a clock that does not move, so a recorded timestamp is
// something a test can assert rather than approximate.
func fixedClock() func() time.Time {
	at := time.Date(2026, 8, 26, 4, 5, 6, 700_000_000, time.UTC)
	return func() time.Time { return at }
}

// openDB opens a database with no migrations applied, for a test that drives
// the runner directly. It is a file rather than :memory: because the pragmas
// are most of what Open delivers and an in-memory database refuses WAL.
func openDB(g *WithT, t *testing.T) *sql.DB {
	g.THelper()
	db, err := sql.Open("sqlite", dsn(filepath.Join(t.TempDir(), "eyeball.db")))
	g.Expect(err).NotTo(HaveOccurred())
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	g.Expect(db.PingContext(t.Context())).To(Succeed())
	return db
}
