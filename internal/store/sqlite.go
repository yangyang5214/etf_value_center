package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/beer/etf_value_center/internal/models"
	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS sync_runs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  started_at TEXT NOT NULL,
  finished_at TEXT,
  status TEXT NOT NULL,
  count INTEGER NOT NULL DEFAULT 0,
  message TEXT
);

CREATE TABLE IF NOT EXISTS index_valuations (
  index_code TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  ttype TEXT NOT NULL,
  pe REAL NOT NULL,
  pb REAL NOT NULL,
  pe_percentile REAL NOT NULL,
  pb_percentile REAL NOT NULL,
  roe REAL NOT NULL,
  yeild REAL NOT NULL,
  bond_yeild REAL NOT NULL,
  eva_type TEXT NOT NULL,
  eva_type_int INTEGER NOT NULL,
  pb_flag INTEGER NOT NULL,
  peg REAL,
  pe_over_history REAL NOT NULL,
  pb_over_history REAL NOT NULL,
  data_date TEXT NOT NULL,
  source_url TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_index_valuations_eva ON index_valuations(eva_type);
CREATE INDEX IF NOT EXISTS idx_index_valuations_ttype ON index_valuations(ttype);
`)
	if err != nil {
		return err
	}
	if err := s.ensureColumn("index_valuations", "pe_uplift_signal", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	if err := s.ensureColumn("index_valuations", "pe_prior_high", "REAL NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	return s.migrateSubscribers()
}

func (s *Store) ensureColumn(table, column, ddl string) error {
	rows, err := s.db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notNull, &dflt, &pk); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = s.db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, ddl))
	return err
}

func (s *Store) UpsertValuations(ctx context.Context, items []models.IndexValuation) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `
INSERT INTO index_valuations (
  index_code, name, ttype, pe, pb, pe_percentile, pb_percentile, roe, yeild, bond_yeild,
  eva_type, eva_type_int, pb_flag, peg, pe_over_history, pb_over_history, pe_uplift_signal, pe_prior_high, data_date, source_url, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(index_code) DO UPDATE SET
  name=excluded.name,
  ttype=excluded.ttype,
  pe=excluded.pe,
  pb=excluded.pb,
  pe_percentile=excluded.pe_percentile,
  pb_percentile=excluded.pb_percentile,
  roe=excluded.roe,
  yeild=excluded.yeild,
  bond_yeild=excluded.bond_yeild,
  eva_type=excluded.eva_type,
  eva_type_int=excluded.eva_type_int,
  pb_flag=excluded.pb_flag,
  peg=excluded.peg,
  pe_over_history=excluded.pe_over_history,
  pb_over_history=excluded.pb_over_history,
  pe_uplift_signal=excluded.pe_uplift_signal,
  pe_prior_high=excluded.pe_prior_high,
  data_date=excluded.data_date,
  source_url=excluded.source_url,
  updated_at=excluded.updated_at
`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, item := range items {
		var peg any
		if item.PEG != nil {
			peg = *item.PEG
		}
		if _, err := stmt.ExecContext(ctx,
			item.IndexCode, item.Name, item.TType, item.PE, item.PB, item.PEPercentile, item.PBPercentile,
			item.ROE, item.Yeild, item.BondYeild, item.EVAType, item.EVATypeInt, boolToInt(item.PBFlag), peg,
			item.PEOverHistory, item.PBOverHistory, boolToInt(item.PEUpliftSignal), item.PEPriorHigh, item.DataDate, item.SourceURL, item.UpdatedAt.UTC().Format(time.RFC3339),
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

const valuationSelectCols = `index_code, name, ttype, pe, pb, pe_percentile, pb_percentile, roe, yeild, bond_yeild,
  eva_type, eva_type_int, pb_flag, peg, pe_over_history, pb_over_history, pe_uplift_signal, pe_prior_high, data_date, source_url, updated_at`

func (s *Store) ListValuations(ctx context.Context, evaType, category, q string) ([]models.IndexValuation, error) {
	var clauses []string
	var args []any
	if evaType != "" {
		clauses = append(clauses, "eva_type = ?")
		args = append(args, evaType)
	}
	if category != "" {
		clauses = append(clauses, "ttype = ?")
		args = append(args, category)
	}
	if q != "" {
		clauses = append(clauses, "(name LIKE ? OR index_code LIKE ?)")
		like := "%" + q + "%"
		args = append(args, like, like)
	}
	query := `SELECT ` + valuationSelectCols + ` FROM index_valuations`
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY CASE eva_type WHEN 'low' THEN 1 WHEN 'mid' THEN 2 ELSE 3 END, pe_percentile ASC, name ASC"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.IndexValuation
	for rows.Next() {
		item, err := scanValuation(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) GetByCode(ctx context.Context, code string) (models.IndexValuation, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+valuationSelectCols+` FROM index_valuations WHERE index_code = ?`, code)
	return scanValuation(row)
}

func (s *Store) Summary(ctx context.Context) (models.Summary, error) {
	var out models.Summary
	err := s.db.QueryRowContext(ctx, `
SELECT
  COUNT(*),
  SUM(CASE WHEN eva_type='low' THEN 1 ELSE 0 END),
  SUM(CASE WHEN eva_type='mid' THEN 1 ELSE 0 END),
  SUM(CASE WHEN eva_type='high' THEN 1 ELSE 0 END),
  SUM(CASE WHEN ttype='1' THEN 1 ELSE 0 END),
  SUM(CASE WHEN ttype='2' THEN 1 ELSE 0 END),
  SUM(CASE WHEN ttype='3' THEN 1 ELSE 0 END)
FROM index_valuations`).Scan(&out.Total, &out.Low, &out.Mid, &out.High, &out.WideBase, &out.Strategy, &out.Industry)
	return out, err
}

func (s *Store) LatestUpdatedAt(ctx context.Context) (time.Time, error) {
	var ts sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT MAX(updated_at) FROM index_valuations`).Scan(&ts)
	if err != nil {
		return time.Time{}, err
	}
	if !ts.Valid || ts.String == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339, ts.String)
}

