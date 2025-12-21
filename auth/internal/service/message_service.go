package service

import (
	"MyMessenger/auth/internal/models"
	"MyMessenger/auth/internal/repository"
	"errors"
)

type MessageService struct {
	messageRepo *repository.MessageRepository
	chatRepo    *repository.ChatRepository
}

func NewMessageService(messageRepo *repository.MessageRepository, chatRepo *repository.ChatRepository) *MessageService {
	return &MessageService{
		messageRepo: messageRepo,
		chatRepo:    chatRepo,
	}
}

func (s *MessageService) SendMessage(chatID, userID int, content string) (*models.Message, error) {
	if content == "" {
		return nil, errors.New("message content cannot be empty")
	}

	// Check if user is member
	isMember, err := s.chatRepo.IsMember(chatID, userID)
	if err != nil {
		return nil, err
	}
	if !isMember {
		return nil, errors.New("access denied")
	}

	// Create message
	message, err := s.messageRepo.CreateMessage(chatID, userID, content)
	if err != nil {
		return nil, err
	}

	// Update chat timestamp
	s.chatRepo.UpdateChatTimestamp(chatID)

	return message, nil
}

func (s *MessageService) GetChatMessages(chatID, userID int, limit, offset int) ([]models.Message, error) {
	// Check if user is member
	isMember, err := s.chatRepo.IsMember(chatID, userID)
	if err != nil {
		return nil, err
	}
	if !isMember {
		return nil, errors.New("access denied")
	}

	if limit <= 0 || limit > 100 {
		limit = 50
	}

	return s.messageRepo.GetChatMessages(chatID, limit, offset)
}

func (s *MessageService) UpdateMessage(messageID, userID int, content string) error {
	if content == "" {
		return errors.New("message content cannot be empty")
	}

	// Get message
	message, err := s.messageRepo.GetMessageByID(messageID)
	if err != nil {
		return err
	}

	// Check ownership
	if message.UserID != userID {
		return errors.New("access denied")
	}

	return s.messageRepo.UpdateMessage(messageID, content)
}

func (s *MessageService) DeleteMessage(messageID, userID int) error {
	// Get message
	message, err := s.messageRepo.GetMessageByID(messageID)
	if err != nil {
		return err
	}

	// Check ownership
	if message.UserID != userID {
		return errors.New("access denied")
	}

	return s.messageRepo.DeleteMessage(messageID)
}

