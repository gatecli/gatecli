package storage

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"time"

	errorpkg "github.com/gatecli/gatecli/gerror"
	messagepkg "github.com/gatecli/gatecli/message"
	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS messages (
    id TEXT PRIMARY KEY,
    datetime TEXT NOT NULL,
    content TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS chats (
    user TEXT NOT NULL,
    message TEXT NOT NULL,
    PRIMARY KEY (user, message),
    FOREIGN KEY (message) REFERENCES messages(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_chats_user_datetime
ON chats(user, message);

CREATE TABLE IF NOT EXISTS media (
    id TEXT PRIMARY KEY,
    datetime TEXT NOT NULL,
    metadata TEXT NOT NULL,
    downloaded INTEGER NOT NULL DEFAULT 0,
    file_path TEXT NOT NULL DEFAULT ''
);
`

type Storage struct {
	db       *sql.DB
	dataRoot string
	now      func() time.Time
}

func Open(databasePath, dataRoot string) (*Storage, error) {
	if err := os.MkdirAll(filepath.Dir(databasePath), 0o755); err != nil {
		return nil, errorpkg.E(errorpkg.CodeIO, "storage.Open", "create database directory", err)
	}
	if err := os.MkdirAll(dataRoot, 0o755); err != nil {
		return nil, errorpkg.E(errorpkg.CodeIO, "storage.Open", "create data directory", err)
	}

	db, err := sql.Open("sqlite3", databasePath)
	if err != nil {
		return nil, errorpkg.E(errorpkg.CodeStorage, "storage.Open", "open sqlite database", err)
	}

	storage := &Storage{db: db, dataRoot: dataRoot, now: time.Now}
	if err := storage.init(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return storage, nil
}

func (s *Storage) init() error {
	if _, err := s.db.Exec(schemaSQL); err != nil {
		return errorpkg.E(errorpkg.CodeStorage, "storage.init", "initialize schema", err)
	}
	_, _ = s.db.Exec(`PRAGMA foreign_keys = ON;`)
	return nil
}

func (s *Storage) DB() *sql.DB {
	return s.db
}

func (s *Storage) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Storage) SetNowFunc(now func() time.Time) {
	if now == nil {
		s.now = time.Now
		return
	}
	s.now = now
}

func (s *Storage) StoreMessage(ctx context.Context, user string, items []messagepkg.MessageItem) (StoredMessage, error) {
	if strings.TrimSpace(user) == "" {
		return StoredMessage{}, errorpkg.E(errorpkg.CodeInvalidArgument, "storage.StoreMessage", "user is required", nil)
	}

	msgID := uuid.NewString()
	ts := s.now().UTC()
	content, err := messagepkg.MarshalMessageJSON(items)
	if err != nil {
		return StoredMessage{}, errorpkg.E(errorpkg.CodeParse, "storage.StoreMessage", "encode message JSON", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return StoredMessage{}, errorpkg.E(errorpkg.CodeStorage, "storage.StoreMessage", "begin transaction", err)
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO messages(id, datetime, content) VALUES(?, ?, ?)`,
		msgID,
		ts.Format(time.RFC3339Nano),
		string(content),
	); err != nil {
		return StoredMessage{}, errorpkg.E(errorpkg.CodeStorage, "storage.StoreMessage", "insert message", err)
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO chats(user, message) VALUES(?, ?)`,
		user,
		msgID,
	); err != nil {
		return StoredMessage{}, errorpkg.E(errorpkg.CodeStorage, "storage.StoreMessage", "insert chat mapping", err)
	}

	if err := tx.Commit(); err != nil {
		return StoredMessage{}, errorpkg.E(errorpkg.CodeStorage, "storage.StoreMessage", "commit transaction", err)
	}
	tx = nil

	return StoredMessage{ID: msgID, DateTime: ts, User: user, Items: messagepkg.CloneItems(items)}, nil
}

func (s *Storage) GetMessageByID(ctx context.Context, id string) (StoredMessage, error) {
	const query = `
SELECT m.id, m.datetime, c.user, m.content
FROM messages m
JOIN chats c ON c.message = m.id
WHERE m.id = ?
LIMIT 1`
	return s.queryOneMessage(ctx, query, id)
}

func (s *Storage) GetMessagesByUser(ctx context.Context, user string, limit int) ([]StoredMessage, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT m.id, m.datetime, c.user, m.content
FROM chats c
JOIN messages m ON m.id = c.message
WHERE c.user = ?
ORDER BY m.datetime DESC
LIMIT ?`, user, limit)
	if err != nil {
		return nil, errorpkg.E(errorpkg.CodeStorage, "storage.GetMessagesByUser", "query messages by user", err)
	}
	defer rows.Close()
	return scanMessages(rows)
}

func (s *Storage) ListMessages(ctx context.Context, user string, limit int) ([]StoredMessage, error) {
	if limit <= 0 {
		limit = 100
	}
	query := `
SELECT m.id, m.datetime, c.user, m.content
FROM chats c
JOIN messages m ON m.id = c.message`
	args := []any{}
	if user != "" {
		query += ` WHERE c.user = ?`
		args = append(args, user)
	}
	query += ` ORDER BY m.datetime DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errorpkg.E(errorpkg.CodeStorage, "storage.ListMessages", "query messages", err)
	}
	defer rows.Close()
	return scanMessages(rows)
}

func (s *Storage) CreateMedia(ctx context.Context, metadata any) (StoredMedia, error) {
	mediaID := uuid.NewString()
	ts := s.now().UTC()
	payload, err := normalizeMetadata(metadata)
	if err != nil {
		return StoredMedia{}, err
	}

	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO media(id, datetime, metadata, downloaded, file_path) VALUES(?, ?, ?, 0, '')`,
		mediaID,
		ts.Format(time.RFC3339Nano),
		string(payload),
	); err != nil {
		return StoredMedia{}, errorpkg.E(errorpkg.CodeStorage, "storage.CreateMedia", "insert media", err)
	}

	return StoredMedia{ID: mediaID, DateTime: ts, Metadata: payload, Downloaded: false}, nil
}

