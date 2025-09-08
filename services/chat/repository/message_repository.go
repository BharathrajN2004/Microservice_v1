package repository

import (
	"context"
	"fmt"

	"scrapuncle/ent"
	"scrapuncle/ent/message"
	"scrapuncle/shared/database"

	"github.com/google/uuid"
)

type MessageRepository struct {
	client *ent.Client
}

func NewMessageRepository(db *database.Database) *MessageRepository {
	return &MessageRepository{client: db.Client}
}

func (r *MessageRepository) CreateMessage(ctx context.Context, senderID uuid.UUID, recipientID *uuid.UUID, groupID *uuid.UUID, msgType, content string, metadata map[string]interface{}) (*ent.Message, error) {
	create := r.client.Message.Create().
		SetSenderID(senderID).
		SetType(message.Type(msgType)).
		SetContent(content)

	if recipientID != nil {
		create = create.SetRecipientID(*recipientID)
	}

	if groupID != nil {
		create = create.SetGroupID(*groupID)
	}

	if metadata != nil {
		create = create.SetMetadata(metadata)
	}

	return create.Save(ctx)
}

func (r *MessageRepository) GetDirectMessages(ctx context.Context, userID, recipientID uuid.UUID, limit, offset int) ([]*ent.Message, error) {
	return r.client.Message.Query().
		Where(
			message.And(
				message.TypeEQ(message.TypeDirect),
				message.IsDeletedEQ(false),
				message.Or(
					message.And(
						message.SenderIDEQ(userID),
						message.RecipientIDEQ(recipientID),
					),
					message.And(
						message.SenderIDEQ(recipientID),
						message.RecipientIDEQ(userID),
					),
				),
			),
		).
		Order(ent.Desc(message.FieldCreatedAt)).
		Limit(limit).
		Offset(offset).
		All(ctx)
}

func (r *MessageRepository) GetGroupMessages(ctx context.Context, groupID uuid.UUID, limit, offset int) ([]*ent.Message, error) {
	return r.client.Message.Query().
		Where(
			message.And(
				message.TypeEQ(message.TypeGroup),
				message.GroupIDEQ(groupID),
				message.IsDeletedEQ(false),
			),
		).
		Order(ent.Desc(message.FieldCreatedAt)).
		Limit(limit).
		Offset(offset).
		All(ctx)
}

func (r *MessageRepository) MarkAsRead(ctx context.Context, messageID, userID uuid.UUID) error {
	// First verify the message exists and user has permission to mark it as read
	msg, err := r.client.Message.Query().
		Where(
			message.And(
				message.IDEQ(messageID),
				message.IsDeletedEQ(false),
				message.Or(
					message.RecipientIDEQ(userID), // Direct message recipient
					message.GroupIDNotNil(),       // Group message (will check membership separately)
				),
			),
		).
		Only(ctx)
	if err != nil {
		return fmt.Errorf("message not found or access denied: %w", err)
	}

	// Update the message as read
	return r.client.Message.UpdateOneID(msg.ID).
		SetIsRead(true).
		Exec(ctx)
}

func (r *MessageRepository) DeleteMessage(ctx context.Context, messageID, userID uuid.UUID) error {
	// First verify the message exists and user is the sender
	msg, err := r.client.Message.Query().
		Where(
			message.And(
				message.IDEQ(messageID),
				message.SenderIDEQ(userID),
				message.IsDeletedEQ(false),
			),
		).
		Only(ctx)
	if err != nil {
		return fmt.Errorf("message not found or access denied: %w", err)
	}

	// Soft delete the message
	return r.client.Message.UpdateOneID(msg.ID).
		SetIsDeleted(true).
		Exec(ctx)
}

func (r *MessageRepository) GetMessageByID(ctx context.Context, messageID uuid.UUID) (*ent.Message, error) {
	return r.client.Message.Query().
		Where(
			message.And(
				message.IDEQ(messageID),
				message.IsDeletedEQ(false),
			),
		).
		Only(ctx)
}

func (r *MessageRepository) GetUnreadCount(ctx context.Context, userID uuid.UUID) (int, error) {
	return r.client.Message.Query().
		Where(
			message.And(
				message.RecipientIDEQ(userID),
				message.IsReadEQ(false),
				message.IsDeletedEQ(false),
			),
		).
		Count(ctx)
}