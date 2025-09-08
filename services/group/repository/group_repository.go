package repository

import (
	"context"
	"fmt"
	"time"

	"scrapuncle/ent"
	"scrapuncle/ent/group"
	"scrapuncle/ent/groupmember"

	"github.com/google/uuid"
)

// Since we don't have generated Ent code, I'll create simple struct-based approaches
type Group struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description *string   `json:"description,omitempty" db:"description"`
	OwnerID     uuid.UUID `json:"owner_id" db:"owner_id"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
	IsActive    bool      `json:"is_active" db:"is_active"`
}

type GroupMember struct {
	ID        uuid.UUID `json:"id" db:"id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	GroupID   uuid.UUID `json:"group_id" db:"group_id"`
	Role      string    `json:"role" db:"role"`
	JoinedAt  time.Time `json:"joined_at" db:"joined_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	IsActive  bool      `json:"is_active" db:"is_active"`
}

type GroupInvitation struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	GroupID   uuid.UUID  `json:"group_id" db:"group_id"`
	InviterID uuid.UUID  `json:"inviter_id" db:"inviter_id"`
	InviteeID uuid.UUID  `json:"invitee_id" db:"invitee_id"`
	Role      string     `json:"role" db:"role"`
	Status    string     `json:"status" db:"status"` // pending, accepted, declined, expired
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty" db:"expires_at"`
}

// Role constants
const (
	RoleOwner        = "owner"
	RoleCollaborator = "collaborator"
	RoleParticipant  = "participant"
	RoleViewOnly     = "view_only"
)

// Invitation status constants
const (
	InvitationStatusPending  = "pending"
	InvitationStatusAccepted = "accepted"
	InvitationStatusDeclined = "declined"
	InvitationStatusExpired  = "expired"
)

type GroupRepository struct {
	client *ent.Client
}

func NewGroupRepository(client *ent.Client) *GroupRepository {
	return &GroupRepository{
		client: client,
	}
}

// Group CRUD operations
func (r *GroupRepository) CreateGroup(ctx context.Context, name, description string, ownerID uuid.UUID) (*ent.Group, error) {
	return r.client.Group.Create().
		SetName(name).
		SetDescription(description).
		SetOwnerID(ownerID).
		SetIsActive(true).
		Save(ctx)
}

func (r *GroupRepository) GetGroupByID(ctx context.Context, groupID uuid.UUID) (*ent.Group, error) {
	return r.client.Group.Query().
		Where(
			group.And(
				group.IDEQ(groupID),
				group.IsActiveEQ(true),
			),
		).
		Only(ctx)
}

func (r *GroupRepository) GetUserGroups(ctx context.Context, userID uuid.UUID) ([]*ent.Group, error) {
	// Get groups where user is a member
	return r.client.Group.Query().
		Where(
			group.And(
				group.IsActiveEQ(true),
				group.HasGroupMembershipsWith(
					groupmember.UserIDEQ(userID),
					groupmember.IsActiveEQ(true),
				),
			),
		).
		Order(ent.Desc(group.FieldCreatedAt)).
		All(ctx)
}

func (r *GroupRepository) UpdateGroup(ctx context.Context, groupID uuid.UUID, name, description string) (*ent.Group, error) {
	update := r.client.Group.UpdateOneID(groupID).
		SetName(name).
		SetUpdatedAt(time.Now())
	
	if description != "" {
		update = update.SetDescription(description)
	}
	
	return update.Save(ctx)
}

func (r *GroupRepository) DeleteGroup(ctx context.Context, groupID uuid.UUID) error {
	// Soft delete the group
	return r.client.Group.UpdateOneID(groupID).
		SetIsActive(false).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}

// Group member operations
func (r *GroupRepository) AddMember(ctx context.Context, groupID, userID uuid.UUID, role string) (*ent.GroupMember, error) {
	return r.client.GroupMember.Create().
		SetUserID(userID).
		SetGroupID(groupID).
		SetRole(groupmember.Role(role)).
		SetIsActive(true).
		Save(ctx)
}

func (r *GroupRepository) GetGroupMembers(ctx context.Context, groupID uuid.UUID) ([]*ent.GroupMember, error) {
	return r.client.GroupMember.Query().
		Where(
			groupmember.And(
				groupmember.GroupIDEQ(groupID),
				groupmember.IsActiveEQ(true),
			),
		).
		Order(ent.Asc(groupmember.FieldJoinedAt)).
		All(ctx)
}

func (r *GroupRepository) GetMemberByUserAndGroup(ctx context.Context, userID, groupID uuid.UUID) (*ent.GroupMember, error) {
	return r.client.GroupMember.Query().
		Where(
			groupmember.And(
				groupmember.UserIDEQ(userID),
				groupmember.GroupIDEQ(groupID),
				groupmember.IsActiveEQ(true),
			),
		).
		Only(ctx)
}

func (r *GroupRepository) UpdateMemberRole(ctx context.Context, userID, groupID uuid.UUID, role string) error {
	_, err := r.client.GroupMember.Update().
		Where(
			groupmember.And(
				groupmember.UserIDEQ(userID),
				groupmember.GroupIDEQ(groupID),
				groupmember.IsActiveEQ(true),
			),
		).
		SetRole(groupmember.Role(role)).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	return err
}

