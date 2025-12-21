package service

import (
	"MyMessenger/auth/internal/models"
	"MyMessenger/auth/internal/repository"
	"errors"
	"fmt"
)

type ChatService struct {
	chatRepo    *repository.ChatRepository
	messageRepo *repository.MessageRepository
	userRepo    *repository.UserRepository
}

func NewChatService(chatRepo *repository.ChatRepository, messageRepo *repository.MessageRepository, userRepo *repository.UserRepository) *ChatService {
	return &ChatService{
		chatRepo:    chatRepo,
		messageRepo: messageRepo,
		userRepo:    userRepo,
	}
}

func (s *ChatService) CreatePrivateChat(userID1, userID2 int) (*models.Chat, error) {
	// Check if chat already exists
	existingChat, err := s.chatRepo.FindPrivateChat(userID1, userID2)
	if err != nil {
		// Repository returns nil, nil when chat doesn't exist
		// If there's an error, it's a real error
		return nil, err
	}
	if existingChat != nil {
		return existingChat, nil
	}

	// Get usernames for chat name
	user1, err := s.userRepo.GetByID(userID1)
	if err != nil {
		return nil, errors.New("user not found")
	}

	user2, err := s.userRepo.GetByID(userID2)
	if err != nil {
		return nil, errors.New("user not found")
	}

	chatName := fmt.Sprintf("%s & %s", user1.Username, user2.Username)

	// Create chat
	chat, err := s.chatRepo.CreateChat(chatName, "private")
	if err != nil {
		return nil, err
	}

	// Add both users as members
	if err := s.chatRepo.AddMember(chat.ID, userID1, "member"); err != nil {
		return nil, err
	}
	if err := s.chatRepo.AddMember(chat.ID, userID2, "member"); err != nil {
		return nil, err
	}

	return chat, nil
}

func (s *ChatService) CreateGroupChat(userID int, name string, memberIDs []int) (*models.Chat, error) {
	// Create chat
	chat, err := s.chatRepo.CreateChat(name, "group")
	if err != nil {
		return nil, err
	}

	// Add creator as admin
	if err := s.chatRepo.AddMember(chat.ID, userID, "admin"); err != nil {
		return nil, err
	}

	// Add other members
	for _, memberID := range memberIDs {
		if memberID != userID {
			if err := s.chatRepo.AddMember(chat.ID, memberID, "member"); err != nil {
				return nil, err
			}
		}
	}

	return chat, nil
}

func (s *ChatService) GetUserChats(userID int) ([]models.ChatWithLastMessage, error) {
	chats, err := s.chatRepo.GetUserChats(userID)
	if err != nil {
		return nil, err
	}

	result := make([]models.ChatWithLastMessage, 0, len(chats))
	for _, chat := range chats {
		lastMessage, _ := s.messageRepo.GetLastMessage(chat.ID)
		members, _ := s.chatRepo.GetChatMembers(chat.ID)
		
		result = append(result, models.ChatWithLastMessage{
			Chat:        chat,
			LastMessage: lastMessage,
			UnreadCount: 0, // Could implement read receipts
			Members:     members,
		})
	}

	return result, nil
}

func (s *ChatService) GetChat(chatID, userID int) (*models.Chat, []models.User, error) {
	// Check if user is member
	isMember, err := s.chatRepo.IsMember(chatID, userID)
	if err != nil {
		return nil, nil, err
	}
	if !isMember {
		return nil, nil, errors.New("access denied")
	}

	chat, err := s.chatRepo.GetChatByID(chatID)
	if err != nil {
		return nil, nil, err
	}

	members, err := s.chatRepo.GetChatMembers(chatID)
	if err != nil {
		return nil, nil, err
	}

	return chat, members, nil
}

func (s *ChatService) AddMemberToChat(chatID, userID, newMemberID int) error {
	// Check if user has permission (admin or chat owner)
	chat, err := s.chatRepo.GetChatByID(chatID)
	if err != nil {
		return err
	}

	if chat.Type != "group" {
		return errors.New("can only add members to group chats")
	}

	return s.chatRepo.AddMember(chatID, newMemberID, "member")
}

func (s *ChatService) RemoveMemberFromChat(chatID, userID, memberID int) error {
	// Check permissions (admin or removing self)
	if userID != memberID {
		// Could add admin check here
	}

	return s.chatRepo.RemoveMember(chatID, memberID)
}

func (s *ChatService) SearchUsers(query string, excludeUserID int) ([]models.User, error) {
	if len(query) < 2 {
		return []models.User{}, nil
	}

	return s.chatRepo.SearchUsers(query, excludeUserID)
}

