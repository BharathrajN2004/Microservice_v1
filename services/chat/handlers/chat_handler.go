package handlers

import (
	"context"
	"log"
	"strconv"

	"scrapuncle/services/chat/service"
	"scrapuncle/shared/messaging"
	"scrapuncle/shared/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type ChatHandler struct {
	chatService *service.ChatService
	natsClient  *messaging.NATSClient
}

func NewChatHandler(chatService *service.ChatService, natsClient *messaging.NATSClient) *ChatHandler {
	return &ChatHandler{
		chatService: chatService,
		natsClient:  natsClient,
	}
}

// SendMessage handles sending a new message
func (h *ChatHandler) SendMessage(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}
	if userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	var req service.SendMessageRequest
	if err = c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	message, err := h.chatService.SendMessage(c.Context(), userID, &req)
	if err != nil {
		logrus.Errorf("Failed to send message: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to send message",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": message,
	})
}

// GetDirectMessages retrieves direct messages between two users
func (h *ChatHandler) GetDirectMessages(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	recipientIDStr := c.Params("recipientId")
	recipientID, err := uuid.Parse(recipientIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid recipient ID",
		})
	}

	// Parse query parameters
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	req := &service.GetMessagesRequest{
		Limit:  limit,
		Offset: offset,
	}

	messages, err := h.chatService.GetDirectMessages(c.Context(), userID, recipientID, req)
	if err != nil {
		logrus.Errorf("Failed to get direct messages: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get messages",
		})
	}

	return c.JSON(fiber.Map{
		"messages": messages,
	})
}

// GetGroupMessages retrieves messages from a group
func (h *ChatHandler) GetGroupMessages(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	groupIDStr := c.Params("groupId")
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid group ID",
		})
	}

	// Parse query parameters
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	req := &service.GetMessagesRequest{
		Limit:  limit,
		Offset: offset,
	}

	messages, err := h.chatService.GetGroupMessages(c.Context(), userID, groupID, req)
	if err != nil {
		logrus.Errorf("Failed to get group messages: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get messages",
		})
	}

	return c.JSON(fiber.Map{
		"messages": messages,
	})
}

// MarkAsRead marks a message as read
func (h *ChatHandler) MarkAsRead(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	messageIDStr := c.Params("messageId")
	messageID, err := uuid.Parse(messageIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid message ID",
		})
	}

	if err := h.chatService.MarkAsRead(c.Context(), userID, messageID); err != nil {
		logrus.Errorf("Failed to mark message as read: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to mark message as read",
		})
	}

	return c.JSON(fiber.Map{
		"message": "message marked as read",
	})
}

// DeleteMessage soft deletes a message
func (h *ChatHandler) DeleteMessage(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	messageIDStr := c.Params("messageId")
	messageID, err := uuid.Parse(messageIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid message ID",
		})
	}

	if err := h.chatService.DeleteMessage(c.Context(), userID, messageID); err != nil {
		logrus.Errorf("Failed to delete message: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to delete message",
		})
	}

	return c.JSON(fiber.Map{
		"message": "message deleted",
	})
}

// GetUnreadCount returns the count of unread messages for a user
func (h *ChatHandler) GetUnreadCount(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	count, err := h.chatService.GetUnreadCount(c.Context(), userID)
	if err != nil {
		logrus.Errorf("Failed to get unread count: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get unread count",
		})
	}

	return c.JSON(fiber.Map{
		"unread_count": count,
	})
}

// WebSocketHandler handles WebSocket connections for real-time messaging
func (h *ChatHandler) WebSocketHandler(c *websocket.Conn) {
	// Get user ID from query parameters (in real implementation, this should be from JWT)
	userIDStr := c.Query("user_id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("Invalid user ID in WebSocket connection: %v", err)
		c.Close()
		return
	}

	logrus.Infof("WebSocket connection established for user: %s", userID)

	// Subscribe to user's message events
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	msgChan := make(chan *messaging.MessageEvent, 100)
	groupChan := make(chan *messaging.GroupEvent, 100)
	done := make(chan bool)

	// Start a goroutine to handle NATS message subscription
	go func() {
		handler := func(msg *messaging.MessageEvent) error {
			// Filter messages for this user (either as sender or recipient)
			if msg.SenderID == userID.String() || msg.RecipientID == userID.String() || msg.GroupID != "" {
				select {
				case msgChan <- msg:
					return nil
				default:
					logrus.Warn("Message channel full, dropping message")
					return nil
				}
			}
			return nil
		}
		if err := h.natsClient.SubscribeToMessages(ctx, handler); err != nil {
			logrus.Errorf("Failed to subscribe to messages for user %s: %v", userID, err)
			return
		}
	}()

	// Start a goroutine to handle NATS group event subscription
	go func() {
		handler := func(event *messaging.GroupEvent) error {
			select {
			case groupChan <- event:
				return nil
			default:
				logrus.Warn("Group event channel full, dropping event")
				return nil
			}
		}
		if err := h.natsClient.SubscribeToGroupEvents(ctx, handler); err != nil {
			logrus.Errorf("Failed to subscribe to group events: %v", err)
		}
	}()

	// Start a goroutine to handle WebSocket reads
	go func() {
		defer func() {
			done <- true
		}()
		
		for {
			var wsMsg map[string]interface{}
			if err := c.ReadJSON(&wsMsg); err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					logrus.Errorf("WebSocket error: %v", err)
				}
				return
			}

			// Handle different types of WebSocket messages
			if msgType, ok := wsMsg["type"].(string); ok {
				switch msgType {
				case "ping":
					if err := c.WriteJSON(map[string]string{"type": "pong"}); err != nil {
						logrus.Errorf("Failed to send pong: %v", err)
						return
					}
				case "subscribe_group":
					// Handle group subscription - just acknowledge, already subscribed to all group events
					if groupIDStr, ok := wsMsg["group_id"].(string); ok {
						if _, err := uuid.Parse(groupIDStr); err == nil {
							logrus.Infof("User %s subscribed to group events for group %s", userID, groupIDStr)
							if err := c.WriteJSON(map[string]interface{}{
								"type": "subscription_confirmed",
								"group_id": groupIDStr,
							}); err != nil {
								logrus.Errorf("Failed to send subscription confirmation: %v", err)
								return
							}
						}
					}
				}
			}
		}
	}()

	// Main event loop - handle outgoing messages
	for {
		select {
		case msg := <-msgChan:
			// Send message to WebSocket client
			logrus.Debugf("Sending message to WebSocket client: %+v", msg)
			if err := c.WriteJSON(msg); err != nil {
				logrus.Errorf("Failed to send message to WebSocket client: %v", err)
				return
			}
		case event := <-groupChan:
			// Send group event to WebSocket client
			logrus.Debugf("Sending group event to WebSocket client: %+v", event)
			if err := c.WriteJSON(event); err != nil {
				logrus.Errorf("Failed to send group event to WebSocket client: %v", err)
				return
			}
		case <-done:
			logrus.Infof("WebSocket connection closed for user: %s", userID)
			return
		case <-ctx.Done():
			logrus.Infof("Context cancelled for user: %s", userID)
			return
		}
	}
}

// HealthCheck returns the health status of the chat service
func (h *ChatHandler) HealthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "healthy",
		"service": "chat",
	})
}
