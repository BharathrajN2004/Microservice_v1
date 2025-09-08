package grpc

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pb "scrapuncle/generated/group/proto/group"
	"scrapuncle/services/group/repository"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// GroupGRPCServer implements the gRPC server for Group service
type GroupGRPCServer struct {
	pb.UnimplementedGroupServiceServer
	groupRepo *repository.GroupRepository
}

// NewGroupGRPCServer creates a new Group gRPC server
func NewGroupGRPCServer(groupRepo *repository.GroupRepository) *GroupGRPCServer {
	return &GroupGRPCServer{
		groupRepo: groupRepo,
	}
}

// GetGroup retrieves a group by ID
func (s *GroupGRPCServer) GetGroup(ctx context.Context, req *pb.GetGroupRequest) (*pb.GetGroupResponse, error) {
	if req.GroupId == "" {
		return &pb.GetGroupResponse{
			Error: "group_id is required",
		}, nil
	}

	// Validate UUID format
	if _, err := uuid.Parse(req.GroupId); err != nil {
		return &pb.GetGroupResponse{
			Error: "invalid group_id format",
		}, nil
	}

	// Parse UUID
	groupID, _ := uuid.Parse(req.GroupId)

	// Get group from repository
	group, err := s.groupRepo.GetGroupByID(ctx, groupID)
	if err != nil {
		return &pb.GetGroupResponse{
			Error: "group not found: " + err.Error(),
		}, nil
	}

	// Get member count
	memberCount, err := s.groupRepo.GetGroupMemberCount(ctx, groupID)
	if err != nil {
		memberCount = 0 // Default to 0 if error
	}

	return &pb.GetGroupResponse{
		Group: &pb.Group{
			Id:          group.ID.String(),
			Name:        group.Name,
			Description: group.Description,
			OwnerId:     group.OwnerID.String(),
			CreatedAt:   timestamppb.New(group.CreatedAt),
			UpdatedAt:   timestamppb.New(group.UpdatedAt),
			IsActive:    group.IsActive,
			MemberCount: int32(memberCount),
		},
	}, nil
}

// GetGroups retrieves multiple groups by their IDs
func (s *GroupGRPCServer) GetGroups(ctx context.Context, req *pb.GetGroupsRequest) (*pb.GetGroupsResponse, error) {
	if len(req.GroupIds) == 0 {
		return &pb.GetGroupsResponse{
			Error: "group_ids are required",
		}, nil
	}

	// Validate UUID formats
	for _, groupID := range req.GroupIds {
		if _, err := uuid.Parse(groupID); err != nil {
			return &pb.GetGroupsResponse{
				Error: fmt.Sprintf("invalid group_id format: %s", groupID),
			}, nil
		}
	}

	// Parse group IDs
	groupIDs := make([]uuid.UUID, len(req.GroupIds))
	for i, groupIDStr := range req.GroupIds {
		groupID, err := uuid.Parse(groupIDStr)
		if err != nil {
			return &pb.GetGroupsResponse{
				Error: fmt.Sprintf("invalid group_id format: %s", groupIDStr),
			}, nil
		}
		groupIDs[i] = groupID
	}

	// Get groups from repository
	groups, err := s.groupRepo.GetGroupsByIDs(ctx, groupIDs)
	if err != nil {
		return &pb.GetGroupsResponse{
			Error: "failed to get groups: " + err.Error(),
		}, nil
	}

	// Convert to protobuf groups
	pbGroups := make([]*pb.Group, len(groups))
	for i, group := range groups {
		// Get member count for each group
		memberCount, err := s.groupRepo.GetGroupMemberCount(ctx, group.ID)
		if err != nil {
			memberCount = 0 // Default to 0 if error
		}

		description := group.Description

		pbGroups[i] = &pb.Group{
			Id:          group.ID.String(),
			Name:        group.Name,
			Description: description,
			OwnerId:     group.OwnerID.String(),
			CreatedAt:   timestamppb.New(group.CreatedAt),
			UpdatedAt:   timestamppb.New(group.UpdatedAt),
			IsActive:    group.IsActive,
			MemberCount: int32(memberCount),
		}
	}

	return &pb.GetGroupsResponse{
		Groups: pbGroups,
	}, nil
}

