package services

import (
	"errors"
	"strings"
	"time"

	"siagateks-backend/models"
	"siagateks-backend/repositories"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrPhoneAlreadyRegistered = errors.New("nomor telepon sudah terdaftar")
	ErrInvalidCredentials     = errors.New("phone atau password tidak valid")
	ErrInvalidAuthInput       = errors.New("phone dan password wajib diisi")
)

type AuthService interface {
	Register(req models.RegisterRequest) (*models.AuthUser, error)
	Login(req models.LoginRequest) (*models.AuthResponse, error)
}

type authService struct {
	userRepo repositories.UserRepository
	jwtKey   []byte
}

func NewAuthService(userRepo repositories.UserRepository, jwtSecret string) AuthService {
	return &authService{
		userRepo: userRepo,
		jwtKey:   []byte(jwtSecret),
	}
}

func (s *authService) Register(req models.RegisterRequest) (*models.AuthUser, error) {
	phone := strings.TrimSpace(req.Phone)
	password := strings.TrimSpace(req.Password)
	if phone == "" || password == "" {
		return nil, ErrInvalidAuthInput
	}

	existing, err := s.userRepo.GetUserByPhone(phone)
	if err == nil && existing != nil {
		return nil, ErrPhoneAlreadyRegistered
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	role := strings.TrimSpace(req.Role)
	if role == "" {
		role = "warga"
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

	return &models.AuthUser{
		ID:    user.ID,
		Name:  user.Name,
		Phone: user.Phone,
		Role:  user.Role,
	}, nil
}

func (s *authService) Login(req models.LoginRequest) (*models.AuthResponse, error) {
	phone := strings.TrimSpace(req.Phone)
	password := strings.TrimSpace(req.Password)
	if phone == "" || password == "" {
		return nil, ErrInvalidAuthInput
	}

	user, err := s.userRepo.GetUserByPhone(phone)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	claims := jwt.MapClaims{
		"sub":   user.ID,
		"phone": user.Phone,
		"role":  user.Role,
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
		"iat":   time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.jwtKey)
	if err != nil {
		return nil, err
	}

	return &models.AuthResponse{
		Token: tokenString,
		User: models.AuthUser{
			ID:    user.ID,
			Name:  user.Name,
			Phone: user.Phone,
			Role:  user.Role,
		},
	}, nil
}
