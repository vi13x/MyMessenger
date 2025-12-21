package repository

import (
	"MyMessenger/auth/internal/models"
	"database/sql"
	"time"
)

type ChatRepository struct {
	db *sql.DB
}

func NewChatRepository(db *sql.DB) *ChatRepository {
	return &ChatRepository{db: db}
}

func (r *ChatRepository) CreateChat(name string, chatType string) (*models.Chat, error) {
	chat := &models.Chat{
		Name:      name,
		Type:      chatType,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := r.db.QueryRow(
		"INSERT INTO chats (name, type, created_at, updated_at) VALUES ($1, $2, $3, $4) RETURNING id",
		chat.Name, chat.Type, chat.CreatedAt, chat.UpdatedAt,
	).Scan(&chat.ID)

	return chat, err
}

func (r *ChatRepository) GetChatByID(chatID int) (*models.Chat, error) {
	chat := &models.Chat{}
	err := r.db.QueryRow(
		"SELECT id, name, type, created_at, updated_at FROM chats WHERE id = $1",
		chatID,
	).Scan(&chat.ID, &chat.Name, &chat.Type, &chat.CreatedAt, &chat.UpdatedAt)

	return chat, err
}

func (r *ChatRepository) GetUserChats(userID int) ([]models.Chat, error) {
	rows, err := r.db.Query(
		`SELECT DISTINCT c.id, c.name, c.type, c.created_at, c.updated_at 
		 FROM chats c
		 INNER JOIN chat_members cm ON c.id = cm.chat_id
		 WHERE cm.user_id = $1
		 ORDER BY c.updated_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chats []models.Chat
	for rows.Next() {
		var chat models.Chat
		if err := rows.Scan(&chat.ID, &chat.Name, &chat.Type, &chat.CreatedAt, &chat.UpdatedAt); err != nil {
			return nil, err
		}
		chats = append(chats, chat)
	}

	return chats, rows.Err()
}

func (r *ChatRepository) AddMember(chatID, userID int, role string) error {
	_, err := r.db.Exec(
		"INSERT INTO chat_members (chat_id, user_id, role, joined_at) VALUES ($1, $2, $3, $4) ON CONFLICT (chat_id, user_id) DO NOTHING",
		chatID, userID, role, time.Now(),
	)
	return err
}

func (r *ChatRepository) RemoveMember(chatID, userID int) error {
	_, err := r.db.Exec(
		"DELETE FROM chat_members WHERE chat_id = $1 AND user_id = $2",
		chatID, userID,
	)
	return err
}

func (r *ChatRepository) GetChatMembers(chatID int) ([]models.User, error) {
	rows, err := r.db.Query(
		`SELECT u.id, u.username, u.password_hash 
		 FROM users u
		 INNER JOIN chat_members cm ON u.id = cm.user_id
		 WHERE cm.chat_id = $1`,
		chatID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Username, &user.PasswordHash); err != nil {
			return nil, err
		}
		user.PasswordHash = "" // Don't expose password hash
		members = append(members, user)
	}

	return members, rows.Err()
}

func (r *ChatRepository) IsMember(chatID, userID int) (bool, error) {
	var count int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM chat_members WHERE chat_id = $1 AND user_id = $2",
		chatID, userID,
	).Scan(&count)

	return count > 0, err
}

func (r *ChatRepository) FindPrivateChat(userID1, userID2 int) (*models.Chat, error) {
	chat := &models.Chat{}
	err := r.db.QueryRow(
		`SELECT DISTINCT c.id, c.name, c.type, c.created_at, c.updated_at
		 FROM chats c
		 INNER JOIN chat_members cm1 ON c.id = cm1.chat_id AND cm1.user_id = $1
		 INNER JOIN chat_members cm2 ON c.id = cm2.chat_id AND cm2.user_id = $2
		 WHERE c.type = 'private'
		 LIMIT 1`,
		userID1, userID2,
	).Scan(&chat.ID, &chat.Name, &chat.Type, &chat.CreatedAt, &chat.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return chat, err
}

func (r *ChatRepository) UpdateChatTimestamp(chatID int) error {
	_, err := r.db.Exec(
		"UPDATE chats SET updated_at = $1 WHERE id = $2",
		time.Now(), chatID,
	)
	return err
}

func (r *ChatRepository) SearchUsers(query string, excludeUserID int) ([]models.User, error) {
	rows, err := r.db.Query(
		`SELECT id, username, password_hash 
		 FROM users 
		 WHERE username ILIKE $1 AND id != $2
		 LIMIT 20`,
		"%"+query+"%", excludeUserID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Username, &user.PasswordHash); err != nil {
			return nil, err
		}
		user.PasswordHash = ""
		users = append(users, user)
	}

	return users, rows.Err()
}

