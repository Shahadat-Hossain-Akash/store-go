package service

import (
	"context"
	"store-go/internal/domain"
	"store-go/util"

	"github.com/google/uuid"
)

type UserService struct {
	userRepo domain.UserRepository
}

func NewUserService(userRepo domain.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) CreateUser(ctx context.Context, user *domain.User) error {
	if user.ID == "" {
		user.ID = uuid.NewString()
	}

	hashPassword, err := util.HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashPassword

	return s.userRepo.Create(ctx, user)
}
func (s *UserService) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, id)
}
func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	return s.userRepo.GetByEmail(ctx, email)
}
func (s *UserService) ListUsers(ctx context.Context) ([]domain.User, error) {
	return s.userRepo.List(ctx)
}
func (s *UserService) UpdateUser(ctx context.Context, user *domain.User) error {
	existingUser, err := s.userRepo.GetByID(ctx, user.ID)
	if err != nil {
		return err
	}
	if user.Email == "" {
		user.Email = existingUser.Email
	}
	if user.Name == "" {
		user.Name = existingUser.Name
	}

	switch user.Password {
	case "":
		user.Password = existingUser.Password
	default:
		hashedPassword, err := util.HashPassword(user.Password)
		if err != nil {
			return err
		}
		user.Password = hashedPassword
	}

	return s.userRepo.Update(ctx, user)
}
func (s *UserService) DeleteUser(ctx context.Context, id string) error {
	return s.userRepo.Delete(ctx, id)
}

func (s *UserService) GetUserRole(ctx context.Context, userID string) ([]domain.Role, error) {
	return s.userRepo.GetRoles(ctx, userID)
}

func (s *UserService) AssignUserRole(ctx context.Context, userID string, roleID string) error {
	return s.userRepo.AssignRole(ctx, userID, roleID)
}

func (s *UserService) RemoveUserRole(ctx context.Context, userID string, roleID string) error {
	return s.userRepo.RemoveRole(ctx, userID, roleID)
}

func (s *UserService) CreateSession(ctx context.Context, session *domain.Session) (*domain.Session, error) {
	return s.userRepo.CreateSession(ctx, session)
}

func (s *UserService) GetSession(ctx context.Context, sessionID string) (*domain.Session, error) {
	return s.userRepo.GetSession(ctx, sessionID)
}
func (s *UserService) RevokeSession(ctx context.Context, sessionID string) error {
	return s.userRepo.RevokeSession(ctx, sessionID)
}
func (s *UserService) DeleteSession(ctx context.Context, sessionID string) error {
	return s.userRepo.DeleteSession(ctx, sessionID)
}
