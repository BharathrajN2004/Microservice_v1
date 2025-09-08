package service

import (
	"context"
	"fmt"
	"time"

	"scrapuncle/ent"
	"scrapuncle/services/chat/repository"
	groupRepo "scrapuncle/services/group/repository"
	"scrapuncle/shared/messaging"
	"scrapuncle/shared/utils"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type ChatService struct {
	messageRepo *repository.MessageRepository
	groupRepo   *groupRepo.GroupRepository
	natsClient  *messaging.NATSClient
}

type SendMessageRequest struct {
	RecipientID *string                `json:"recipient_id,omitempty" validate:"omitempty,uuid"`
	GroupID     *string                `json:"group_id,omitempty" validate:"omitempty,uuid"`
	Content     string                 `json:"content" validate:"required,min=1,max=5000"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type MessageResponse struct {
	ID          uuid.UUID              `json:"id"`
	SenderID    uuid.UUID              `json:"sender_id"`
	RecipientID *uuid.UUID             `json:"recipient_id,omitempty"`
	GroupID     *uuid.UUID             `json:"group_id,omitempty"`
	Type        string                 `json:"type"`
	Content     string                 `json:"content"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	IsRead      bool                   `json:"is_read"`
}

type GetMessagesRequest struct {
	Limit  int `json:"limit" validate:"min=1,max=100"`
	Offset int `json:"offset" validate:"min=0"`
}

func NewChatService(messageRepo *repository.MessageRepository, groupRepo *groupRepo.GroupRepository, natsClient *messaging.NATSClient) *ChatService {
	return &ChatService{
		messageRepo: messageRepo,
		groupRepo:   groupRepo,
		natsClient:  natsClient,
	}
}

func (s *ChatService) SendMessage(ctx context.Context, senderID uuid.UUID, req *SendMessageRequest) (*MessageResponse, error) {
	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Validate that either recipient_id or group_id is provided, but not both
	if (req.RecipientID == nil && req.GroupID == nil) || (req.RecipientID != nil && req.GroupID != nil) {
		return nil, fmt.Errorf("either recipient_id or group_id must be provided, but not both")
	}

	var recipientID, groupID *uuid.UUID
	var msgType string

	if req.RecipientID != nil {
		parsedRecipientID, err := uuid.Parse(*req.RecipientID)
		if err != nil {
			return nil, fmt.Errorf("invalid recipient_id: %w", err)
		}
		recipientID = &parsedRecipientID
		msgType = messaging.MessageTypeDirect
	}

	if req.GroupID != nil {
		parsedGroupID, err := uuid.Parse(*req.GroupID)
		if err != nil {
			return nil, fmt.Errorf("invalid group_id: %w", err)
		}
		groupID = &parsedGroupID
		msgType = messaging.MessageTypeGroup
	}

	// Create message in database
	message, err := s.messageRepo.CreateMessage(ctx, senderID, recipientID, groupID, msgType, req.Content, req.Metadata)
	if err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	// Publish message event to NATS for real-time delivery
	messageEvent := &messaging.MessageEvent{
		ID:        message.ID.String(),
		Type:      msgType,
		SenderID:  senderID.String(),
		Content:   req.Content,
		Metadata:  req.Metadata,
		Timestamp: message.CreatedAt,
	}

	if recipientID != nil {
		messageEvent.RecipientID = recipientID.String()
	}
	if groupID != nil {
		messageEvent.GroupID = groupID.String()
	}

	if err := s.natsClient.PublishMessage(ctx, messageEvent); err != nil {
		logrus.Errorf("Failed to publish message event: %v", err)
		// Don't fail the request if NATS publish fails, just log it
	}

	return s.toMessageResponse(message), nil
}

func (s *ChatService) GetDirectMessages(ctx context.Context, userID, recipientID uuid.UUID, req *GetMessagesRequest) ([]*MessageResponse, error) {
	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Set default values
	if req.Limit == 0 {
		req.Limit = 50
	}

	messages, err := s.messageRepo.GetDirectMessages(ctx, userID, recipientID, req.Limit, req.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get direct messages: %w", err)
	}

	return s.toMessageResponses(messages), nil
}

func (s *ChatService) GetGroupMessages(ctx context.Context, userID, groupID uuid.UUID, req *GetMessagesRequest) ([]*MessageResponse, error) {
	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Set default values
	if req.Limit == 0 {
		req.Limit = 50
	}

	// Check if user is a member of the group
	isMember, err := s.groupRepo.IsMember(ctx, userID, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to check group membership: %w", err)
	}
	if !isMember {
		return nil, fmt.Errorf("user is not a member of this group")
	}

	messages, err := s.messageRepo.GetGroupMessages(ctx, groupID, req.Limit, req.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get group messages: %w", err)
	}

	return s.toMessageResponses(messages), nil
}

func (s *ChatService) MarkAsRead(ctx context.Context, userID, messageID uuid.UUID) error {
	// Get message to verify user has permission to mark it as read
	message, err := s.messageRepo.GetMessageByID(ctx, messageID)
	if err != nil {
		return fmt.Errorf("message not found: %w", err)
	}

	// Check if user is the recipient (for direct messages) or member of group (for group messages)
	if message.RecipientID != nil && *message.RecipientID != userID {
		return fmt.Errorf("unauthorized to mark this message as read")
	}

	// For group messages, check if user is a member of the group
	if message.GroupID != nil {
		isMember, err := s.groupRepo.IsMember(ctx, userID, *message.GroupID)
		if err != nil {
			return fmt.Errorf("failed to check group membership: %w", err)
		}
		if !isMember {
			return fmt.Errorf("unauthorized to mark this message as read")
		}
	}

	return s.messageRepo.MarkAsRead(ctx, messageID, userID)
}

func (s *ChatService) DeleteMessage(ctx context.Context, userID, messageID uuid.UUID) error {
	// Get message to verify user has permission to delete it
	message, err := s.messageRepo.GetMessageByID(ctx, messageID)
	if err != nil {
		return fmt.Errorf("message not found: %w", err)
	}

	// Check if user is the sender
	if message.SenderID != userID {
		return fmt.Errorf("unauthorized to delete this message")
	}

	return s.messageRepo.DeleteMessage(ctx, messageID, userID)
}

func (s *ChatService) GetUnreadCount(ctx context.Context, userID uuid.UUID) (int, error) {
	return s.messageRepo.GetUnreadCount(ctx, userID)
}

func (s *ChatService) toMessageResponse(msg *ent.Message) *MessageResponse {
	return &MessageResponse{
		ID:          msg.ID,
		SenderID:    msg.SenderID,
		RecipientID: msg.RecipientID,
		GroupID:     msg.GroupID,
		Type:        string(msg.Type),
		Content:     msg.Content,
		Metadata:    msg.Metadata,
		CreatedAt:   msg.CreatedAt,
		IsRead:      msg.IsRead,
	}
}

func (s *ChatService) toMessageResponses(messages []*ent.Message) []*MessageResponse {
	responses := make([]*MessageResponse, len(messages))
	for i, msg := range messages {
		responses[i] = s.toMessageResponse(msg)
	}
	return responses
}