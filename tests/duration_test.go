package tests

import (
	"testing"
	"time"

	"github.com/arloliu/fuda"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var _ fuda.Scanner = (*fuda.Duration)(nil)

func TestFudaDurationDefaultTag(t *testing.T) {
	type Config struct {
		Seconds  fuda.Duration            `yaml:"seconds" default:"5s"`
		Minutes  fuda.Duration            `yaml:"minutes" default:"5m"`
		Millis   fuda.Duration            `yaml:"millis" default:"500ms"`
		Days     fuda.Duration            `yaml:"days" default:"1d12h"`
		Nanos    fuda.Duration            `yaml:"nanos" default:"1000"`
		Pointer  *fuda.Duration           `yaml:"pointer" default:"5s"`
		Slice    []fuda.Duration          `yaml:"slice" default:"1s,2m"`
		Map      map[string]fuda.Duration `yaml:"map" default:"a:1s,b:2m"`
		FromYAML fuda.Duration            `yaml:"from_yaml" default:"5s"`
	}

	var cfg Config
	require.NoError(t, fuda.LoadBytes([]byte("from_yaml: 7s"), &cfg))

	pointer := fuda.Duration(5 * time.Second)
	assert.Equal(t, Config{
		Seconds:  fuda.Duration(5 * time.Second),
		Minutes:  fuda.Duration(5 * time.Minute),
		Millis:   fuda.Duration(500 * time.Millisecond),
		Days:     fuda.Duration(36 * time.Hour),
		Nanos:    fuda.Duration(1000),
		Pointer:  &pointer,
		Slice:    []fuda.Duration{fuda.Duration(time.Second), fuda.Duration(2 * time.Minute)},
		Map:      map[string]fuda.Duration{"a": fuda.Duration(time.Second), "b": fuda.Duration(2 * time.Minute)},
		FromYAML: fuda.Duration(7 * time.Second),
	}, cfg)
}

func TestFudaDurationEnvTag(t *testing.T) {
	type Config struct {
		D fuda.Duration `yaml:"d" default:"1s" env:"TEST_FUDA_DURATION"`
	}

	tests := []struct {
		env  string
		want time.Duration
	}{
		{"5s", 5 * time.Second},
		{"5m", 5 * time.Minute},
		{"0", 0},
		{"1000", 1000 * time.Nanosecond},
		{"1000\n", 1000 * time.Nanosecond},
	}

	for _, tt := range tests {
		t.Run(tt.env, func(t *testing.T) {
			t.Setenv("TEST_FUDA_DURATION", tt.env)

			var cfg Config
			require.NoError(t, fuda.LoadBytes([]byte("d: 7s"), &cfg))
			assert.Equal(t, tt.want, cfg.D.Duration())
		})
	}

	t.Run("invalid", func(t *testing.T) {
		t.Setenv("TEST_FUDA_DURATION", "soon")

		var cfg Config
		require.ErrorContains(t, fuda.LoadBytes([]byte("{}"), &cfg), `invalid duration value: "soon"`)
	})
}

// database/sql also calls Scan, and passes int64 or []byte for numeric columns.
func TestFudaDurationScanSources(t *testing.T) {
	for _, src := range []any{int64(5_000_000_000), []byte("5000000000"), "5000000000", "5s"} {
		var d fuda.Duration
		require.NoError(t, d.Scan(src))
		assert.Equal(t, 5*time.Second, d.Duration())
	}

	var d fuda.Duration
	require.Error(t, d.Scan(nil))
	require.Error(t, d.Scan(true))
}
