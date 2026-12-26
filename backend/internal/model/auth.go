package model

import "time"

// User represents a row in the users table.
type User struct {
	IDUsers   uint64    `json:"id_users"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	AvatarURL *string   `json:"avatar_url"`
	Timezone  string    `json:"timezone"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RegisterRequest holds input payload for POST /api/v1/auth/register.
type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email,max=191"`
	Password string `json:"password" validate:"required,min=6,max=72"`
}

// LoginRequest holds input payload for POST /api/v1/auth/login.
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email,max=191"`
	Password string `json:"password" validate:"required"`
}

// AuthUserDTO is the public user object returned in auth responses.
type AuthUserDTO struct {
	IDUsers   uint64  `json:"id_users"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	AvatarURL *string `json:"avatar_url"`
	Timezone  string  `json:"timezone"`
}

// LoginResponseData holds the JWT payload returned by POST /api/v1/auth/login.
type LoginResponseData struct {
	Token     string      `json:"token"`
	TokenType string      `json:"token_type"`
	ExpiresAt time.Time   `json:"expires_at"`
	User      AuthUserDTO `json:"user"`
}

// RegisterUserDTO is the user object returned upon registration.
type RegisterUserDTO struct {
	IDUsers   uint64    `json:"id_users"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	AvatarURL *string   `json:"avatar_url"`
	Timezone  string    `json:"timezone"`
	CreatedAt time.Time `json:"created_at"`
}

// ProfileDTO represents the authenticated user's profile returned by GET/PUT /api/v1/profile.
type ProfileDTO struct {
	IDUsers   uint64    `json:"id_users"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	AvatarURL *string   `json:"avatar_url"`
	Timezone  string    `json:"timezone"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UpdateProfileRequest holds payload for PUT /api/v1/profile.
type UpdateProfileRequest struct {
	Name  string `json:"name" validate:"required,min=2,max=100"`
	Email string `json:"email" validate:"required,email,max=191"`
}

// ChangePasswordRequest holds payload for PUT /api/v1/profile/password.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=6,max=72"`
}

// AvatarResponseData is returned by POST and DELETE /api/v1/profile/avatar.
type AvatarResponseData struct {
	AvatarURL *string `json:"avatar_url"`
}