func (s *Store) StartSyncRun(ctx context.Context) (int64, error) {
	res, err := s.db.ExecContext(ctx, `INSERT INTO sync_runs (started_at, status) VALUES (?, 'running')`, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) FinishSyncRun(ctx context.Context, id int64, status string, count int, message string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE sync_runs SET finished_at = ?, status = ?, count = ?, message = ? WHERE id = ?`,
		time.Now().UTC().Format(time.RFC3339), status, count, message, id,
	)
	return err
}

// SuccessfulSyncOnLocalDay 当天（按 loc 日历）是否已有成功同步。
func (s *Store) SuccessfulSyncOnLocalDay(ctx context.Context, loc *time.Location, ref time.Time) (bool, time.Time, error) {
	ref = ref.In(loc)
	start := time.Date(ref.Year(), ref.Month(), ref.Day(), 0, 0, 0, 0, loc)
	end := start.Add(24 * time.Hour)

	var finished sql.NullString
	err := s.db.QueryRowContext(ctx, `
SELECT finished_at FROM sync_runs
WHERE status = 'success' AND finished_at IS NOT NULL
  AND finished_at >= ? AND finished_at < ?
ORDER BY finished_at DESC LIMIT 1`,
		start.UTC().Format(time.RFC3339), end.UTC().Format(time.RFC3339),
	).Scan(&finished)
	if err == sql.ErrNoRows {
		return false, time.Time{}, nil
	}
	if err != nil {
		return false, time.Time{}, err
	}
	if !finished.Valid || finished.String == "" {
		return false, time.Time{}, nil
	}
	ts, err := time.Parse(time.RFC3339, finished.String)
	if err != nil {
		return false, time.Time{}, fmt.Errorf("parse finished_at: %w", err)
	}
	return true, ts, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanValuation(row scanner) (models.IndexValuation, error) {
	var item models.IndexValuation
	var peg sql.NullFloat64
	var pbFlag int
	var uplift int
	var updatedStr string
	err := row.Scan(
		&item.IndexCode, &item.Name, &item.TType, &item.PE, &item.PB, &item.PEPercentile, &item.PBPercentile,
		&item.ROE, &item.Yeild, &item.BondYeild, &item.EVAType, &item.EVATypeInt, &pbFlag, &peg,
		&item.PEOverHistory, &item.PBOverHistory, &uplift, &item.PEPriorHigh, &item.DataDate, &item.SourceURL, &updatedStr,
	)
	if err != nil {
		return item, err
	}
	item.PBFlag = pbFlag == 1
	item.PEUpliftSignal = uplift == 1
	if peg.Valid {
		v := peg.Float64
		item.PEG = &v
	}
	item.UpdatedAt, err = time.Parse(time.RFC3339, updatedStr)
	if err != nil {
		return item, fmt.Errorf("parse updated_at: %w", err)
	}
	return item, nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

