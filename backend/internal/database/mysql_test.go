package database

import (
	"context"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeMySQLDSN(t *testing.T) {
	normalized, err := normalizeMySQLDSN("root:@tcp(127.0.0.1:3306)/gofinance")
	require.NoError(t, err)

	parsed, err := mysql.ParseDSN(normalized)
	require.NoError(t, err)
	assert.True(t, parsed.ParseTime)
	assert.True(t, parsed.InterpolateParams)
	assert.Equal(t, time.UTC, parsed.Loc)
	assert.Equal(t, "gofinance", parsed.DBName)
}

func TestNewMySQL_InvalidDSN(t *testing.T) {
	db, err := NewMySQL(context.Background(), "")
	require.Error(t, err)
	assert.Nil(t, db)
	assert.Contains(t, err.Error(), "mysql dsn is required")

	db, err = NewMySQL(context.Background(), "root@tcp(127.0.0.1:3306/gofinance")
	require.Error(t, err)
	assert.Nil(t, db)
	assert.Contains(t, err.Error(), "parse mysql dsn")
}

func TestTimeTzdataAvailable(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Jakarta")
	require.NoError(t, err)
	assert.Equal(t, "Asia/Jakarta", loc.String())
}