func (s *Storage) GetMediaByID(ctx context.Context, id string) (StoredMedia, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, datetime, metadata, downloaded, file_path FROM media WHERE id = ?`, id)
	return scanMedia(row)
}

func (s *Storage) MarkMediaDownloaded(ctx context.Context, id string, filePath string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE media SET downloaded = 1, file_path = ? WHERE id = ?`,
		filePath,
		id,
	)
	if err != nil {
		return errorpkg.E(errorpkg.CodeStorage, "storage.MarkMediaDownloaded", "update media download state", err)
	}
	return nil
}

func (s *Storage) MediaFilePath(id string) string {
	clean := strings.ReplaceAll(id, "-", "")
	if len(clean) < 4 {
		return filepath.Join(s.dataRoot, clean)
	}
	return filepath.Join(s.dataRoot, clean[:2], clean[2:4], id)
}

func (s *Storage) PrepareMediaFilePath(id string) (string, error) {
	path := s.MediaFilePath(id)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", errorpkg.E(errorpkg.CodeIO, "storage.PrepareMediaFilePath", "create media directory", err)
	}
	return path, nil
}

func (s *Storage) ExpireMedia(ctx context.Context, ttl time.Duration) error {
	if ttl <= 0 {
		return nil
	}
	deadline := s.now().UTC().Add(-ttl)
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, datetime, metadata, downloaded, file_path FROM media WHERE downloaded = 1 AND datetime < ?`,
		deadline.Format(time.RFC3339Nano),
	)
	if err != nil {
		return errorpkg.E(errorpkg.CodeStorage, "storage.ExpireMedia", "query expired media", err)
	}

	items := make([]StoredMedia, 0)
	for rows.Next() {
		item, err := scanMedia(rows)
		if err != nil {
			_ = rows.Close()
			return err
		}
		items = append(items, item)
	}
	if err := rows.Close(); err != nil {
		return errorpkg.E(errorpkg.CodeStorage, "storage.ExpireMedia", "close expired media rows", err)
	}
	if err := rows.Err(); err != nil {
		return errorpkg.E(errorpkg.CodeStorage, "storage.ExpireMedia", "iterate expired media rows", err)
	}

	for _, item := range items {
		if item.FilePath != "" {
			_ = os.Remove(item.FilePath)
		}
		if _, err := s.db.ExecContext(ctx, `DELETE FROM media WHERE id = ?`, item.ID); err != nil {
			return errorpkg.E(errorpkg.CodeStorage, "storage.ExpireMedia", "delete expired media", err)
		}
	}
	return nil
}

func (s *Storage) queryOneMessage(ctx context.Context, query string, args ...any) (StoredMessage, error) {
	row := s.db.QueryRowContext(ctx, query, args...)
	var id, dt, user, raw string
	if err := row.Scan(&id, &dt, &user, &raw); err != nil {
		return StoredMessage{}, errorpkg.E(errorpkg.CodeStorage, "storage.queryOneMessage", "scan message row", err)
	}
	items, err := messagepkg.ParseMessageJSON(raw)
	if err != nil {
		return StoredMessage{}, errorpkg.E(errorpkg.CodeParse, "storage.queryOneMessage", "parse stored message", err)
	}
	parsedTime, err := time.Parse(time.RFC3339Nano, dt)
	if err != nil {
		return StoredMessage{}, errorpkg.E(errorpkg.CodeParse, "storage.queryOneMessage", "parse stored message time", err)
	}
	return StoredMessage{ID: id, DateTime: parsedTime, User: user, Items: items}, nil
}
