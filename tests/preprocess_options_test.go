package tests

import (
	"fmt"
	"testing"
	"time"

	"github.com/arloliu/fuda"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestPreprocessOptions_Size(t *testing.T) {
	type Config struct {
		Size int64 `yaml:"size"`
	}

	yamlContent := "size: 1KB\n"

	t.Run("disabled", func(t *testing.T) {
		loader, err := fuda.New().FromBytes([]byte(yamlContent)).WithSizePreprocess(false).Build()
		require.NoError(t, err)

		var cfg Config
		err = loader.Load(&cfg)
		require.Error(t, err)
	})

	t.Run("enabled", func(t *testing.T) {
		loader, err := fuda.New().FromBytes([]byte(yamlContent)).WithSizePreprocess(true).Build()
		require.NoError(t, err)

		var cfg Config
		err = loader.Load(&cfg)
		require.NoError(t, err)
		require.EqualValues(t, 1000, cfg.Size)
	})
}

func TestPreprocessOptions_Duration(t *testing.T) {
	type Config struct {
		Timeout time.Duration `yaml:"timeout"`
	}

	yamlContent := "timeout: 2d\n"

	t.Run("disabled", func(t *testing.T) {
		loader, err := fuda.New().FromBytes([]byte(yamlContent)).WithDurationPreprocess(false).Build()
		require.NoError(t, err)

		var cfg Config
		err = loader.Load(&cfg)
		require.Error(t, err)
	})

	t.Run("enabled", func(t *testing.T) {
		loader, err := fuda.New().FromBytes([]byte(yamlContent)).WithDurationPreprocess(true).Build()
		require.NoError(t, err)

		var cfg Config
		err = loader.Load(&cfg)
		require.NoError(t, err)
		require.Equal(t, 48*time.Hour, cfg.Timeout)
	})
}

// Size preprocessing must not touch fuda.Duration, so the option makes no difference to it.
func TestPreprocessOptions_SizeSkipsFudaDuration(t *testing.T) {
	type Config struct {
		Value   fuda.Duration            `yaml:"value"`
		Pointer *fuda.Duration           `yaml:"pointer"`
		Map     map[string]fuda.Duration `yaml:"map"`
	}

	tests := []struct {
		value string
		want  time.Duration
		valid bool
	}{
		{"1KiB", 0, false},
		{`"1KiB"`, 0, false},
		{"10b", 0, false},
		{"7", 7 * time.Nanosecond, true},
		{"5m", 5 * time.Minute, true},
		{"1d12h", 36 * time.Hour, true},
	}

	for _, tt := range tests {
		for _, format := range []string{"value: %s", `{"value": %s}`, "pointer: %s", "map: {a: %s}"} {
			for _, enabled := range []bool{true, false} {
				source := fmt.Sprintf(format, tt.value)
				t.Run(fmt.Sprintf("%s enabled=%t", source, enabled), func(t *testing.T) {
					loader, err := fuda.New().FromBytes([]byte(source)).WithSizePreprocess(enabled).Build()
					require.NoError(t, err)

					var cfg Config
					err = loader.Load(&cfg)
					if !tt.valid {
						require.ErrorContains(t, err, "invalid duration value")
						return
					}
					require.NoError(t, err)

					got := cfg.Value
					if cfg.Pointer != nil {
						got = *cfg.Pointer
					} else if cfg.Map != nil {
						got = cfg.Map["a"]
					}
					require.Equal(t, tt.want, got.Duration())
				})
			}
		}
	}
}

type customUnmarshalInt int64

func (c *customUnmarshalInt) UnmarshalYAML(node *yaml.Node) error {
	return node.Decode((*int64)(c))
}

// Other numeric types keep size conversion, including types that decode themselves.
func TestPreprocessOptions_SizeKeepsOtherTypes(t *testing.T) {
	type Config struct {
		Int      int64              `yaml:"int"`
		ByteSize fuda.ByteSize      `yaml:"byte_size"`
		Custom   customUnmarshalInt `yaml:"custom"`
	}

	var cfg Config
	require.NoError(t, fuda.LoadBytes([]byte("{int: 1KiB, byte_size: 1KiB, custom: 1KiB}"), &cfg))
	require.Equal(t, Config{Int: 1024, ByteSize: 1024, Custom: 1024}, cfg)
}
