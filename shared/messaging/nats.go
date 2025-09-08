package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"scrapuncle/shared/config"

	"github.com/nats-io/nats.go"
	"github.com/sirupsen/logrus"
)

type NATSClient struct {
	conn   *nats.Conn
	js     nats.JetStreamContext
	config *config.Config
}

type MessageEvent struct {
	ID          string         `json:"id"`
	Type        string         `json:"type"`
	SenderID    string         `json:"sender_id"`
	RecipientID string         `json:"recipient_id,omitempty"`
	GroupID     string         `json:"group_id,omitempty"`
	Content     string         `json:"content"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	Timestamp   time.Time      `json:"timestamp"`
}

type GroupEvent struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"` // group_created, member_added, member_removed, role_changed
	GroupID   string         `json:"group_id"`
	UserID    string         `json:"user_id,omitempty"`
	Role      string         `json:"role,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	Timestamp time.Time      `json:"timestamp"`
}

const (
	// Subjects
	MessageSubject = "messages"
	GroupSubject   = "groups"

	// Message Types
	MessageTypeDirect = "direct"
	MessageTypeGroup  = "group"

	// Group Event Types
	GroupEventCreated       = "group_created"
	GroupEventUpdated       = "group_updated"
	GroupEventDeleted       = "group_deleted"
	GroupEventMemberAdded   = "member_added"
	GroupEventMemberRemoved = "member_removed"
	GroupEventRoleChanged   = "role_changed"
)

func NewNATSClient(cfg *config.Config) (*NATSClient, error) {
	// Connect to NATS
	conn, err := nats.Connect(cfg.NATS.URL,
		nats.Name(cfg.NATS.ClientID),
		nats.ReconnectWait(time.Second*2),
		nats.MaxReconnects(-1),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	// Create JetStream context
	js, err := conn.JetStream()
	if err != nil {
		return nil, fmt.Errorf("failed to create JetStream context: %w", err)
	}

	client := &NATSClient{
		conn:   conn,
		js:     js,
		config: cfg,
	}

	// Initialize streams
	if err := client.initializeStreams(); err != nil {
		return nil, fmt.Errorf("failed to initialize streams: %w", err)
	}

	logrus.Info("NATS client connected successfully")
	return client, nil
}

func (nc *NATSClient) initializeStreams() error {
	// Create messages stream
	_, err := nc.js.AddStream(&nats.StreamConfig{
		Name:     "MESSAGES",
		Subjects: []string{MessageSubject + ".>"},
		Storage:  nats.FileStorage,
		MaxAge:   time.Hour * 24 * 30, // 30 days retention
	})
	if err != nil && err != nats.ErrStreamNameAlreadyInUse {
		return fmt.Errorf("failed to create messages stream: %w", err)
	}

	// Create groups stream
	_, err = nc.js.AddStream(&nats.StreamConfig{
		Name:     "GROUPS",
		Subjects: []string{GroupSubject + ".>"},
		Storage:  nats.FileStorage,
		MaxAge:   time.Hour * 24 * 365, // 1 year retention
	})
	if err != nil && err != nats.ErrStreamNameAlreadyInUse {
		return fmt.Errorf("failed to create groups stream: %w", err)
	}

	return nil
}

func (nc *NATSClient) PublishMessage(ctx context.Context, msg *MessageEvent) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	subject := fmt.Sprintf("%s.%s", MessageSubject, msg.Type)
	_, err = nc.js.Publish(subject, data)
	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	logrus.Debugf("Message published to subject: %s", subject)
	return nil
}

func (nc *NATSClient) PublishGroupEvent(ctx context.Context, event *GroupEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal group event: %w", err)
	}

	subject := fmt.Sprintf("%s.%s", GroupSubject, event.Type)
	_, err = nc.js.Publish(subject, data)
	if err != nil {
		return fmt.Errorf("failed to publish group event: %w", err)
	}

	logrus.Debugf("Group event published to subject: %s", subject)
	return nil
}

func (nc *NATSClient) SubscribeToMessages(ctx context.Context, handler func(*MessageEvent) error) error {
	// Use ephemeral consumer for real-time delivery to multiple WebSocket connections
	_, err := nc.js.Subscribe(MessageSubject+".>", func(msg *nats.Msg) {
		var messageEvent MessageEvent
		if err := json.Unmarshal(msg.Data, &messageEvent); err != nil {
			logrus.Errorf("Failed to unmarshal message event: %v", err)
			msg.Nak()
			return
		}

		logrus.Debugf("Received message event: %+v", messageEvent)
		if err := handler(&messageEvent); err != nil {
			logrus.Errorf("Failed to handle message event: %v", err)
			msg.Nak()
			return
		}

		msg.Ack()
	}, nats.DeliverAll(), nats.AckExplicit())

	if err != nil {
		logrus.Errorf("Failed to subscribe to messages: %v", err)
	}
	return err
}

func (nc *NATSClient) SubscribeToGroupEvents(ctx context.Context, handler func(*GroupEvent) error) error {
	// Use ephemeral consumer for real-time delivery to multiple WebSocket connections
	_, err := nc.js.Subscribe(GroupSubject+".>", func(msg *nats.Msg) {
		var groupEvent GroupEvent
		if err := json.Unmarshal(msg.Data, &groupEvent); err != nil {
			logrus.Errorf("Failed to unmarshal group event: %v", err)
			msg.Nak()
			return
		}

		logrus.Debugf("Received group event: %+v", groupEvent)
		if err := handler(&groupEvent); err != nil {
			logrus.Errorf("Failed to handle group event: %v", err)
			msg.Nak()
			return
		}

		msg.Ack()
	}, nats.DeliverAll(), nats.AckExplicit())

	if err != nil {
			logrus.Errorf("Failed to subscribe to group events: %v", err)
	}
	return err
}

func (nc *NATSClient) Close() error {
	if nc.conn != nil {
		nc.conn.Close()
	}
	return nil
}
