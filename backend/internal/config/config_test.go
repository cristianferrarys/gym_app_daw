package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestConfig_CORSAllowedOrigins_TrimsAndDropsEmpty valida el saneo de
// CORS_ALLOWED_ORIGINS documentado en la spec Block 1 (Error handling):
// espacios alrededor de cada origen y elementos vacíos tras el split por
// comas se descartan, nunca se interpretan como wildcard.
func TestConfig_CORSAllowedOrigins_TrimsAndDropsEmpty(t *testing.T) {
	t.Setenv("POSTGRES_USER", "u")
	t.Setenv("POSTGRES_PASSWORD", "p")
	t.Setenv("POSTGRES_DB", "d")

	t.Run("trims whitespace around each origin", func(t *testing.T) {
		t.Setenv("CORS_ALLOWED_ORIGINS", " http://a.com , http://b.com ")

		cfg, err := Load()

		require.NoError(t, err)
		assert.Equal(t, []string{"http://a.com", "http://b.com"}, cfg.CORSAllowedOrigins)
	})

	t.Run("drops empty elements after trim", func(t *testing.T) {
		t.Setenv("CORS_ALLOWED_ORIGINS", "http://a.com,,http://b.com")

		cfg, err := Load()

		require.NoError(t, err)
		assert.Equal(t, []string{"http://a.com", "http://b.com"}, cfg.CORSAllowedOrigins)
	})
}
