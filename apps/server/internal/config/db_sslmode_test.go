package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfig_DBSSLMode(t *testing.T) {
	cfg, err := loadTestConfig(t, nil)
	require.NoError(t, err)
	assert.Equal(t, "disable", cfg.DBSSLMode)
	for _, mode := range []string{"disable", "allow", "prefer", "require", "verify-ca", "verify-full"} {
		t.Run(mode, func(t *testing.T) {
			cfg, err := loadTestConfig(t, map[string]string{"DB_SSLMODE": mode})
			require.NoError(t, err)
			assert.Equal(t, mode, cfg.DBSSLMode)
		})
	}
	for _, mode := range []string{"sometimes", "REQUIRE"} {
		t.Run(mode, func(t *testing.T) {
			_, err := loadTestConfig(t, map[string]string{"DB_SSLMODE": mode})
			require.Error(t, err)
		})
	}
}

func TestPostgresSSLMode_EmptyPreservesDisable(t *testing.T) {
	assert.Equal(t, "disable", PostgresSSLMode(""))
	assert.Equal(t, "verify-full", PostgresSSLMode("verify-full"))
}

func TestLoadConfig_DBSSLModeForMigrator(t *testing.T) {
	t.Setenv("DB_TYPE", "sqlite")
	t.Setenv("DB_NAME", "peekaping.db")
	t.Setenv("DB_SSLMODE", "verify-full")
	cfg, err := LoadConfig[DBConfig](t.TempDir())
	require.NoError(t, err)
	assert.Equal(t, "verify-full", cfg.DBSSLMode)
}
