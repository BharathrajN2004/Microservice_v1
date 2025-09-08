package handlers

import (
	"scrapuncle/services/group/service"
	"scrapuncle/shared/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type GroupHandler struct {
	groupService *service.GroupService
}

func NewGroupHandler(groupService *service.GroupService) *GroupHandler {
	return &GroupHandler{
		groupService: groupService,
	}
}

// CreateGroup handles group creation
func (h *GroupHandler) CreateGroup(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	var req service.CreateGroupRequest
	if err = c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	group, err := h.groupService.CreateGroup(c.Context(), userID, &req)
	if err != nil {
		logrus.Errorf("Failed to create group: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create group",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"group": group,
	})
}

// GetGroup retrieves a specific group
func (h *GroupHandler) GetGroup(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	groupIDStr := c.Params("id")
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid group ID",
		})
	}

	group, err := h.groupService.GetGroup(c.Context(), userID, groupID)
	if err != nil {
		logrus.Errorf("Failed to get group: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get group",
		})
	}

	return c.JSON(fiber.Map{
		"group": group,
	})
}

// GetUserGroups retrieves all groups for a user
func (h *GroupHandler) GetUserGroups(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	groups, err := h.groupService.GetUserGroups(c.Context(), userID)
	if err != nil {
		logrus.Errorf("Failed to get user groups: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get groups",
		})
	}

	return c.JSON(fiber.Map{
		"groups": groups,
	})
}

// UpdateGroup handles group updates
func (h *GroupHandler) UpdateGroup(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	groupIDStr := c.Params("id")
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid group ID",
		})
	}

	var req service.UpdateGroupRequest
	if err = c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	group, err := h.groupService.UpdateGroup(c.Context(), userID, groupID, &req)
	if err != nil {
		logrus.Errorf("Failed to update group: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to update group",
		})
	}

	return c.JSON(fiber.Map{
		"group": group,
	})
}

// DeleteGroup handles group deletion
func (h *GroupHandler) DeleteGroup(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	groupIDStr := c.Params("id")
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid group ID",
		})
	}

	if err := h.groupService.DeleteGroup(c.Context(), userID, groupID); err != nil {
		logrus.Errorf("Failed to delete group: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to delete group",
		})
	}

	return c.JSON(fiber.Map{
		"message": "group deleted successfully",
	})
}

// AddMember handles adding a member to a group
func (h *GroupHandler) AddMember(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	groupIDStr := c.Params("id")
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid group ID",
		})
	}

	var req service.AddMemberRequest
	if err = c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	member, err := h.groupService.AddMember(c.Context(), userID, groupID, &req)
	if err != nil {
		logrus.Errorf("Failed to add member: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to add member",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"member": member,
	})
}

// GetMembers retrieves all members of a group
func (h *GroupHandler) GetGroupMembers(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	groupIDStr := c.Params("id")
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid group ID",
		})
	}

	members, err := h.groupService.GetMembers(c.Context(), userID, groupID)
	if err != nil {
		logrus.Errorf("Failed to get members: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get members",
		})
	}

	return c.JSON(fiber.Map{
		"members": members,
	})
}

// UpdateMemberRole handles updating a member's role
func (h *GroupHandler) UpdateMemberRole(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	groupIDStr := c.Params("id")
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid group ID",
		})
	}

	targetUserIDStr := c.Params("userId")
	targetUserID, err := uuid.Parse(targetUserIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}

	var req service.UpdateMemberRoleRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := h.groupService.UpdateMemberRole(c.Context(), userID, groupID, targetUserID, &req); err != nil {
		logrus.Errorf("Failed to update member role: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to update member role",
		})
	}

	return c.JSON(fiber.Map{
		"message": "member role updated successfully",
	})
}

