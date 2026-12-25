package model

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateStruct_RegisterRequest(t *testing.T) {
	t.Run("valid payload", func(t *testing.T) {
		errs := ValidateStruct(RegisterRequest{
			Name:     "Budi Santoso",
			Email:    "budi@example.com",
			Password: "password123",
		})
		assert.Nil(t, errs)
	})

	t.Run("invalid fields mapped to json keys", func(t *testing.T) {
		errs := ValidateStruct(RegisterRequest{
			Name:     "B",
			Email:    "bukan-email",
			Password: "123",
		})
		require.NotNil(t, errs)
		assert.Equal(t, "minimal 2 karakter", errs["name"])
		assert.Equal(t, "format email tidak valid", errs["email"])
		assert.Equal(t, "minimal 6 karakter", errs["password"])
	})

	t.Run("password over 72 bytes rejected for bcrypt safety", func(t *testing.T) {
		errs := ValidateStruct(RegisterRequest{
			Name:     "Budi",
			Email:    "budi@example.com",
			Password: strings.Repeat("a", 73),
		})
		require.NotNil(t, errs)
		assert.Equal(t, "maksimal 72 karakter", errs["password"])
	})
}

func TestValidateStruct_LoginRequest(t *testing.T) {
	assert.Nil(t, ValidateStruct(LoginRequest{
		Email:    "budi@example.com",
		Password: "secret",
	}))

	errs := ValidateStruct(LoginRequest{})
	require.NotNil(t, errs)
	assert.Equal(t, "wajib diisi", errs["email"])
	assert.Equal(t, "wajib diisi", errs["password"])
}

func TestUserJSON_OmitsPassword(t *testing.T) {
	u := User{
		IDUsers:   1,
		Name:      "Budi",
		Email:     "budi@example.com",
		Password:  "$2a$10$secretbcrypt",
		Timezone:  "Asia/Jakarta",
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	raw, err := json.Marshal(u)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "secretbcrypt")
	assert.NotContains(t, string(raw), `"password"`)
}
