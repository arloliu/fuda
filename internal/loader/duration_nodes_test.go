package loader

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// The walk runs before yaml.v3 can refuse excessive aliasing,
// so its cost must not grow with the expanded size of the document.
func TestFindDurationNodes_NestedAliases(t *testing.T) {
	type nested map[string]nested
	type config struct {
		Merged  map[string]time.Duration `yaml:"merged"`
		Aliased nested                   `yaml:"aliased"`
		Loop    nested                   `yaml:"loop"`
	}

	var source strings.Builder
	source.WriteString("m0: &m0 {k: 1KiB}\na0: &a0 {}\n")
	for i := 1; i <= 40; i++ {
		_, _ = fmt.Fprintf(&source, "m%d: &m%d {<<: [*m%d, *m%d]}\n", i, i, i-1, i-1)
		_, _ = fmt.Fprintf(&source, "a%d: &a%d {x: *a%d, y: *a%d}\n", i, i, i-1, i-1)
	}
	source.WriteString("merged: *m40\naliased: *a40\nloop: &loop {<<: *loop, x: *loop}\n")

	var root yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte(source.String()), &root))

	found := findDurationNodes(&root, reflect.TypeFor[*config](), reflect.TypeFor[time.Duration]())
	require.Len(t, found, 1)
	for _, original := range found {
		require.Equal(t, "1KiB", original.Value)
	}
}
