package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/AndreyBeloborodov/textlab/users"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidRequest     = errors.New("invalid request")
)

type AuthResult struct {
	User         users.User
	AccessToken  string
	ExpiresAt    time.Time
	RefreshToken string
}

type RefreshResult struct {
	AccessToken  string
	ExpiresAt    time.Time
	RefreshToken string
}

type Service interface {
	Register(login, password string) (AuthResult, error)
	Login(login, password string) (AuthResult, error)
	Refresh(refreshToken string) (RefreshResult, error)
	Logout(refreshToken string) error
}

type service struct {
	users             users.Service
	passwordHasher    PasswordHasher
	tokenManager      TokenManager
	refreshRepository RefreshRepository
	refreshTTL        time.Duration
}

func NewService(
	userService users.Service,
	passwordHasher PasswordHasher,
	tokenManager TokenManager,
	refreshRepository RefreshRepository,
	refreshTTL time.Duration,
) Service {
	return &service{
		users:             userService,
		passwordHasher:    passwordHasher,
		tokenManager:      tokenManager,
		refreshRepository: refreshRepository,
		refreshTTL:        refreshTTL,
	}
}

func (s *service) Register(
	login, password string,
) (AuthResult, error) {
	login = strings.TrimSpace(login)

	if login == "" || password == "" {
		return AuthResult{}, ErrInvalidRequest
	}

	passwordHash, err := s.passwordHasher.Hash(password)
	if err != nil {
		return AuthResult{}, err
	}

	user, err := s.users.Create(login, passwordHash)
	if err != nil {
		return AuthResult{}, err
	}

	accessToken, expiresAt, refreshToken, err := s.issueTokens(user.ID)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		User:         user,
		AccessToken:  accessToken,
		ExpiresAt:    expiresAt,
		RefreshToken: refreshToken,
	}, nil
}

func (s *service) Login(
	login, password string,
) (AuthResult, error) {
	login = strings.TrimSpace(login)

	if login == "" || password == "" {
		return AuthResult{}, ErrInvalidCredentials
	}

	credentials, err := s.users.GetByLogin(login)
	if err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}

	if err = s.passwordHasher.Compare(
		password,
		credentials.PasswordHash,
	); err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}

	accessToken, expiresAt, refreshToken, err := s.issueTokens(
		credentials.User.ID,
	)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		User:         credentials.User,
		AccessToken:  accessToken,
		ExpiresAt:    expiresAt,
		RefreshToken: refreshToken,
	}, nil
}

func (s *service) Refresh(
	refreshToken string,
) (RefreshResult, error) {
	if refreshToken == "" {
		return RefreshResult{}, ErrRefreshTokenInvalid
	}

	userID, err := s.refreshRepository.Consume(
		hashRefreshToken(refreshToken),
		time.Now(),
	)
	if err != nil {
		return RefreshResult{}, ErrRefreshTokenInvalid
	}

	if _, err = s.users.Get(userID); err != nil {
		return RefreshResult{}, ErrRefreshTokenInvalid
	}

	accessToken, expiresAt, newRefreshToken, err := s.issueTokens(userID)
	if err != nil {
		return RefreshResult{}, err
	}

	return RefreshResult{
		AccessToken:  accessToken,
		ExpiresAt:    expiresAt,
		RefreshToken: newRefreshToken,
	}, nil
}

func (s *service) Logout(refreshToken string) error {
	if refreshToken == "" {
		return ErrRefreshTokenInvalid
	}

	_, err := s.refreshRepository.Consume(
		hashRefreshToken(refreshToken),
		time.Now(),
	)
	if err != nil {
		return ErrRefreshTokenInvalid
	}

	return nil
}

func (s *service) issueTokens(
	userID int,
) (string, time.Time, string, error) {
	accessToken, expiresAt, err := s.tokenManager.CreateAccessToken(userID)
	if err != nil {
		return "", time.Time{}, "", err
	}

	refreshToken, err := generateRefreshToken()
	if err != nil {
		return "", time.Time{}, "", err
	}

	err = s.refreshRepository.Create(refreshRecord{
		TokenHash: hashRefreshToken(refreshToken),
		UserID:    userID,
		ExpiresAt: time.Now().Add(s.refreshTTL),
	})
	if err != nil {
		return "", time.Time{}, "", err
	}

	return accessToken, expiresAt, refreshToken, nil
}

func generateRefreshToken() (string, error) {
	randomBytes := make([]byte, 32)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(randomBytes), nil
}

func hashRefreshToken(token string) string {
	hash := sha256.Sum256([]byte(token))

	return base64.RawURLEncoding.EncodeToString(hash[:])
}
