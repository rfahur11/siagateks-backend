package services

import (
	"errors"
	"strings"

	"siagateks-backend/models"
	"siagateks-backend/repositories"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrInvalidUserInput      = errors.New("input user tidak valid")
	ErrUserNotFound          = errors.New("user tidak ditemukan")
	ErrUserPhoneAlreadyExist = errors.New("nomor telepon sudah terdaftar")
	ErrInvalidUserRole       = errors.New("role user tidak valid")
)

var allowedRoles = map[string]struct{}{
	"admin":   {},
	"relawan": {},
	"warga":   {},
}

type UserService interface {
	ListUsers() ([]models.User, error)
	GetUserByID(id string) (*models.User, error)
	CreateUser(req models.RegisterRequest) (*models.User, error)
	UpdateUser(id string, req models.RegisterRequest) (*models.User, error)
	UpdateUserRole(id string, role string) (*models.User, error)
	DeleteUser(id string) error
}

type userService struct {
	userRepo repositories.UserRepository
}

func NewUserService(userRepo repositories.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) ListUsers() ([]models.User, error) {
	return s.userRepo.GetAllUsers()
}

func (s *userService) GetUserByID(id string) (*models.User, error) {
	user, err := s.userRepo.GetUserByID(strings.TrimSpace(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return user, nil
}

func (s *userService) CreateUser(req models.RegisterRequest) (*models.User, error) {
	phone := strings.TrimSpace(req.Phone)
	password := strings.TrimSpace(req.Password)
	if phone == "" || password == "" {
		return nil, ErrInvalidUserInput
	}

	role, err := normalizeRole(req.Role)
	if err != nil {
		return nil, err
	}

	existing, err := s.userRepo.GetUserByPhone(phone)
	if err == nil && existing != nil {
		return nil, ErrUserPhoneAlreadyExist
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		ID:       "USR-" + uuid.NewString(),
		Name:     strings.TrimSpace(req.Name),
		Phone:    phone,
		Password: string(hashedPassword),
		Role:     role,
	}

	if err := s.userRepo.CreateUser(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) UpdateUser(id string, req models.RegisterRequest) (*models.User, error) {
	user, err := s.userRepo.GetUserByID(strings.TrimSpace(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	if strings.TrimSpace(req.Phone) != "" {
		nextPhone := strings.TrimSpace(req.Phone)
		if nextPhone != user.Phone {
			existing, lookupErr := s.userRepo.GetUserByPhone(nextPhone)
			if lookupErr == nil && existing != nil && existing.ID != user.ID {
				return nil, ErrUserPhoneAlreadyExist
			}
			if lookupErr != nil && !errors.Is(lookupErr, gorm.ErrRecordNotFound) {
				return nil, lookupErr
			}
		}
		user.Phone = nextPhone
	}

	if strings.TrimSpace(req.Name) != "" {
		user.Name = strings.TrimSpace(req.Name)
	}

	if strings.TrimSpace(req.Role) != "" {
		role, roleErr := normalizeRole(req.Role)
		if roleErr != nil {
			return nil, roleErr
		}
		user.Role = role
	}

	if strings.TrimSpace(req.Password) != "" {
		hashedPassword, hashErr := bcrypt.GenerateFromPassword([]byte(strings.TrimSpace(req.Password)), bcrypt.DefaultCost)
		if hashErr != nil {
			return nil, hashErr
		}
		user.Password = string(hashedPassword)
	}

	if err := s.userRepo.UpdateUser(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) UpdateUserRole(id string, role string) (*models.User, error) {
	user, err := s.userRepo.GetUserByID(strings.TrimSpace(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	normalizedRole, err := normalizeRole(role)
	if err != nil {
		return nil, err
	}
	user.Role = normalizedRole

	if err := s.userRepo.UpdateUser(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) DeleteUser(id string) error {
	_, err := s.userRepo.GetUserByID(strings.TrimSpace(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	return s.userRepo.DeleteUserByID(strings.TrimSpace(id))
}

func normalizeRole(role string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(role))
	if normalized == "" {
		normalized = "warga"
	}

	if _, ok := allowedRoles[normalized]; !ok {
		return "", ErrInvalidUserRole
	}

	return normalized, nil
}
