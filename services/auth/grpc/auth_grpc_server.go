package grpc

import (
	"context"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	pb "scrapuncle/generated/auth/proto/auth"
	"scrapuncle/services/auth/repository"
	"scrapuncle/shared/config"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// AuthGRPCServer implements the gRPC server for Auth service
type AuthGRPCServer struct {
	pb.UnimplementedAuthServiceServer
	userRepo *repository.UserRepository
	config   *config.Config
}

// NewAuthGRPCServer creates a new Auth gRPC server
func NewAuthGRPCServer(userRepo *repository.UserRepository, config *config.Config) *AuthGRPCServer {
	return &AuthGRPCServer{
		userRepo: userRepo,
		config:   config,
	}
}

// ValidateToken validates a JWT token and returns user information
func (s *AuthGRPCServer) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
	if req.Token == "" {
		return &pb.ValidateTokenResponse{
			Valid: false,
			Error: "token is required",
		}, nil
	}

	// Parse and validate JWT token
	token, err := jwt.Parse(req.Token, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.JWTSecret), nil
	})

	if err != nil {
		return &pb.ValidateTokenResponse{
			Valid: false,
			Error: "invalid token: " + err.Error(),
		}, nil
	}

	if !token.Valid {
		return &pb.ValidateTokenResponse{
			Valid: false,
			Error: "token is not valid",
		}, nil
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return &pb.ValidateTokenResponse{
			Valid: false,
			Error: "invalid token claims",
		}, nil
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		return &pb.ValidateTokenResponse{
			Valid: false,
			Error: "user_id not found in token",
		}, nil
	}

	email, ok := claims["email"].(string)
	if !ok {
		return &pb.ValidateTokenResponse{
			Valid: false,
			Error: "email not found in token",
		}, nil
	}

	return &pb.ValidateTokenResponse{
		Valid:  true,
		UserId: userID,
		Email:  email,
	}, nil
}

// GetUser retrieves a user by ID
func (s *AuthGRPCServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	if req.UserId == "" {
		return &pb.GetUserResponse{
			Error: "user_id is required",
		}, nil
	}

	// Validate UUID format
	if _, err := uuid.Parse(req.UserId); err != nil {
		return &pb.GetUserResponse{
			Error: "invalid user_id format",
		}, nil
	}

	// Parse user ID
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.GetUserResponse{
			Error: "invalid user_id format",
		}, nil
	}

	// Get user from repository
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return &pb.GetUserResponse{
			Error: "user not found: " + err.Error(),
		}, nil
	}

	return &pb.GetUserResponse{
		User: &pb.User{
			Id:        user.ID.String(),
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: timestamppb.New(user.CreatedAt),
			UpdatedAt: timestamppb.New(user.UpdatedAt),
			IsActive:  user.IsActive,
		},
	}, nil
}

// GetUsers retrieves multiple users by their IDs
func (s *AuthGRPCServer) GetUsers(ctx context.Context, req *pb.GetUsersRequest) (*pb.GetUsersResponse, error) {
	if len(req.UserIds) == 0 {
		return &pb.GetUsersResponse{
			Error: "user_ids are required",
		}, nil
	}

	// Get users one by one (since GetUsersByIDs doesn't exist)
	var pbUsers []*pb.User
	for _, userIdStr := range req.UserIds {
		userID, err := uuid.Parse(userIdStr)
		if err != nil {
			continue // Skip invalid UUIDs
		}
		
		user, err := s.userRepo.GetUserByID(ctx, userID)
		if err != nil {
			continue // Skip users that don't exist
		}
		
		pbUsers = append(pbUsers, &pb.User{
			Id:        user.ID.String(),
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: timestamppb.New(user.CreatedAt),
			UpdatedAt: timestamppb.New(user.UpdatedAt),
			IsActive:  user.IsActive,
		})
	}

	return &pb.GetUsersResponse{
		Users: pbUsers,
	}, nil
}

// AreFriends checks if two users are friends (placeholder implementation)
func (s *AuthGRPCServer) AreFriends(ctx context.Context, req *pb.AreFriendsRequest) (*pb.AreFriendsResponse, error) {
	if req.UserId == "" || req.FriendId == "" {
		return &pb.AreFriendsResponse{
			Error: "user_id and friend_id are required",
		}, nil
	}

	// Validate UUID formats
	if _, err := uuid.Parse(req.UserId); err != nil {
		return &pb.AreFriendsResponse{
			Error: "invalid user_id format",
		}, nil
	}
	if _, err := uuid.Parse(req.FriendId); err != nil {
		return &pb.AreFriendsResponse{
			Error: "invalid friend_id format",
		}, nil
	}

	// TODO: Implement friendship checking when friendship functionality is added
	// For now, return false as friendship feature is not implemented
	return &pb.AreFriendsResponse{
		AreFriends: false,
	}, nil
}

// GetUserFriends retrieves a user's friends list (placeholder implementation)
func (s *AuthGRPCServer) GetUserFriends(ctx context.Context, req *pb.GetUserFriendsRequest) (*pb.GetUserFriendsResponse, error) {
	if req.UserId == "" {
		return &pb.GetUserFriendsResponse{
			Error: "user_id is required",
		}, nil
	}

	// Validate UUID format
	if _, err := uuid.Parse(req.UserId); err != nil {
		return &pb.GetUserFriendsResponse{
			Error: "invalid user_id format",
		}, nil
	}

	// TODO: Implement friends retrieval when friendship functionality is added
	// For now, return empty friends list as friendship feature is not implemented
	return &pb.GetUserFriendsResponse{
		Friends: []*pb.User{},
	}, nil
}