package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Unique(),
		field.String("name").NotEmpty().MaxLen(100),
		field.String("email").NotEmpty().MaxLen(255).Unique(),
		field.String("password_hash").NotEmpty().Sensitive(),
		field.Time("created_at").Default(time.Now),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
		field.Bool("is_active").Default(true),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		// Friends relationship (many-to-many)
		edge.To("friends", User.Type).Through("friendships", Friendship.Type),
		// Groups relationship (many-to-many through group members)
		edge.To("groups", Group.Type).Through("group_memberships", GroupMember.Type),
		// Messages sent by user
		edge.To("sent_messages", Message.Type),
		// Messages received by user (for direct messages)
		edge.From("received_messages", Message.Type).Ref("recipient"),
		// Groups owned by user
		edge.To("owned_groups", Group.Type),
	}
}

// Indexes of the User.
func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("email").Unique(),
		index.Fields("created_at"),
	}
}