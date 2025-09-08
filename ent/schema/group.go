package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Group holds the schema definition for the Group entity.
type Group struct {
	ent.Schema
}

// Fields of the Group.
func (Group) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Unique(),
		field.String("name").NotEmpty().MaxLen(100),
		field.String("description").Optional().MaxLen(500),
		field.UUID("owner_id", uuid.UUID{}),
		field.Time("created_at").Default(time.Now),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
		field.Bool("is_active").Default(true),
	}
}

// Edges of the Group.
func (Group) Edges() []ent.Edge {
	return []ent.Edge{
		// Owner of the group
		edge.From("owner", User.Type).Ref("owned_groups").Field("owner_id").Unique().Required(),
		// Members of the group (many-to-many through group members)
		edge.From("members", User.Type).Ref("groups").Through("group_memberships", GroupMember.Type),
		// Messages in the group
		edge.To("messages", Message.Type),
	}
}

// Indexes of the Group.
func (Group) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("owner_id"),
		index.Fields("created_at"),
		index.Fields("name"),
	}
}