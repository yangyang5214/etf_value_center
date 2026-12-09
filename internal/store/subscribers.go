package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/beer/etf_value_center/internal/models"
)

type Subscriber struct {
	Email             string
	Verified          bool
	UnsubscribeToken  string
	CreatedAt         time.Time
	VerifiedAt        *time.Time
	LastSentAt        *time.Time
}

func (s *Store) migrateSubscribers() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS email_subscribers (
  email TEXT PRIMARY KEY,
  verified INTEGER NOT NULL DEFAULT 0,
  verify_token TEXT,
  verify_expires_at TEXT,
  unsubscribe_token TEXT NOT NULL,
  created_at TEXT NOT NULL,
  verified_at TEXT,
  last_sent_at TEXT,
  last_request_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_email_subscribers_verified ON email_subscribers(verified);
CREATE INDEX IF NOT EXISTS idx_email_subscribers_verify_token ON email_subscribers(verify_token);
`)
	return err
}

func (s *Store) ListPEExtremeLow(ctx context.Context, maxPercentile float64) ([]models.IndexValuation, error) {
	query := `SELECT ` + valuationSelectCols + ` FROM index_valuations WHERE pe_percentile <= ? ORDER BY pe_percentile ASC, name ASC`
	rows, err := s.db.QueryContext(ctx, query, maxPercentile)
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

// UpsertPendingSubscriber 创建或更新待验证订阅；返回是否允许发送验证邮件（冷却 2 分钟）。
func (s *Store) UpsertPendingSubscriber(ctx context.Context, email, verifyToken, unsubToken string, expires, now time.Time) (allowed bool, err error) {
	email = normalizeEmail(email)
	if email == "" {
		return false, fmt.Errorf("invalid email")
	}

	var verified int
	var lastReq sql.NullString
	err = s.db.QueryRowContext(ctx, `SELECT verified, last_request_at FROM email_subscribers WHERE email = ?`, email).Scan(&verified, &lastReq)
	if err == nil && verified == 1 {
		return false, errAlreadyVerified
	}
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}

	if lastReq.Valid && lastReq.String != "" {
		ts, parseErr := time.Parse(time.RFC3339, lastReq.String)
		if parseErr == nil && now.Sub(ts) < 2*time.Minute {
			return false, errRateLimited
		}
	}

	if err == sql.ErrNoRows {
		_, err = s.db.ExecContext(ctx, `
INSERT INTO email_subscribers (email, verified, verify_token, verify_expires_at, unsubscribe_token, created_at, last_request_at)
VALUES (?, 0, ?, ?, ?, ?, ?)`,
			email, verifyToken, expires.UTC().Format(time.RFC3339), unsubToken, now.UTC().Format(time.RFC3339), now.UTC().Format(time.RFC3339))
		return true, err
	}

	_, err = s.db.ExecContext(ctx, `
UPDATE email_subscribers SET verified = 0, verify_token = ?, verify_expires_at = ?, last_request_at = ? WHERE email = ?`,
		verifyToken, expires.UTC().Format(time.RFC3339), now.UTC().Format(time.RFC3339), email)
	return true, err
}

func (s *Store) VerifySubscriberByToken(ctx context.Context, token string, now time.Time) (email string, err error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", errInvalidToken
	}
	var addr string
	var expires sql.NullString
	err = s.db.QueryRowContext(ctx, `SELECT email, verify_expires_at FROM email_subscribers WHERE verify_token = ?`, token).Scan(&addr, &expires)
	if err == sql.ErrNoRows {
		return "", errInvalidToken
	}
	if err != nil {
		return "", err
	}
	if expires.Valid && expires.String != "" {
		ts, parseErr := time.Parse(time.RFC3339, expires.String)
		if parseErr == nil && now.After(ts) {
			return "", errTokenExpired
		}
	}
	_, err = s.db.ExecContext(ctx, `
UPDATE email_subscribers SET verified = 1, verified_at = ?, verify_token = NULL, verify_expires_at = NULL WHERE email = ?`,
		now.UTC().Format(time.RFC3339), addr)
	return addr, err
}

type SubscriberLookup struct {
	Status     string // none, pending, verified
	VerifiedAt *time.Time
}

func (s *Store) GetSubscriberByEmail(ctx context.Context, email string) (SubscriberLookup, error) {
	email = normalizeEmail(email)
	if email == "" {
		return SubscriberLookup{Status: "none"}, nil
	}
	var verified int
	var verifiedAt sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT verified, verified_at FROM email_subscribers WHERE email = ?`, email).Scan(&verified, &verifiedAt)
	if err == sql.ErrNoRows {
		return SubscriberLookup{Status: "none"}, nil
	}
	if err != nil {
		return SubscriberLookup{}, err
	}
	if verified == 1 {
		out := SubscriberLookup{Status: "verified"}
		if verifiedAt.Valid && verifiedAt.String != "" {
			ts, parseErr := time.Parse(time.RFC3339, verifiedAt.String)
			if parseErr == nil {
				out.VerifiedAt = &ts
			}
		}
		return out, nil
	}
	return SubscriberLookup{Status: "pending"}, nil
}