// RemoveMember handles removing a member from a group
func (h *GroupHandler) RemoveMember(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	groupIDStr := c.Params("id")
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid group ID",
		})
	}

	targetUserIDStr := c.Params("userId")
	targetUserID, err := uuid.Parse(targetUserIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}

	if err := h.groupService.RemoveMember(c.Context(), userID, groupID, targetUserID); err != nil {
		logrus.Errorf("Failed to remove member: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to remove member",
		})
	}

	return c.JSON(fiber.Map{
		"message": "member removed successfully",
	})
}

// LeaveGroup handles leaving a group
func (h *GroupHandler) LeaveGroup(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	groupIDStr := c.Params("id")
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid group ID",
		})
	}

	if err := h.groupService.LeaveGroup(c.Context(), userID, groupID); err != nil {
		logrus.Errorf("Failed to leave group: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to leave group",
		})
	}

	return c.JSON(fiber.Map{
		"message": "left group successfully",
	})
}

// SendInvitation handles sending group invitations
func (h *GroupHandler) SendInvitation(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	groupIDStr := c.Params("id")
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid group ID",
		})
	}

	var req service.SendInvitationRequest
	if err = c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	invitation, err := h.groupService.SendInvitation(c.Context(), userID, groupID, &req)
	if err != nil {
		logrus.Errorf("Failed to send invitation: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to send invitation",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"invitation": invitation,
	})
}

// AcceptInvitation handles accepting group invitations
func (h *GroupHandler) AcceptInvitation(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	invitationIDStr := c.Params("invitationId")
	invitationID, err := uuid.Parse(invitationIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid invitation ID",
		})
	}

	if err := h.groupService.AcceptInvitation(c.Context(), userID, invitationID); err != nil {
		logrus.Errorf("Failed to accept invitation: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to accept invitation",
		})
	}

	return c.JSON(fiber.Map{
		"message": "invitation accepted successfully",
	})
}

// DeclineInvitation handles declining group invitations
func (h *GroupHandler) DeclineInvitation(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	invitationIDStr := c.Params("invitationId")
	invitationID, err := uuid.Parse(invitationIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid invitation ID",
		})
	}

	if err := h.groupService.DeclineInvitation(c.Context(), userID, invitationID); err != nil {
		logrus.Errorf("Failed to decline invitation: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to decline invitation",
		})
	}

	return c.JSON(fiber.Map{
		"message": "invitation declined successfully",
	})
}

// CheckPermission handles checking user permissions in a group
func (h *GroupHandler) CheckPermission(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	groupIDStr := c.Params("id")
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid group ID",
		})
	}

	permission := c.Query("permission")
	if permission == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "permission parameter is required",
		})
	}

	hasPermission, err := h.groupService.CheckPermission(c.Context(), userID, groupID, permission)
	if err != nil {
		logrus.Errorf("Failed to check permission: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to check permission",
		})
	}

	return c.JSON(fiber.Map{
		"has_permission": hasPermission,
	})
}

// GetMemberRole retrieves a user's role in a group
func (h *GroupHandler) GetMemberRole(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	groupIDStr := c.Params("id")
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid group ID",
		})
	}

	targetUserIDStr := c.Params("userId")
	targetUserID, err := uuid.Parse(targetUserIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}

	role, err := h.groupService.GetMemberRole(c.Context(), targetUserID, groupID)
	if err != nil {
		logrus.Errorf("Failed to get member role: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get member role",
		})
	}

	return c.JSON(fiber.Map{
		"role": role,
	})
}

// GetUserInvitations retrieves all invitations for a user
func (h *GroupHandler) GetUserInvitations(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil || userID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	// Get status filter from query parameters
	status := c.Query("status", "pending")

	invitations, err := h.groupService.GetUserInvitations(c.Context(), userID, status)
	if err != nil {
		logrus.Errorf("Failed to get user invitations: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get invitations",
		})
	}

	return c.JSON(fiber.Map{
		"invitations": invitations,
	})
}

// HealthCheck returns the health status of the group service
func (h *GroupHandler) HealthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "healthy",
		"service": "group",
	})
}