// GetUserGroups retrieves groups that a user is a member of
func (s *GroupGRPCServer) GetUserGroups(ctx context.Context, req *pb.GetUserGroupsRequest) (*pb.GetUserGroupsResponse, error) {
	if req.UserId == "" {
		return &pb.GetUserGroupsResponse{
			Error: "user_id is required",
		}, nil
	}

	// Parse user ID
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.GetUserGroupsResponse{
			Error: "invalid user_id format",
		}, nil
	}

	// Get user's groups
	groups, err := s.groupRepo.GetUserGroups(ctx, userID)
	if err != nil {
		return &pb.GetUserGroupsResponse{
			Error: "failed to get user groups: " + err.Error(),
		}, nil
	}

	// Convert to protobuf groups
	pbGroups := make([]*pb.Group, len(groups))
	for i, group := range groups {
		// Get member count for each group
		memberCount, err := s.groupRepo.GetGroupMemberCount(ctx, group.ID)
		if err != nil {
			memberCount = 0 // Default to 0 if error
		}

		pbGroups[i] = &pb.Group{
			Id:          group.ID.String(),
			Name:        group.Name,
			Description: group.Description,
			OwnerId:     group.OwnerID.String(),
			CreatedAt:   timestamppb.New(group.CreatedAt),
			UpdatedAt:   timestamppb.New(group.UpdatedAt),
			IsActive:    group.IsActive,
			MemberCount: int32(memberCount),
		}
	}

	return &pb.GetUserGroupsResponse{
		Groups: pbGroups,
	}, nil
}

// IsGroupMember checks if a user is a member of a group
func (s *GroupGRPCServer) IsGroupMember(ctx context.Context, req *pb.IsGroupMemberRequest) (*pb.IsGroupMemberResponse, error) {
	if req.GroupId == "" || req.UserId == "" {
		return &pb.IsGroupMemberResponse{
			Error: "group_id and user_id are required",
		}, nil
	}

	// Validate UUID formats
	if _, err := uuid.Parse(req.GroupId); err != nil {
		return &pb.IsGroupMemberResponse{
			Error: "invalid group_id format",
		}, nil
	}
	if _, err := uuid.Parse(req.UserId); err != nil {
		return &pb.IsGroupMemberResponse{
			Error: "invalid user_id format",
		}, nil
	}

	// Parse UUIDs
	groupID, _ := uuid.Parse(req.GroupId)
	userID, _ := uuid.Parse(req.UserId)

	// Check membership
	isMember, err := s.groupRepo.IsGroupMember(ctx, userID, groupID)
	if err != nil {
		return &pb.IsGroupMemberResponse{
			Error: "failed to check membership: " + err.Error(),
		}, nil
	}

	return &pb.IsGroupMemberResponse{
		IsMember: isMember,
	}, nil
}

// GetGroupMembers retrieves all members of a group
func (s *GroupGRPCServer) GetGroupMembers(ctx context.Context, req *pb.GetGroupMembersRequest) (*pb.GetGroupMembersResponse, error) {
	if req.GroupId == "" {
		return &pb.GetGroupMembersResponse{
			Error: "group_id is required",
		}, nil
	}

	// Validate UUID format
	if _, err := uuid.Parse(req.GroupId); err != nil {
		return &pb.GetGroupMembersResponse{
			Error: "invalid group_id format",
		}, nil
	}

	// Parse UUID
	groupID, _ := uuid.Parse(req.GroupId)

	// Get group members
	members, err := s.groupRepo.GetGroupMembers(ctx, groupID)
	if err != nil {
		return &pb.GetGroupMembersResponse{
			Error: "failed to get group members: " + err.Error(),
		}, nil
	}

	// Convert to protobuf members
	pbMembers := make([]*pb.GroupMember, len(members))
	for i, member := range members {
		pbMembers[i] = &pb.GroupMember{
			Id:       member.ID.String(),
			UserId:   member.UserID.String(),
			GroupId:  member.GroupID.String(),
			Role:     string(member.Role),
			JoinedAt: timestamppb.New(member.JoinedAt),
			UpdatedAt: timestamppb.New(member.UpdatedAt),
			IsActive: member.IsActive,
			// Note: User details would need to be fetched separately
			// or included in the repository method
		}
	}

	return &pb.GetGroupMembersResponse{
		Members: pbMembers,
	}, nil
}

