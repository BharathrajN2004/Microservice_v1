package grpc

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"scrapuncle/ent"
	pb "scrapuncle/generated/chat/proto/chat"
	"scrapuncle/services/chat/repository"
	"scrapuncle/shared/messaging"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ChatGRPCServer implements the gRPC server for Chat service
type ChatGRPCServer struct {
	pb.UnimplementedChatServiceServer
	messageRepo *repository.MessageRepository
	natsClient  *messaging.NATSClient
}

// NewChatGRPCServer creates a new Chat gRPC server
func NewChatGRPCServer(messageRepo *repository.MessageRepository, natsClient *messaging.NATSClient) *ChatGRPCServer {
	return &ChatGRPCServer{
		messageRepo: messageRepo,
		natsClient:  natsClient,
	}
}

// SendMessage sends a message (internal service call)
func (s *ChatGRPCServer) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageResponse, error) {
	if req.SenderId == "" || req.Content == "" {
		return &pb.SendMessageResponse{
			Error: "sender_id and content are required",
		}, nil
	}

	// Validate that either recipient_id or group_id is provided
	if req.RecipientId == "" && req.GroupId == "" {
		return &pb.SendMessageResponse{
			Error: "either recipient_id or group_id must be provided",
		}, nil
	}

	if req.RecipientId != "" && req.GroupId != "" {
		return &pb.SendMessageResponse{
			Error: "cannot specify both recipient_id and group_id",
		}, nil
	}

	// Validate UUID formats
	if _, err := uuid.Parse(req.SenderId); err != nil {
		return &pb.SendMessageResponse{
			Error: "invalid sender_id format",
		}, nil
	}

	if req.RecipientId != "" {
		if _, err := uuid.Parse(req.RecipientId); err != nil {
			return &pb.SendMessageResponse{
				Error: "invalid recipient_id format",
			}, nil
		}
	}

	if req.GroupId != "" {
		if _, err := uuid.Parse(req.GroupId); err != nil {
			return &pb.SendMessageResponse{
				Error: "invalid group_id format",
			}, nil
		}
	}

	// Convert protobuf message type to string
	msgType := "direct"
	if req.Type == pb.MessageType_MESSAGE_TYPE_GROUP {
		msgType = "group"
	}

	// Parse sender ID
	senderID, err := uuid.Parse(req.SenderId)
	if err != nil {
		return &pb.SendMessageResponse{
			Error: "invalid sender_id format",
		}, nil
	}

	// Parse recipient ID if provided
	var recipientID *uuid.UUID
	if req.RecipientId != "" {
		parsedRecipientID, err := uuid.Parse(req.RecipientId)
		if err != nil {
			return &pb.SendMessageResponse{
				Error: "invalid recipient_id format",
			}, nil
		}
		recipientID = &parsedRecipientID
	}

	// Parse group ID if provided
	var groupID *uuid.UUID
	if req.GroupId != "" {
		parsedGroupID, err := uuid.Parse(req.GroupId)
		if err != nil {
			return &pb.SendMessageResponse{
				Error: "invalid group_id format",
			}, nil
		}
		groupID = &parsedGroupID
	}

	// Convert metadata
	metadata := make(map[string]interface{})
	for k, v := range req.Metadata {
		metadata[k] = v
	}

	// Create message using repository method
	savedMessage, err := s.messageRepo.CreateMessage(ctx, senderID, recipientID, groupID, msgType, req.Content, metadata)
	if err != nil {
		return &pb.SendMessageResponse{
			Error: "failed to save message: " + err.Error(),
		}, nil
	}

	// Publish message event to NATS
	if msgType == "direct" {
		err = s.natsClient.PublishMessage(ctx, &messaging.MessageEvent{
			ID:          savedMessage.ID.String(),
			Type:        "message_sent",
			SenderID:    savedMessage.SenderID.String(),
			RecipientID: func() string {
				if savedMessage.RecipientID != nil {
					return savedMessage.RecipientID.String()
				}
				return ""
			}(),
			Content:     savedMessage.Content,
			Timestamp:   savedMessage.CreatedAt,
		})
	} else {
		err = s.natsClient.PublishGroupEvent(ctx, &messaging.GroupEvent{
			ID:        savedMessage.ID.String(),
			Type:      "group_message_sent",
			GroupID:   func() string {
				if savedMessage.GroupID != nil {
					return savedMessage.GroupID.String()
				}
				return ""
			}(),
			UserID:    savedMessage.SenderID.String(),
			Timestamp: savedMessage.CreatedAt,
		})
	}

	if err != nil {
		// Log error but don't fail the request
		fmt.Printf("Failed to publish message event: %v\n", err)
	}

	// Convert to protobuf message
	pbMessage := s.convertToProtobufMessage(savedMessage)

	return &pb.SendMessageResponse{
		Message: pbMessage,
	}, nil
}

