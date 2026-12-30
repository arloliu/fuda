package tests

import (
	"errors"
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

// fuda.Duration rejects byte sizes whether or not size preprocessing converts them first.
func TestPreprocessOptions_FudaDurationRejectsSize(t *testing.T) {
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
		{`"5m"`, 5 * time.Minute, true},
		{`"1d12h"`, 36 * time.Hour, true},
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
	if node.Style != 0 {
		return errors.New("size preprocessing must not change the style")
	}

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

type remarshalingTimeout struct {
	Value fuda.Duration `yaml:"value"`
}

func (r *remarshalingTimeout) UnmarshalYAML(node *yaml.Node) error {
	data, err := yaml.Marshal(node)
	if err != nil {
		return err
	}
	type plain remarshalingTimeout

	return yaml.Unmarshal(data, (*plain)(r))
}

// A decoder that copies the YAML text must still see the original value.
func TestPreprocessOptions_FudaDurationRejectsRemarshaledSize(t *testing.T) {
	var cfg struct {
		Timeout remarshalingTimeout `yaml:"timeout"`
	}
	err := fuda.LoadBytes([]byte("timeout: {value: 1KiB}"), &cfg)
	require.ErrorContains(t, err, "invalid duration value: 1KiB")
}

// An alias shares its node with the anchor, which size preprocessing converts for the numeric field.
func TestPreprocessOptions_FudaDurationRejectsSharedSize(t *testing.T) {
	type Numeric struct {
		Value int64 `yaml:"value"`
	}
	type Timeout struct {
		Value fuda.Duration `yaml:"value"`
	}
	type Config struct {
		Size    int64           `yaml:"size"`
		Numeric Numeric         `yaml:"numeric"`
		Timeout Timeout         `yaml:"timeout"`
		List    []fuda.Duration `yaml:"list"`
		Inline  Timeout         `yaml:",inline"`

		Durations map[string]fuda.Duration `yaml:"durations"`
	}

	for _, source := range []string{
		"size: &x 1KiB\ntimeout: {value: *x}",
		"size: &x 1KiB\nlist: [*x]",
		"numeric: &m {value: 1KiB}\ntimeout: *m",
		"numeric: &m {value: 1KiB}\ntimeout: {<<: *m}",
		"numeric: &m {value: 1KiB}\ntimeout: {<<: [*m]}",
		"numeric: &m {value: 1KiB}\ndurations: {<<: *m}",
		"size: &x 1KiB\nvalue: *x",
	} {
		t.Run(source, func(t *testing.T) {
			var cfg Config
			require.ErrorContains(t, fuda.LoadBytes([]byte(source), &cfg), "invalid duration value")
		})
	}

	t.Run("overridden merge value", func(t *testing.T) {
		for _, field := range []string{"timeout", "durations"} {
			var cfg Config
			source := "numeric: &m {value: 1KiB}\n" + field + ": {<<: *m, value: 5s}"
			require.NoError(t, fuda.LoadBytes([]byte(source), &cfg))
			require.EqualValues(t, 1024, cfg.Numeric.Value)
		}
	})

	t.Run("other consumers", func(t *testing.T) {
		var cfg struct {
			Size  int64           `yaml:"size"`
			Alias int64           `yaml:"alias"`
			Raw   fuda.RawMessage `yaml:"raw"`
		}
		require.NoError(t, fuda.LoadBytes([]byte("size: &x 1KiB\nalias: *x\nraw: *x"), &cfg))
		require.EqualValues(t, 1024, cfg.Size)
		require.EqualValues(t, 1024, cfg.Alias)
		require.Equal(t, "&x 1024\n", string(cfg.Raw))
	})
}

// Decoding uses YAML names, so the JSON name of a duration field must not affect the size field.
func TestPreprocessOptions_SizeWithDurationJSONName(t *testing.T) {
	t.Run("yaml tag", func(t *testing.T) {
		var cfg struct {
			Size    int64         `yaml:"size"`
			Timeout fuda.Duration `yaml:"timeout" json:"size"`
		}
		require.NoError(t, fuda.LoadBytes([]byte("size: 1KiB"), &cfg))
		require.EqualValues(t, 1024, cfg.Size)
	})

	t.Run("no yaml tag", func(t *testing.T) {
		var cfg struct {
			Size    int64
			Timeout fuda.Duration `yaml:"timeout" json:"size"`
		}
		require.NoError(t, fuda.LoadBytes([]byte("size: 1KiB"), &cfg))
		require.EqualValues(t, 1024, cfg.Size)
	})
}
