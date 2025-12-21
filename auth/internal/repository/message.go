package repository

import (
	"MyMessenger/auth/internal/models"
	"database/sql"
	"time"
)

type MessageRepository struct {
	db *sql.DB
}

func NewMessageRepository(db *sql.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) CreateMessage(chatID, userID int, content string) (*models.Message, error) {
	message := &models.Message{
		ChatID:    chatID,
		UserID:    userID,
		Content:   content,
		CreatedAt: time.Now(),
		IsDeleted: false,
	}

	err := r.db.QueryRow(
		`INSERT INTO messages (chat_id, user_id, content, created_at, is_deleted) 
		 VALUES ($1, $2, $3, $4, $5) 
		 RETURNING id`,
		message.ChatID, message.UserID, message.Content, message.CreatedAt, message.IsDeleted,
	).Scan(&message.ID)

	if err != nil {
		return nil, err
	}

	// Get username
	r.db.QueryRow("SELECT username FROM users WHERE id = $1", userID).Scan(&message.Username)

	return message, nil
}

func (r *MessageRepository) GetChatMessages(chatID int, limit, offset int) ([]models.Message, error) {
	rows, err := r.db.Query(
		`SELECT m.id, m.chat_id, m.user_id, u.username, m.content, m.created_at, m.edited_at, m.is_deleted
		 FROM messages m
		 INNER JOIN users u ON m.user_id = u.id
		 WHERE m.chat_id = $1 AND m.is_deleted = false
		 ORDER BY m.created_at DESC
		 LIMIT $2 OFFSET $3`,
		chatID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []models.Message
	for rows.Next() {
		var msg models.Message
		var editedAt sql.NullTime
		if err := rows.Scan(&msg.ID, &msg.ChatID, &msg.UserID, &msg.Username, &msg.Content, 
			&msg.CreatedAt, &editedAt, &msg.IsDeleted); err != nil {
			return nil, err
		}
		if editedAt.Valid {
			msg.EditedAt = &editedAt.Time
		}
		messages = append(messages, msg)
	}

	// Reverse to get chronological order
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, rows.Err()
}

func (r *MessageRepository) GetMessageByID(messageID int) (*models.Message, error) {
	msg := &models.Message{}
	var editedAt sql.NullTime

	err := r.db.QueryRow(
		`SELECT m.id, m.chat_id, m.user_id, u.username, m.content, m.created_at, m.edited_at, m.is_deleted
		 FROM messages m
		 INNER JOIN users u ON m.user_id = u.id
		 WHERE m.id = $1`,
		messageID,
	).Scan(&msg.ID, &msg.ChatID, &msg.UserID, &msg.Username, &msg.Content, 
		&msg.CreatedAt, &editedAt, &msg.IsDeleted)

	if err != nil {
		return nil, err
	}

	if editedAt.Valid {
		msg.EditedAt = &editedAt.Time
	}

	return msg, nil
}

func (r *MessageRepository) UpdateMessage(messageID int, content string) error {
	now := time.Now()
	_, err := r.db.Exec(
		"UPDATE messages SET content = $1, edited_at = $2 WHERE id = $3",
		content, now, messageID,
	)
	return err
}

func (r *MessageRepository) DeleteMessage(messageID int) error {
	_, err := r.db.Exec(
		"UPDATE messages SET is_deleted = true WHERE id = $1",
		messageID,
	)
	return err
}

func (r *MessageRepository) GetLastMessage(chatID int) (*models.Message, error) {
	msg := &models.Message{}
	var editedAt sql.NullTime

	err := r.db.QueryRow(
		`SELECT m.id, m.chat_id, m.user_id, u.username, m.content, m.created_at, m.edited_at, m.is_deleted
		 FROM messages m
		 INNER JOIN users u ON m.user_id = u.id
		 WHERE m.chat_id = $1 AND m.is_deleted = false
		 ORDER BY m.created_at DESC
		 LIMIT 1`,
		chatID,
	).Scan(&msg.ID, &msg.ChatID, &msg.UserID, &msg.Username, &msg.Content, 
		&msg.CreatedAt, &editedAt, &msg.IsDeleted)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	if editedAt.Valid {
		msg.EditedAt = &editedAt.Time
	}

	return msg, nil
}

func (r *MessageRepository) GetUnreadCount(chatID, userID int, lastReadTime time.Time) (int, error) {
	var count int
	err := r.db.QueryRow(
		`SELECT COUNT(*) 
		 FROM messages m
		 WHERE m.chat_id = $1 
		 AND m.user_id != $2 
		 AND m.created_at > $3 
		 AND m.is_deleted = false`,
		chatID, userID, lastReadTime,
	).Scan(&count)

	return count, err
}