// GetMessages retrieves messages between users or in a group
func (s *ChatGRPCServer) GetMessages(ctx context.Context, req *pb.GetMessagesRequest) (*pb.GetMessagesResponse, error) {
	if req.UserId == "" {
		return &pb.GetMessagesResponse{
			Error: "user_id is required",
		}, nil
	}

	// Validate that either recipient_id or group_id is provided
	if req.RecipientId == "" && req.GroupId == "" {
		return &pb.GetMessagesResponse{
			Error: "either recipient_id or group_id must be provided",
		}, nil
	}

	if req.RecipientId != "" && req.GroupId != "" {
		return &pb.GetMessagesResponse{
			Error: "cannot specify both recipient_id and group_id",
		}, nil
	}

	// Validate UUID formats
	if _, err := uuid.Parse(req.UserId); err != nil {
		return &pb.GetMessagesResponse{
			Error: "invalid user_id format",
		}, nil
	}

	// Parse user ID
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.GetMessagesResponse{
			Error: "invalid user_id format",
		}, nil
	}

	var messages []*ent.Message

	if req.RecipientId != "" {
		recipientID, err := uuid.Parse(req.RecipientId)
		if err != nil {
			return &pb.GetMessagesResponse{
				Error: "invalid recipient_id format",
			}, nil
		}
		// Get direct messages
		messages, err = s.messageRepo.GetDirectMessages(ctx, userID, recipientID, int(req.Limit), int(req.Offset))
	} else {
		groupID, err := uuid.Parse(req.GroupId)
		if err != nil {
			return &pb.GetMessagesResponse{
				Error: "invalid group_id format",
			}, nil
		}
		// Get group messages
		messages, err = s.messageRepo.GetGroupMessages(ctx, groupID, int(req.Limit), int(req.Offset))
	}

	if err != nil {
		return &pb.GetMessagesResponse{
			Error: "failed to get messages: " + err.Error(),
		}, nil
	}

	// Convert to protobuf messages
	pbMessages := make([]*pb.Message, len(messages))
	for i, message := range messages {
		pbMessages[i] = s.convertToProtobufMessage(message)
	}

	// Check if there are more messages
	hasMore := len(messages) == int(req.Limit)

	return &pb.GetMessagesResponse{
		Messages: pbMessages,
		HasMore:  hasMore,
	}, nil
}

// GetUnreadCount retrieves unread message count for a user
func (s *ChatGRPCServer) GetUnreadCount(ctx context.Context, req *pb.GetUnreadCountRequest) (*pb.GetUnreadCountResponse, error) {
	if req.UserId == "" {
		return &pb.GetUnreadCountResponse{
			Error: "user_id is required",
		}, nil
	}

	// Validate UUID format
	if _, err := uuid.Parse(req.UserId); err != nil {
		return &pb.GetUnreadCountResponse{
			Error: "invalid user_id format",
		}, nil
	}

	// Parse user ID
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.GetUnreadCountResponse{
			Error: "invalid user_id format",
		}, nil
	}

	// Get unread count
	count, err := s.messageRepo.GetUnreadCount(ctx, userID)
	if err != nil {
		return &pb.GetUnreadCountResponse{
			Error: "failed to get unread count: " + err.Error(),
		}, nil
	}

	return &pb.GetUnreadCountResponse{
		Count: int32(count),
	}, nil
}

