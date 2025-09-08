package handlers

import (
	"scrapuncle/services/auth/service"
	"scrapuncle/shared/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req service.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		logrus.Errorf("Failed to parse register request: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	response, err := h.authService.Register(c.Context(), &req)
	if err != nil {
		logrus.Errorf("Registration failed: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	logrus.Infof("User registered successfully: %s", req.Email)
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "User registered successfully",
		"data":    response,
	})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req service.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		logrus.Errorf("Failed to parse login request: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	response, err := h.authService.Login(c.Context(), &req)
	if err != nil {
		logrus.Errorf("Login failed: %v", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	logrus.Infof("User logged in successfully: %s", req.Email)
	return c.JSON(fiber.Map{
		"message": "Login successful",
		"data":    response,
	})
}

func (h *AuthHandler) GetProfile(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	profile, err := h.authService.GetProfile(c.Context(), userID)
	if err != nil {
		logrus.Errorf("Failed to get profile: %v", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"data": profile,
	})
}

func (h *AuthHandler) UpdateProfile(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	var req service.UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		logrus.Errorf("Failed to parse update profile request: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	profile, err := h.authService.UpdateProfile(c.Context(), userID, &req)
	if err != nil {
		logrus.Errorf("Failed to update profile: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	logrus.Infof("Profile updated successfully for user: %s", userID)
	return c.JSON(fiber.Map{
		"message": "Profile updated successfully",
		"data":    profile,
	})
}

func (h *AuthHandler) ChangePassword(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	var req service.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		logrus.Errorf("Failed to parse change password request: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := h.authService.ChangePassword(c.Context(), userID, &req); err != nil {
		logrus.Errorf("Failed to change password: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	logrus.Infof("Password changed successfully for user: %s", userID)
	return c.JSON(fiber.Map{
		"message": "Password changed successfully",
	})
}

func (h *AuthHandler) GetFriends(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	friends, err := h.authService.GetFriends(c.Context(), userID)
	if err != nil {
		logrus.Errorf("Failed to get friends: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"data": friends,
	})
}

func (h *AuthHandler) SendFriendRequest(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	var req service.FriendRequestRequest
	if err := c.BodyParser(&req); err != nil {
		logrus.Errorf("Failed to parse friend request: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := h.authService.SendFriendRequest(c.Context(), userID, &req); err != nil {
		logrus.Errorf("Failed to send friend request: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	logrus.Infof("Friend request sent from %s to %s", userID, req.FriendEmail)
	return c.JSON(fiber.Map{
		"message": "Friend request sent successfully",
	})
}

func (h *AuthHandler) AcceptFriendRequest(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	var req service.FriendRequestRequest
	if err := c.BodyParser(&req); err != nil {
		logrus.Errorf("Failed to parse accept friend request: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := h.authService.AcceptFriendRequest(c.Context(), userID, &req); err != nil {
		logrus.Errorf("Failed to accept friend request: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	logrus.Infof("Friend request accepted by %s from %s", userID, req.FriendEmail)
	return c.JSON(fiber.Map{
		"message": "Friend request accepted successfully",
	})
}

func (h *AuthHandler) RemoveFriend(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	friendIDStr := c.Params("friendId")
	friendID, err := uuid.Parse(friendIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid friend ID",
		})
	}

	if err := h.authService.RemoveFriend(c.Context(), userID, friendID); err != nil {
		logrus.Errorf("Failed to remove friend: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	logrus.Infof("Friend removed: %s removed %s", userID, friendID)
	return c.JSON(fiber.Map{
		"message": "Friend removed successfully",
	})
}