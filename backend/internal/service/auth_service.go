package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"gofinance/internal/database"
	"gofinance/internal/model"
	"gofinance/internal/repository"
	"gofinance/internal/timezone"
)

// AccessTokenClaims stores GoFinance JWT claims.
type AccessTokenClaims struct {
	IDUsers uint64 `json:"id_users"`
	Email   string `json:"email"`
	jwt.RegisteredClaims
}

// AuthService manages user registration, authentication, and JWT issuance.
type AuthService struct {
	db              *sql.DB
	userRepo        *repository.UserRepository
	walletRepo      *repository.WalletRepository
	defaultTimezone string
	jwtSecret       []byte
	jwtTTL          time.Duration
	now             func() time.Time
}

// NewAuthService constructs an AuthService.
func NewAuthService(
	db *sql.DB,
	userRepo *repository.UserRepository,
	walletRepo *repository.WalletRepository,
	defaultTimezone string,
	jwtSecret string,
	jwtTTL time.Duration,
) *AuthService {
	tz := strings.TrimSpace(defaultTimezone)
	if tz == "" {
		tz = "Asia/Jakarta"
	}
	if jwtTTL <= 0 {
		jwtTTL = 168 * time.Hour
	}
	return &AuthService{
		db:              db,
		userRepo:        userRepo,
		walletRepo:      walletRepo,
		defaultTimezone: tz,
		jwtSecret:       []byte(jwtSecret),
		jwtTTL:          jwtTTL,
		now:             time.Now,
	}
}

// Register creates a new user with a bcrypt-hashed password and an initial zero-balance wallet in one transaction.
func (s *AuthService) Register(ctx context.Context, req model.RegisterRequest, rawTimezone string) (*model.RegisterUserDTO, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	name := strings.TrimSpace(req.Name)

	existing, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("check existing user: %w", err)
	}
	if existing != nil {
		return nil, ErrEmailAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	tz := s.resolveTimezoneName(rawTimezone)
	now := s.now().UTC()

	var createdID uint64
	err = database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		idUsers, err := s.userRepo.CreateUser(ctx, tx, &model.User{
			Name:      name,
			Email:     email,
			Password:  string(hashedPassword),
			Timezone:  tz,
			CreatedAt: now,
			UpdatedAt: now,
		})
		if err != nil {
			if errors.Is(err, repository.ErrDuplicateEmail) {
				return ErrEmailAlreadyExists
			}
			return err
		}

		if _, err := s.walletRepo.CreateInitialWallet(ctx, tx, idUsers, now); err != nil {
			return err
		}

		createdID = idUsers
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &model.RegisterUserDTO{
		IDUsers:   createdID,
		Name:      name,
		Email:     email,
		Timezone:  tz,
		CreatedAt: now,
	}, nil
}

// Login verifies user credentials and returns a signed HS256 JWT token.
func (s *AuthService) Login(ctx context.Context, req model.LoginRequest, rawTimezone string) (*model.LoginResponseData, error) {
	if len(s.jwtSecret) == 0 {
		return nil, errors.New("jwt secret is not configured")
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	now := s.now().UTC()
	activeTZ := user.Timezone
	if resolvedTZ, ok := timezone.IsValid(rawTimezone); ok && resolvedTZ != user.Timezone {
		if err := s.userRepo.UpdateTimezone(ctx, user.IDUsers, resolvedTZ, now); err != nil {
			return nil, fmt.Errorf("sync user timezone: %w", err)
		}
		activeTZ = resolvedTZ
	}

	expiresAt := now.Add(s.jwtTTL)
	claims := AccessTokenClaims{
		IDUsers: user.IDUsers,
		Email:   user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("sign jwt token: %w", err)
	}

	return &model.LoginResponseData{
		Token:     signedToken,
		TokenType: "Bearer",
		ExpiresAt: expiresAt,
		User: model.AuthUserDTO{
			IDUsers:   user.IDUsers,
			Name:      user.Name,
			Email:     user.Email,
			AvatarURL: user.AvatarURL,
			Timezone:  activeTZ,
		},
	}, nil
}

// ParseToken validates an HS256 JWT token string and returns its claims.
func (s *AuthService) ParseToken(tokenString string) (*AccessTokenClaims, error) {
	if len(s.jwtSecret) == 0 {
		return nil, errors.New("jwt secret is not configured")
	}

	claims := &AccessTokenClaims{}
	parsed, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			return s.jwtSecret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithTimeFunc(s.now),
	)
	if err != nil || !parsed.Valid || claims.IDUsers == 0 {
		return nil, ErrUnauthorized
	}

	return claims, nil
}

// VerifyAccessToken validates a bearer token and extracts the authenticated user ID.
func (s *AuthService) VerifyAccessToken(tokenString string) (uint64, error) {
	claims, err := s.ParseToken(tokenString)
	if err != nil {
		return 0, err
	}
	return claims.IDUsers, nil
}

func (s *AuthService) resolveTimezoneName(raw string) string {
	_, tz := timezone.ResolveWithDefault(raw, s.defaultTimezone)
	return tz
}