// MarkAsRead marks messages as read
func (s *ChatGRPCServer) MarkAsRead(ctx context.Context, req *pb.MarkAsReadRequest) (*pb.MarkAsReadResponse, error) {
	if req.UserId == "" || len(req.MessageIds) == 0 {
		return &pb.MarkAsReadResponse{
			Error: "user_id and message_ids are required",
		}, nil
	}

	// Validate UUID formats
	if _, err := uuid.Parse(req.UserId); err != nil {
		return &pb.MarkAsReadResponse{
			Error: "invalid user_id format",
		}, nil
	}

	for _, messageID := range req.MessageIds {
		if _, err := uuid.Parse(messageID); err != nil {
			return &pb.MarkAsReadResponse{
				Error: fmt.Sprintf("invalid message_id format: %s", messageID),
			}, nil
		}
	}

	// Parse user ID
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.MarkAsReadResponse{
			Error: "invalid user_id format",
		}, nil
	}

	// Mark messages as read
	markedCount := 0
	for _, messageIDStr := range req.MessageIds {
		messageID, err := uuid.Parse(messageIDStr)
		if err != nil {
			continue // Skip invalid message IDs
		}
		err = s.messageRepo.MarkAsRead(ctx, messageID, userID)
		if err == nil {
			markedCount++
		}
	}

	return &pb.MarkAsReadResponse{
		MarkedCount: int32(markedCount),
	}, nil
}

// DeleteMessage deletes a message
func (s *ChatGRPCServer) DeleteMessage(ctx context.Context, req *pb.DeleteMessageRequest) (*pb.DeleteMessageResponse, error) {
	if req.MessageId == "" || req.UserId == "" {
		return &pb.DeleteMessageResponse{
			Error: "message_id and user_id are required",
		}, nil
	}

	// Validate UUID formats
	if _, err := uuid.Parse(req.MessageId); err != nil {
		return &pb.DeleteMessageResponse{
			Error: "invalid message_id format",
		}, nil
	}
	if _, err := uuid.Parse(req.UserId); err != nil {
		return &pb.DeleteMessageResponse{
			Error: "invalid user_id format",
		}, nil
	}

	// Parse UUIDs
	messageID, err := uuid.Parse(req.MessageId)
	if err != nil {
		return &pb.DeleteMessageResponse{
			Error: "invalid message_id format",
		}, nil
	}
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.DeleteMessageResponse{
			Error: "invalid user_id format",
		}, nil
	}

	// Delete message
	err = s.messageRepo.DeleteMessage(ctx, messageID, userID)
	if err != nil {
		return &pb.DeleteMessageResponse{
			Success: false,
			Error:   "failed to delete message: " + err.Error(),
		}, nil
	}

	return &pb.DeleteMessageResponse{
		Success: true,
	}, nil
}

// GetConversations retrieves user's recent conversations
func (s *ChatGRPCServer) GetConversations(ctx context.Context, req *pb.GetConversationsRequest) (*pb.GetConversationsResponse, error) {
	if req.UserId == "" {
		return &pb.GetConversationsResponse{
			Error: "user_id is required",
		}, nil
	}

	// Validate UUID format
	if _, err := uuid.Parse(req.UserId); err != nil {
		return &pb.GetConversationsResponse{
			Error: "invalid user_id format",
		}, nil
	}

	// This would need to be implemented in the repository
	// For now, return empty conversations
	return &pb.GetConversationsResponse{
		Conversations: []*pb.Conversation{},
	}, nil
}

// convertToProtobufMessage converts repository message to protobuf message
func (s *ChatGRPCServer) convertToProtobufMessage(msg *ent.Message) *pb.Message {
	msgType := pb.MessageType_MESSAGE_TYPE_DIRECT
	if msg.Type == "group" {
		msgType = pb.MessageType_MESSAGE_TYPE_GROUP
	}

	return &pb.Message{
		Id:          msg.ID.String(),
		SenderId:    msg.SenderID.String(),
		RecipientId: func() string {
			if msg.RecipientID != nil {
				return msg.RecipientID.String()
			}
			return ""
		}(),
		GroupId:     func() string {
			if msg.GroupID != nil {
				return msg.GroupID.String()
			}
			return ""
		}(),
		Type:        msgType,
		Content:     msg.Content,
		Metadata:    func() map[string]string {
			result := make(map[string]string)
			for k, v := range msg.Metadata {
				if str, ok := v.(string); ok {
					result[k] = str
				}
			}
			return result
		}(),
		CreatedAt:   timestamppb.New(msg.CreatedAt),
		UpdatedAt:   timestamppb.New(msg.UpdatedAt),
		IsRead:      msg.IsRead,
		IsDeleted:   msg.IsDeleted,
		// Note: Sender details would need to be fetched separately
		// or included in the repository method
	}
}