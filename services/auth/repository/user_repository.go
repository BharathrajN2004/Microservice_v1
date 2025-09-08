package repository

import (
	"context"
	"fmt"

	"scrapuncle/ent"
	"scrapuncle/ent/friendship"
	"scrapuncle/ent/user"
	"scrapuncle/shared/database"

	"github.com/google/uuid"
)

type UserRepository struct {
	db *database.Database
}

func NewUserRepository(db *database.Database) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(ctx context.Context, name, email, passwordHash string) (*ent.User, error) {
	return r.db.Client.User.Create().
		SetName(name).
		SetEmail(email).
		SetPasswordHash(passwordHash).
		Save(ctx)
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*ent.User, error) {
	return r.db.Client.User.Query().
		Where(user.EmailEQ(email)).
		Only(ctx)
}

func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*ent.User, error) {
	return r.db.Client.User.Query().
		Where(user.IDEQ(id)).
		Only(ctx)
}

func (r *UserRepository) UpdateUser(ctx context.Context, id uuid.UUID, name, email string) (*ent.User, error) {
	update := r.db.Client.User.UpdateOneID(id)
	if name != "" {
		update = update.SetName(name)
	}
	if email != "" {
		update = update.SetEmail(email)
	}
	return update.Save(ctx)
}

func (r *UserRepository) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	_, err := r.db.Client.User.UpdateOneID(id).
		SetPasswordHash(passwordHash).
		Save(ctx)
	return err
}

func (r *UserRepository) GetFriends(ctx context.Context, userID uuid.UUID) ([]*ent.User, error) {
	// Get accepted friendships where user is either the requester or the recipient
	friendships, err := r.db.Client.Friendship.Query().
		Where(
			friendship.And(
				friendship.Or(
					friendship.UserIDEQ(userID),
					friendship.FriendIDEQ(userID),
				),
				friendship.StatusEQ(friendship.StatusAccepted),
			),
		).
		WithUser().
		WithFriend().
		All(ctx)

	if err != nil {
		return nil, err
	}

	var friends []*ent.User
	for _, f := range friendships {
		if f.UserID == userID {
			friends = append(friends, f.Edges.Friend)
		} else {
			friends = append(friends, f.Edges.User)
		}
	}

	return friends, nil
}

func (r *UserRepository) SendFriendRequest(ctx context.Context, userID, friendID uuid.UUID) (*ent.Friendship, error) {
	// Check if friendship already exists
	existing, _ := r.db.Client.Friendship.Query().
		Where(
			friendship.Or(
				friendship.And(
					friendship.UserIDEQ(userID),
					friendship.FriendIDEQ(friendID),
				),
				friendship.And(
					friendship.UserIDEQ(friendID),
					friendship.FriendIDEQ(userID),
				),
			),
		).
		Only(ctx)

	if existing != nil {
		return nil, fmt.Errorf("friendship already exists")
	}

	return r.db.Client.Friendship.Create().
		SetUserID(userID).
		SetFriendID(friendID).
		SetStatus(friendship.StatusPending).
		Save(ctx)
}

func (r *UserRepository) AcceptFriendRequest(ctx context.Context, userID, friendID uuid.UUID) error {
	_, err := r.db.Client.Friendship.Update().
		Where(
			friendship.And(
				friendship.UserIDEQ(friendID),
				friendship.FriendIDEQ(userID),
				friendship.StatusEQ(friendship.StatusPending),
			),
		).
		SetStatus(friendship.StatusAccepted).
		Save(ctx)

	return err
}

func (r *UserRepository) RemoveFriend(ctx context.Context, userID, friendID uuid.UUID) error {
	_, err := r.db.Client.Friendship.Delete().
		Where(
			friendship.Or(
				friendship.And(
					friendship.UserIDEQ(userID),
					friendship.FriendIDEQ(friendID),
				),
				friendship.And(
					friendship.UserIDEQ(friendID),
					friendship.FriendIDEQ(userID),
				),
			),
		).
		Exec(ctx)

	return err
}