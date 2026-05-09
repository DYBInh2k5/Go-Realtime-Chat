package storage

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"go-realtime-chat/internal/chat"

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

	store := &Store{db: db}
	if err := store.init(); err != nil {
		_ = db.Close()
		return nil, err
	}

	return store, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) init() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS messages (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	room TEXT NOT NULL,
	username TEXT NOT NULL,
	content TEXT NOT NULL,
	created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_messages_room_created_at
ON messages(room, created_at DESC);
`)
	return err
}

func (s *Store) SaveMessage(ctx context.Context, msg chat.Message) (chat.Message, error) {
	if msg.Room == "" || msg.Username == "" || msg.Content == "" {
		return chat.Message{}, errors.New("room, username, and content are required")
	}
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now().UTC()
	}

	res, err := s.db.ExecContext(
		ctx,
		`INSERT INTO messages (room, username, content, created_at) VALUES (?, ?, ?, ?)`,
		msg.Room,
		msg.Username,
		msg.Content,
		msg.CreatedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return chat.Message{}, err
	}

	msg.ID, err = res.LastInsertId()
	if err != nil {
		return chat.Message{}, err
	}

	return msg, nil
}

func (s *Store) RecentMessages(ctx context.Context, room string, limit int) ([]chat.Message, error) {
	if limit <= 0 {
		limit = 20
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT id, room, username, content, created_at
FROM (
	SELECT id, room, username, content, created_at
	FROM messages
	WHERE room = ?
	ORDER BY created_at DESC, id DESC
	LIMIT ?
)
ORDER BY created_at ASC, id ASC
`, room, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := make([]chat.Message, 0)
	for rows.Next() {
		var msg chat.Message
		var createdAt string
		if err := rows.Scan(&msg.ID, &msg.Room, &msg.Username, &msg.Content, &createdAt); err != nil {
			return nil, err
		}
		msg.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, rows.Err()
}