func (s *Store) UnsubscribeTokenForVerifiedEmail(ctx context.Context, email string) (string, error) {
	email = normalizeEmail(email)
	if email == "" {
		return "", fmt.Errorf("invalid email")
	}
	var verified int
	var token string
	err := s.db.QueryRowContext(ctx, `SELECT verified, unsubscribe_token FROM email_subscribers WHERE email = ?`, email).Scan(&verified, &token)
	if err == sql.ErrNoRows {
		return "", errInvalidToken
	}
	if err != nil {
		return "", err
	}
	if verified != 1 || strings.TrimSpace(token) == "" {
		return "", errInvalidToken
	}
	return token, nil
}

func (s *Store) SubscriberEmailRequestAllowed(ctx context.Context, email string, now time.Time) (bool, error) {
	email = normalizeEmail(email)
	if email == "" {
		return false, fmt.Errorf("invalid email")
	}
	var lastReq sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT last_request_at FROM email_subscribers WHERE email = ?`, email).Scan(&lastReq)
	if err == sql.ErrNoRows {
		return false, errInvalidToken
	}
	if err != nil {
		return false, err
	}
	if lastReq.Valid && lastReq.String != "" {
		ts, parseErr := time.Parse(time.RFC3339, lastReq.String)
		if parseErr == nil && now.Sub(ts) < 2*time.Minute {
			return false, errRateLimited
		}
	}
	return true, nil
}

func (s *Store) TouchSubscriberEmailRequest(ctx context.Context, email string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE email_subscribers SET last_request_at = ? WHERE email = ?`,
		now.UTC().Format(time.RFC3339), normalizeEmail(email))
	return err
}

func (s *Store) UnsubscribeByToken(ctx context.Context, token string) (bool, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return false, nil
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM email_subscribers WHERE unsubscribe_token = ?`, token)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *Store) ListVerifiedSubscribers(ctx context.Context) ([]Subscriber, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT email, verified, unsubscribe_token, created_at, verified_at, last_sent_at
FROM email_subscribers WHERE verified = 1 ORDER BY email ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Subscriber
	for rows.Next() {
		var sub Subscriber
		var verified int
		var created, verifiedAt, lastSent sql.NullString
		if err := rows.Scan(&sub.Email, &verified, &sub.UnsubscribeToken, &created, &verifiedAt, &lastSent); err != nil {
			return nil, err
		}
		sub.Verified = verified == 1
		if created.Valid {
			sub.CreatedAt, _ = time.Parse(time.RFC3339, created.String)
		}
		if verifiedAt.Valid && verifiedAt.String != "" {
			ts, _ := time.Parse(time.RFC3339, verifiedAt.String)
			sub.VerifiedAt = &ts
		}
		if lastSent.Valid && lastSent.String != "" {
			ts, _ := time.Parse(time.RFC3339, lastSent.String)
			sub.LastSentAt = &ts
		}
		out = append(out, sub)
	}
	return out, rows.Err()
}

func (s *Store) TouchSubscriberSent(ctx context.Context, email string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE email_subscribers SET last_sent_at = ? WHERE email = ?`,
		time.Now().UTC().Format(time.RFC3339), normalizeEmail(email))
	return err
}

func normalizeEmail(email string) string {
	return strings.TrimSpace(strings.ToLower(email))
}

type subscribeError string

func (e subscribeError) Error() string { return string(e) }

var (
	errAlreadyVerified = subscribeError("email already verified")
	errRateLimited     = subscribeError("verification email sent recently; try again later")
	errInvalidToken    = subscribeError("invalid verification token")
	errTokenExpired    = subscribeError("verification token expired")
)

func IsAlreadyVerified(err error) bool { return err == errAlreadyVerified }
func IsRateLimited(err error) bool     { return err == errRateLimited }
func IsInvalidToken(err error) bool    { return err == errInvalidToken }
func IsTokenExpired(err error) bool    { return err == errTokenExpired }