func (r *GroupRepository) RemoveMember(ctx context.Context, userID, groupID uuid.UUID) error {
	_, err := r.client.GroupMember.Update().
		Where(
			groupmember.And(
				groupmember.UserIDEQ(userID),
				groupmember.GroupIDEQ(groupID),
				groupmember.IsActiveEQ(true),
			),
		).
		SetIsActive(false).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	return err
}

func (r *GroupRepository) IsMember(ctx context.Context, userID, groupID uuid.UUID) (bool, error) {
	count, err := r.client.GroupMember.Query().
		Where(
			groupmember.And(
				groupmember.UserIDEQ(userID),
				groupmember.GroupIDEQ(groupID),
				groupmember.IsActiveEQ(true),
			),
		).
		Count(ctx)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// Group invitation operations - TODO: Implement when GroupInvitation entity is added to Ent schema
func (r *GroupRepository) CreateInvitation(ctx context.Context, groupID, inviterID, inviteeID uuid.UUID, role string, expiresAt *time.Time) (*GroupInvitation, error) {
	// TODO: Implement when GroupInvitation entity is added to Ent schema
	return nil, fmt.Errorf("group invitations not yet implemented - missing GroupInvitation entity in Ent schema")
}

func (r *GroupRepository) GetInvitationByID(ctx context.Context, invitationID uuid.UUID) (*GroupInvitation, error) {
	// TODO: Implement when GroupInvitation entity is added to Ent schema
	return nil, fmt.Errorf("group invitations not yet implemented - missing GroupInvitation entity in Ent schema")
}

func (r *GroupRepository) GetUserInvitations(ctx context.Context, userID uuid.UUID, status string) ([]*GroupInvitation, error) {
	// TODO: Implement when GroupInvitation entity is added to Ent schema
	return nil, fmt.Errorf("group invitations not yet implemented - missing GroupInvitation entity in Ent schema")
}

func (r *GroupRepository) UpdateInvitationStatus(ctx context.Context, invitationID uuid.UUID, status string) error {
	// TODO: Implement when GroupInvitation entity is added to Ent schema
	return fmt.Errorf("group invitations not yet implemented - missing GroupInvitation entity in Ent schema")
}

func (r *GroupRepository) GetPendingInvitation(ctx context.Context, groupID, inviteeID uuid.UUID) (*GroupInvitation, error) {
	// TODO: Implement when GroupInvitation entity is added to Ent schema
	return nil, fmt.Errorf("group invitations not yet implemented - missing GroupInvitation entity in Ent schema")
}

// Helper methods
func (r *GroupRepository) IsOwner(ctx context.Context, userID, groupID uuid.UUID) (bool, error) {
	count, err := r.client.Group.Query().
		Where(
			group.And(
				group.IDEQ(groupID),
				group.OwnerIDEQ(userID),
				group.IsActiveEQ(true),
			),
		).
		Count(ctx)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *GroupRepository) GetMemberRole(ctx context.Context, userID, groupID uuid.UUID) (string, error) {
	member, err := r.client.GroupMember.Query().
		Where(
			groupmember.And(
				groupmember.UserIDEQ(userID),
				groupmember.GroupIDEQ(groupID),
				groupmember.IsActiveEQ(true),
			),
		).
		Only(ctx)
	if err != nil {
		return "", err
	}
	return string(member.Role), nil
}

func (r *GroupRepository) CanManageMembers(ctx context.Context, userID, groupID uuid.UUID) (bool, error) {
	role, err := r.GetMemberRole(ctx, userID, groupID)
	if err != nil {
		return false, err
	}
	return role == RoleOwner || role == RoleCollaborator, nil
}

func (r *GroupRepository) CanChangeRoles(ctx context.Context, userID, groupID uuid.UUID) (bool, error) {
	role, err := r.GetMemberRole(ctx, userID, groupID)
	if err != nil {
		return false, err
	}
	return role == RoleOwner, nil
}

func (r *GroupRepository) GetGroupsByIDs(ctx context.Context, groupIDs []uuid.UUID) ([]*ent.Group, error) {
	return r.client.Group.Query().
		Where(
			group.And(
				group.IDIn(groupIDs...),
				group.IsActiveEQ(true),
			),
		).
		All(ctx)
}

func (r *GroupRepository) GetGroupMemberCount(ctx context.Context, groupID uuid.UUID) (int, error) {
	return r.client.GroupMember.Query().
		Where(
			groupmember.And(
				groupmember.GroupIDEQ(groupID),
				groupmember.IsActiveEQ(true),
			),
		).
		Count(ctx)
}

// IsGroupMember checks if a user is a member of a group
func (r *GroupRepository) IsGroupMember(ctx context.Context, userID, groupID uuid.UUID) (bool, error) {
	return r.IsMember(ctx, userID, groupID)
}

// GetUserRole returns the role of a user in a group
func (r *GroupRepository) GetUserRole(ctx context.Context, userID, groupID uuid.UUID) (string, error) {
	return r.GetMemberRole(ctx, userID, groupID)
}

// GetMember returns the GroupMember entity for a user in a group
func (r *GroupRepository) GetMember(ctx context.Context, userID, groupID uuid.UUID) (*ent.GroupMember, error) {
	return r.client.GroupMember.Query().
		Where(
			groupmember.And(
				groupmember.UserIDEQ(userID),
				groupmember.GroupIDEQ(groupID),
				groupmember.IsActiveEQ(true),
			),
		).
		Only(ctx)
}