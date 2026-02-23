package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoad(t *testing.T) {
	cfg := Load()
	assert.NotEmpty(t, cfg.DBHost)
	assert.NotEmpty(t, cfg.ServerPort)
}

func TestDSN(t *testing.T) {
	os.Setenv("DB_HOST", "dbhost")
	os.Setenv("DB_PORT", "5433")
	os.Setenv("DB_USER", "user")
	os.Setenv("DB_PASSWORD", "pass")
	os.Setenv("DB_NAME", "mydb")
	defer func() {
		os.Unsetenv("DB_HOST")
		os.Unsetenv("DB_PORT")
		os.Unsetenv("DB_USER")
		os.Unsetenv("DB_PASSWORD")
		os.Unsetenv("DB_NAME")
	}()

	cfg := Load()
	dsn := cfg.DSN()
	assert.Contains(t, dsn, "host=dbhost")
	assert.Contains(t, dsn, "port=5433")
	assert.Contains(t, dsn, "user=user")
	assert.Contains(t, dsn, "dbname=mydb")
}
