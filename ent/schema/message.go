package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// MessageType defines the type of message
type MessageType string

const (
	MessageTypeDirect MessageType = "direct"
	MessageTypeGroup  MessageType = "group"
)

// Message holds the schema definition for the Message entity.
type Message struct {
	ent.Schema
}

// Fields of the Message.
func (Message) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Unique(),
		field.UUID("sender_id", uuid.UUID{}),
		field.UUID("recipient_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("group_id", uuid.UUID{}).Optional().Nillable(),
		field.Enum("type").Values(
			string(MessageTypeDirect),
			string(MessageTypeGroup),
		),
		field.Text("content").NotEmpty(),
		field.JSON("metadata", map[string]interface{}{}).Optional(),
		field.Time("created_at").Default(time.Now),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
		field.Bool("is_read").Default(false),
		field.Bool("is_deleted").Default(false),
	}
}

// Edges of the Message.
func (Message) Edges() []ent.Edge {
	return []ent.Edge{
		// Sender of the message
		edge.From("sender", User.Type).Ref("sent_messages").Field("sender_id").Unique().Required(),
		// Recipient of the message (for direct messages)
		edge.To("recipient", User.Type).Field("recipient_id").Unique(),
		// Group the message belongs to (for group messages)
		edge.From("group", Group.Type).Ref("messages").Field("group_id").Unique(),
	}
}

// Indexes of the Message.
func (Message) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("sender_id"),
		index.Fields("recipient_id"),
		index.Fields("group_id"),
		index.Fields("type"),
		index.Fields("created_at"),
		index.Fields("is_read"),
		// Composite indexes for common queries
		index.Fields("sender_id", "recipient_id", "created_at"),
		index.Fields("group_id", "created_at"),
	}
}