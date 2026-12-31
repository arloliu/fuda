package tests

import (
	"database/sql"
	"math"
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

func TestFudaDurationRefTags(t *testing.T) {
	type Config struct {
		Ref     fuda.Duration `ref:"env://TEST_FUDA_DURATION"`
		Source  string        `yaml:"source"`
		RefFrom fuda.Duration `refFrom:"Source"`
	}

	load := func(value string) (Config, error) {
		t.Setenv("TEST_FUDA_DURATION", value)

		var cfg Config
		err := fuda.LoadBytes([]byte("source: env://TEST_FUDA_DURATION"), &cfg)

		return cfg, err
	}

	cfg, err := load("5s\n")
	require.NoError(t, err)
	assert.Equal(t, 5*time.Second, cfg.Ref.Duration())
	assert.Equal(t, 5*time.Second, cfg.RefFrom.Duration())

	_, err = load("1KiB")
	require.ErrorContains(t, err, `invalid duration value: "1KiB"`)
}

// The String methods return a valid duration, which Scan must not use in place of the number.
type (
	stringerInt   int64
	stringerUint  uint64
	stringerFloat float64
	namedString   string
	namedBytes    []byte
)

func (stringerInt) String() string   { return "9" }
func (stringerUint) String() string  { return "9" }
func (stringerFloat) String() string { return "9" }

func TestFudaDurationScanSources(t *testing.T) {
	tests := []struct {
		src  any
		want int64
	}{
		{"5s", 5_000_000_000},
		{"7", 7},
		{[]byte("7"), 7},
		{namedString("7"), 7},
		{"7.000", 7},
		{[]byte("-7.0"), -7},
		{int64(math.MinInt64), math.MinInt64},
		{int64(math.MaxInt64), math.MaxInt64},
		{int32(-7), -7},
		{uint64(math.MaxInt64), math.MaxInt64},
		{5 * time.Second, 5_000_000_000},
		{float32(7), 7},
		{float64(5_000_000_000), 5_000_000_000},
		{float64(1<<53 - 1), 1<<53 - 1},
		{float64(1 << 62), 1 << 62},
		{float64(math.MinInt64), math.MinInt64},
		{stringerInt(7), 7},
		{stringerUint(7), 7},
		{stringerFloat(7), 7},
	}

	for _, tt := range tests {
		// sql.Null uses the conversion rules of database/sql.
		var d sql.Null[fuda.Duration]
		require.NoError(t, d.Scan(tt.src), "%T %#v", tt.src, tt.src)
		assert.Equal(t, fuda.Duration(tt.want), d.V, "%T %#v", tt.src, tt.src)
	}
}

func TestFudaDurationScanRejects(t *testing.T) {
	for _, src := range []any{
		nil, (*int64)(nil), true, "", "1KiB", "7.5", "7.", ".0", "7.0.0", time.Time{}, namedBytes("7"), sql.RawBytes("7"),
		uint64(1 << 63), 1.5, float64(1 << 63), -float64(1<<63) * 2, 1e300, math.NaN(), math.Inf(1), math.Inf(-1),
		stringerUint(1 << 63), stringerFloat(1.5), stringerFloat(1 << 63), stringerFloat(math.NaN()),
	} {
		d := fuda.Duration(-99)
		require.Error(t, d.Scan(src), "%T %#v", src, src)
		assert.Equal(t, fuda.Duration(-99), d, "%T %#v", src, src)
	}
}

// database/sql deadlocks when Scan panics.
func TestFudaDurationScanNilDestination(t *testing.T) {
	var d *fuda.Duration
	require.Error(t, d.Scan(int64(7)))
	require.Error(t, d.Scan("5s"))
}
