package service

import (
	"context"
	"fmt"
	"time"

	"scrapuncle/ent"
	"scrapuncle/services/group/repository"
	"scrapuncle/shared/messaging"
	"scrapuncle/shared/utils"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type GroupService struct {
	groupRepo  *repository.GroupRepository
	natsClient *messaging.NATSClient
}

type CreateGroupRequest struct {
	Name        string `json:"name" validate:"required,min=1,max=100"`
	Description string `json:"description" validate:"max=500"`
}

type UpdateGroupRequest struct {
	Name        string `json:"name" validate:"required,min=1,max=100"`
	Description string `json:"description" validate:"max=500"`
}

type AddMemberRequest struct {
	UserID string `json:"user_id" validate:"required,uuid"`
	Role   string `json:"role" validate:"required,oneof=collaborator participant view_only"`
}

type UpdateMemberRoleRequest struct {
	Role string `json:"role" validate:"required,oneof=owner collaborator participant view_only"`
}

type SendInvitationRequest struct {
	InviteeID string `json:"invitee_id" validate:"required,uuid"`
	Role      string `json:"role" validate:"required,oneof=collaborator participant view_only"`
	ExpiresIn *int   `json:"expires_in,omitempty" validate:"omitempty,min=1,max=168"` // hours
}

type GroupResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	OwnerID     uuid.UUID `json:"owner_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	MemberCount int       `json:"member_count,omitempty"`
}

type GroupMemberResponse struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	GroupID  uuid.UUID `json:"group_id"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

type GroupInvitationResponse struct {
	ID        uuid.UUID  `json:"id"`
	GroupID   uuid.UUID  `json:"group_id"`
	GroupName string     `json:"group_name,omitempty"`
	InviterID uuid.UUID  `json:"inviter_id"`
	InviteeID uuid.UUID  `json:"invitee_id"`
	Role      string     `json:"role"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

func NewGroupService(groupRepo *repository.GroupRepository, natsClient *messaging.NATSClient) *GroupService {
	return &GroupService{
		groupRepo:  groupRepo,
		natsClient: natsClient,
	}
}

func (s *GroupService) CreateGroup(ctx context.Context, userID uuid.UUID, req *CreateGroupRequest) (*GroupResponse, error) {
	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Sanitize input
	req.Name = utils.SanitizeName(req.Name)
	req.Description = utils.SanitizeString(req.Description)

	// Create group
	group, err := s.groupRepo.CreateGroup(ctx, req.Name, req.Description, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to create group: %w", err)
	}

	// Add owner as a member
	_, err = s.groupRepo.AddMember(ctx, group.ID, userID, repository.RoleOwner)
	if err != nil {
		logrus.Errorf("Failed to add owner as member: %v", err)
		// Continue anyway, as the group was created
	}

	// Publish group creation event
	groupEvent := &messaging.GroupEvent{
		ID:        group.ID.String(),
		Type:      messaging.GroupEventCreated,
		GroupID:   group.ID.String(),
		UserID:    userID.String(),
		Timestamp: group.CreatedAt,
		Metadata: map[string]interface{}{
			"group_name": group.Name,
		},
	}

	if err := s.natsClient.PublishGroupEvent(ctx, groupEvent); err != nil {
		logrus.Errorf("Failed to publish group creation event: %v", err)
	}

	return s.toGroupResponse(group), nil
}

func (s *GroupService) GetGroup(ctx context.Context, userID, groupID uuid.UUID) (*GroupResponse, error) {
	// Check if user is a member of the group
	isMember, err := s.groupRepo.IsMember(ctx, userID, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to check membership: %w", err)
	}
	if !isMember {
		return nil, fmt.Errorf("user is not a member of this group")
	}

	group, err := s.groupRepo.GetGroupByID(ctx, groupID)
	if err != nil {
		return nil, fmt.Errorf("group not found: %w", err)
	}

	return s.toGroupResponse(group), nil
}

func (s *GroupService) GetUserGroups(ctx context.Context, userID uuid.UUID) ([]*GroupResponse, error) {
	groups, err := s.groupRepo.GetUserGroups(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user groups: %w", err)
	}

	return s.toGroupResponses(groups), nil
}

func (s *GroupService) UpdateGroup(ctx context.Context, userID, groupID uuid.UUID, req *UpdateGroupRequest) (*GroupResponse, error) {
	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Check if user can manage the group (owner or collaborator)
	canManage, err := s.groupRepo.CanManageMembers(ctx, userID, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to check permissions: %w", err)
	}
	if !canManage {
		return nil, fmt.Errorf("insufficient permissions to update group")
	}

	// Sanitize input
	req.Name = utils.SanitizeName(req.Name)
	req.Description = utils.SanitizeString(req.Description)

	// Update group
	group, err := s.groupRepo.UpdateGroup(ctx, groupID, req.Name, req.Description)
	if err != nil {
		return nil, fmt.Errorf("failed to update group: %w", err)
	}

	// Publish group update event
	groupEvent := &messaging.GroupEvent{
		ID:        uuid.New().String(),
		Type:      messaging.GroupEventUpdated,
		GroupID:   groupID.String(),
		UserID:    userID.String(),
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"group_name": group.Name,
		},
	}

	if err := s.natsClient.PublishGroupEvent(ctx, groupEvent); err != nil {
		logrus.Errorf("Failed to publish group update event: %v", err)
	}

	return s.toGroupResponse(group), nil
}

func (s *GroupService) DeleteGroup(ctx context.Context, userID, groupID uuid.UUID) error {
	// Check if user is the owner
	isOwner, err := s.groupRepo.IsOwner(ctx, userID, groupID)
	if err != nil {
		return fmt.Errorf("failed to check ownership: %w", err)
	}
	if !isOwner {
		return fmt.Errorf("only group owner can delete the group")
	}

	// Delete group
	if err := s.groupRepo.DeleteGroup(ctx, groupID); err != nil {
		return fmt.Errorf("failed to delete group: %w", err)
	}

	// Publish group deletion event
	groupEvent := &messaging.GroupEvent{
		ID:        uuid.New().String(),
		Type:      messaging.GroupEventDeleted,
		GroupID:   groupID.String(),
		UserID:    userID.String(),
		Timestamp: time.Now(),
	}

	if err := s.natsClient.PublishGroupEvent(ctx, groupEvent); err != nil {
		logrus.Errorf("Failed to publish group deletion event: %v", err)
	}

	return nil
}

func (s *GroupService) AddMember(ctx context.Context, userID, groupID uuid.UUID, req *AddMemberRequest) (*GroupMemberResponse, error) {
	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Check if user can manage members
	canManage, err := s.groupRepo.CanManageMembers(ctx, userID, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to check permissions: %w", err)
	}
	if !canManage {
		return nil, fmt.Errorf("insufficient permissions to add members")
	}

	newUserID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	// Check if user is already a member
	isMember, err := s.groupRepo.IsMember(ctx, newUserID, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to check membership: %w", err)
	}
	if isMember {
		return nil, fmt.Errorf("user is already a member of this group")
	}

	// Add member
	member, err := s.groupRepo.AddMember(ctx, groupID, newUserID, req.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to add member: %w", err)
	}

	// Publish member added event
	groupEvent := &messaging.GroupEvent{
		ID:        uuid.New().String(),
		Type:      messaging.GroupEventMemberAdded,
		GroupID:   groupID.String(),
		UserID:    userID.String(),
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"new_member_id": newUserID.String(),
			"role":          req.Role,
		},
	}

	if err := s.natsClient.PublishGroupEvent(ctx, groupEvent); err != nil {
		logrus.Errorf("Failed to publish member added event: %v", err)
	}

	return s.toGroupMemberResponse(member), nil
}

func (s *GroupService) GetMembers(ctx context.Context, userID, groupID uuid.UUID) ([]*GroupMemberResponse, error) {
	// Check if user is a member of the group
	isMember, err := s.groupRepo.IsMember(ctx, userID, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to check membership: %w", err)
	}
	if !isMember {
		return nil, fmt.Errorf("user is not a member of this group")
	}

	members, err := s.groupRepo.GetGroupMembers(ctx, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to get group members: %w", err)
	}

	return s.toGroupMemberResponses(members), nil
}

func (s *GroupService) UpdateMemberRole(ctx context.Context, userID, groupID, targetUserID uuid.UUID, req *UpdateMemberRoleRequest) error {
	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return fmt.Errorf("validation error: %w", err)
	}

	// Check if user can change roles (only owner)
	canChangeRoles, err := s.groupRepo.CanChangeRoles(ctx, userID, groupID)
	if err != nil {
		return fmt.Errorf("failed to check permissions: %w", err)
	}
	if !canChangeRoles {
		return fmt.Errorf("only group owner can change member roles")
	}

	// Prevent owner from changing their own role
	if userID == targetUserID && req.Role != repository.RoleOwner {
		return fmt.Errorf("owner cannot change their own role")
	}

	// Update member role
	if err := s.groupRepo.UpdateMemberRole(ctx, targetUserID, groupID, req.Role); err != nil {
		return fmt.Errorf("failed to update member role: %w", err)
	}

	// Publish role updated event
	groupEvent := &messaging.GroupEvent{
		ID:        uuid.New().String(),
		Type:      messaging.GroupEventRoleChanged,
		GroupID:   groupID.String(),
		UserID:    userID.String(),
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"target_user_id": targetUserID.String(),
			"new_role":       req.Role,
		},
	}

	if err := s.natsClient.PublishGroupEvent(ctx, groupEvent); err != nil {
		logrus.Errorf("Failed to publish role updated event: %v", err)
	}

	return nil
}

func (s *GroupService) RemoveMember(ctx context.Context, userID, groupID, targetUserID uuid.UUID) error {
	// Check if user can manage members or is removing themselves
	canManage, err := s.groupRepo.CanManageMembers(ctx, userID, groupID)
	if err != nil {
		return fmt.Errorf("failed to check permissions: %w", err)
	}
	if !canManage && userID != targetUserID {
		return fmt.Errorf("insufficient permissions to remove member")
	}

	// Prevent owner from removing themselves
	isOwner, err := s.groupRepo.IsOwner(ctx, targetUserID, groupID)
	if err != nil {
		return fmt.Errorf("failed to check ownership: %w", err)
	}
	if isOwner {
		return fmt.Errorf("group owner cannot be removed")
	}

	// Remove member
	if err := s.groupRepo.RemoveMember(ctx, targetUserID, groupID); err != nil {
		return fmt.Errorf("failed to remove member: %w", err)
	}

	// Publish member removed event
	groupEvent := &messaging.GroupEvent{
		ID:        uuid.New().String(),
		Type:      messaging.GroupEventMemberRemoved,
		GroupID:   groupID.String(),
		UserID:    userID.String(),
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"removed_user_id": targetUserID.String(),
		},
	}

	if err := s.natsClient.PublishGroupEvent(ctx, groupEvent); err != nil {
		logrus.Errorf("Failed to publish member removed event: %v", err)
	}

	return nil
}

func (s *GroupService) SendInvitation(ctx context.Context, userID, groupID uuid.UUID, req *SendInvitationRequest) (*GroupInvitationResponse, error) {
	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Check if user can manage members
	canManage, err := s.groupRepo.CanManageMembers(ctx, userID, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to check permissions: %w", err)
	}
	if !canManage {
		return nil, fmt.Errorf("insufficient permissions to send invitations")
	}

	inviteeID, err := uuid.Parse(req.InviteeID)
	if err != nil {
		return nil, fmt.Errorf("invalid invitee ID: %w", err)
	}

	// Check if user is already a member
	isMember, err := s.groupRepo.IsMember(ctx, inviteeID, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to check membership: %w", err)
	}
	if isMember {
		return nil, fmt.Errorf("user is already a member of this group")
	}

	// Check if there's already a pending invitation
	pendingInvitation, err := s.groupRepo.GetPendingInvitation(ctx, groupID, inviteeID)
	if err != nil {
		return nil, fmt.Errorf("failed to check pending invitations: %w", err)
	}
	if pendingInvitation != nil {
		return nil, fmt.Errorf("user already has a pending invitation for this group")
	}

	// Calculate expiration time
	var expiresAt *time.Time
	if req.ExpiresIn != nil {
		expiry := time.Now().Add(time.Duration(*req.ExpiresIn) * time.Hour)
		expiresAt = &expiry
	}

	// Create invitation
	invitation, err := s.groupRepo.CreateInvitation(ctx, groupID, userID, inviteeID, req.Role, expiresAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create invitation: %w", err)
	}

	return s.toGroupInvitationResponse(invitation), nil
}

func (s *GroupService) AcceptInvitation(ctx context.Context, userID, invitationID uuid.UUID) error {
	// Get invitation
	invitation, err := s.groupRepo.GetInvitationByID(ctx, invitationID)
	if err != nil {
		return fmt.Errorf("invitation not found: %w", err)
	}

	// Check if user is the invitee
	if invitation.InviteeID != userID {
		return fmt.Errorf("unauthorized to accept this invitation")
	}

	// Check if invitation is still pending
	if invitation.Status != repository.InvitationStatusPending {
		return fmt.Errorf("invitation is no longer pending")
	}

	// Check if invitation has expired
	if invitation.ExpiresAt != nil && time.Now().After(*invitation.ExpiresAt) {
		return fmt.Errorf("invitation has expired")
	}

	// Add user as member
	_, err = s.groupRepo.AddMember(ctx, invitation.GroupID, userID, invitation.Role)
	if err != nil {
		return fmt.Errorf("failed to add member: %w", err)
	}

	// Update invitation status
	if err := s.groupRepo.UpdateInvitationStatus(ctx, invitationID, repository.InvitationStatusAccepted); err != nil {
		return fmt.Errorf("failed to update invitation status: %w", err)
	}

	return nil
}

func (s *GroupService) DeclineInvitation(ctx context.Context, userID, invitationID uuid.UUID) error {
	// Get invitation
	invitation, err := s.groupRepo.GetInvitationByID(ctx, invitationID)
	if err != nil {
		return fmt.Errorf("invitation not found: %w", err)
	}

	// Check if user is the invitee
	if invitation.InviteeID != userID {
		return fmt.Errorf("unauthorized to decline this invitation")
	}

	// Check if invitation is still pending
	if invitation.Status != repository.InvitationStatusPending {
		return fmt.Errorf("invitation is no longer pending")
	}

	// Update invitation status
	if err := s.groupRepo.UpdateInvitationStatus(ctx, invitationID, repository.InvitationStatusDeclined); err != nil {
		return fmt.Errorf("failed to update invitation status: %w", err)
	}

	return nil
}

func (s *GroupService) GetUserInvitations(ctx context.Context, userID uuid.UUID, status string) ([]*GroupInvitationResponse, error) {
	invitations, err := s.groupRepo.GetUserInvitations(ctx, userID, status)
	if err != nil {
		return nil, fmt.Errorf("failed to get user invitations: %w", err)
	}

	var response []*GroupInvitationResponse
	for _, invitation := range invitations {
		response = append(response, s.toGroupInvitationResponse(invitation))
	}

	return response, nil
}

// Helper methods
func (s *GroupService) toGroupResponse(group *ent.Group) *GroupResponse {
	return &GroupResponse{
		ID:          group.ID,
		Name:        group.Name,
		Description: &group.Description,
		OwnerID:     group.OwnerID,
		CreatedAt:   group.CreatedAt,
		UpdatedAt:   group.UpdatedAt,
	}
}

func (s *GroupService) toGroupMemberResponse(member *ent.GroupMember) *GroupMemberResponse {
	return &GroupMemberResponse{
		ID:       member.ID,
		UserID:   member.UserID,
		GroupID:  member.GroupID,
		Role:     string(member.Role),
		JoinedAt: member.JoinedAt,
	}
}

func (s *GroupService) toGroupResponses(groups []*ent.Group) []*GroupResponse {
	responses := make([]*GroupResponse, len(groups))
	for i, group := range groups {
		responses[i] = s.toGroupResponse(group)
	}
	return responses
}

func (s *GroupService) toGroupMemberResponses(members []*ent.GroupMember) []*GroupMemberResponse {
	responses := make([]*GroupMemberResponse, len(members))
	for i, member := range members {
		responses[i] = s.toGroupMemberResponse(member)
	}
	return responses
}

func (s *GroupService) toGroupInvitationResponse(invitation *repository.GroupInvitation) *GroupInvitationResponse {
	return &GroupInvitationResponse{
		ID:        invitation.ID,
		GroupID:   invitation.GroupID,
		InviterID: invitation.InviterID,
		InviteeID: invitation.InviteeID,
		Role:      invitation.Role,
		Status:    invitation.Status,
		CreatedAt: invitation.CreatedAt,
		ExpiresAt: invitation.ExpiresAt,
	}
}

// LeaveGroup allows a user to leave a group
func (s *GroupService) LeaveGroup(ctx context.Context, userID, groupID uuid.UUID) error {
	// Check if user is a member
	isMember, err := s.groupRepo.IsMember(ctx, userID, groupID)
	if err != nil {
		return fmt.Errorf("failed to check membership: %w", err)
	}
	if !isMember {
		return fmt.Errorf("user is not a member of this group")
	}

	// Check if user is the owner
	isOwner, err := s.groupRepo.IsOwner(ctx, userID, groupID)
	if err != nil {
		return fmt.Errorf("failed to check ownership: %w", err)
	}
	if isOwner {
		return fmt.Errorf("group owner cannot leave the group, transfer ownership first")
	}

	// Remove member
	if err := s.groupRepo.RemoveMember(ctx, userID, groupID); err != nil {
		return fmt.Errorf("failed to leave group: %w", err)
	}

	return nil
}

// CheckPermission checks if a user has specific permissions in a group
func (s *GroupService) CheckPermission(ctx context.Context, userID, groupID uuid.UUID, permission string) (bool, error) {
	// Get user's role in the group
	role, err := s.GetMemberRole(ctx, userID, groupID)
	if err != nil {
		return false, err
	}

	// Check permissions based on role
	switch permission {
	case "manage_members":
		return role == "owner" || role == "admin", nil
	case "send_messages":
		return role == "owner" || role == "admin" || role == "member", nil
	case "delete_group":
		return role == "owner", nil
	default:
		return false, fmt.Errorf("unknown permission: %s", permission)
	}
}

// GetMemberRole gets a user's role in a specific group
func (s *GroupService) GetMemberRole(ctx context.Context, userID, groupID uuid.UUID) (string, error) {
	// Check if user is the owner
	isOwner, err := s.groupRepo.IsOwner(ctx, userID, groupID)
	if err != nil {
		return "", fmt.Errorf("failed to check ownership: %w", err)
	}
	if isOwner {
		return "owner", nil
	}

	// Get member details
	member, err := s.groupRepo.GetMember(ctx, userID, groupID)
	if err != nil {
		return "", fmt.Errorf("failed to get member: %w", err)
	}
	if member == nil {
		return "", fmt.Errorf("user is not a member of this group")
	}

	return string(member.Role), nil
}