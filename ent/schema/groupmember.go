package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// GroupRole defines the role types for group members
type GroupRole string

const (
	GroupRoleOwner        GroupRole = "owner"
	GroupRoleCollaborator GroupRole = "collaborator"
	GroupRoleParticipant  GroupRole = "participant"
	GroupRoleViewOnly     GroupRole = "view_only"
)

// GroupMember holds the schema definition for the GroupMember entity.
type GroupMember struct {
	ent.Schema
}

// Fields of the GroupMember.
func (GroupMember) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Unique(),
		field.UUID("user_id", uuid.UUID{}),
		field.UUID("group_id", uuid.UUID{}),
		field.Enum("role").Values(
			string(GroupRoleOwner),
			string(GroupRoleCollaborator),
			string(GroupRoleParticipant),
			string(GroupRoleViewOnly),
		).Default(string(GroupRoleParticipant)),
		field.Time("joined_at").Default(time.Now),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
		field.Bool("is_active").Default(true),
	}
}

// Edges of the GroupMember.
func (GroupMember) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("user", User.Type).Unique().Required().Field("user_id"),
		edge.To("group", Group.Type).Unique().Required().Field("group_id"),
	}
}

// Indexes of the GroupMember.
func (GroupMember) Indexes() []ent.Index {
	return []ent.Index{
		// Unique constraint on user_id and group_id combination
		index.Fields("user_id", "group_id").Unique(),
		index.Fields("group_id"),
		index.Fields("user_id"),
		index.Fields("role"),
	}
}