// GetUserRole retrieves a user's role in a specific group
func (s *GroupGRPCServer) GetUserRole(ctx context.Context, req *pb.GetUserRoleRequest) (*pb.GetUserRoleResponse, error) {
	if req.GroupId == "" || req.UserId == "" {
		return &pb.GetUserRoleResponse{
			Error: "group_id and user_id are required",
		}, nil
	}

	// Validate UUID formats
	if _, err := uuid.Parse(req.GroupId); err != nil {
		return &pb.GetUserRoleResponse{
			Error: "invalid group_id format",
		}, nil
	}
	if _, err := uuid.Parse(req.UserId); err != nil {
		return &pb.GetUserRoleResponse{
			Error: "invalid user_id format",
		}, nil
	}

	// Parse UUIDs
	groupID, _ := uuid.Parse(req.GroupId)
	userID, _ := uuid.Parse(req.UserId)

	// Get user's role
	role, err := s.groupRepo.GetUserRole(ctx, userID, groupID)
	if err != nil {
		return &pb.GetUserRoleResponse{
			Error: "failed to get user role: " + err.Error(),
		}, nil
	}

	return &pb.GetUserRoleResponse{
		Role: role,
	}, nil
}

// HasPermission checks if a user has a specific permission in a group
func (s *GroupGRPCServer) HasPermission(ctx context.Context, req *pb.HasPermissionRequest) (*pb.HasPermissionResponse, error) {
	if req.GroupId == "" || req.UserId == "" || req.Permission == "" {
		return &pb.HasPermissionResponse{
			Error: "group_id, user_id, and permission are required",
		}, nil
	}

	// Validate UUID formats
	if _, err := uuid.Parse(req.GroupId); err != nil {
		return &pb.HasPermissionResponse{
			Error: "invalid group_id format",
		}, nil
	}
	if _, err := uuid.Parse(req.UserId); err != nil {
		return &pb.HasPermissionResponse{
			Error: "invalid user_id format",
		}, nil
	}

	// Parse UUIDs
	groupID, _ := uuid.Parse(req.GroupId)
	userID, _ := uuid.Parse(req.UserId)

	// Get user's role first
	role, err := s.groupRepo.GetUserRole(ctx, userID, groupID)
	if err != nil {
		return &pb.HasPermissionResponse{
			Error: "failed to get user role: " + err.Error(),
		}, nil
	}

	// Check permission based on role and requested permission
	hasPermission := s.checkRolePermission(role, req.Permission)

	return &pb.HasPermissionResponse{
		HasPermission: hasPermission,
	}, nil
}

// checkRolePermission checks if a role has a specific permission
func (s *GroupGRPCServer) checkRolePermission(role, permission string) bool {
	// Define role-based permissions
	permissions := map[string][]string{
		"owner": {
			"send_message", "add_member", "remove_member", "update_group",
			"delete_group", "manage_roles", "send_invitation",
		},
		"collaborator": {
			"send_message", "add_member", "send_invitation",
		},
		"participant": {
			"send_message",
		},
		"view_only": {
			// No permissions for view_only role
		},
	}

	rolePermissions, exists := permissions[role]
	if !exists {
		return false
	}

	for _, perm := range rolePermissions {
		if perm == permission {
			return true
		}
	}

	return false
}