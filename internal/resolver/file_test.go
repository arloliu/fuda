package resolver

import (
	"errors"
	"net/url"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openRecordingFs records the path passed to Open and fails every call.
// The embedded nil afero.Fs panics on any other method, which flags
// unexpected filesystem access loudly.
type openRecordingFs struct {
	afero.Fs

	openedPath string
}

var _ afero.Fs = (*openRecordingFs)(nil)

func (f *openRecordingFs) Open(name string) (afero.File, error) {
	f.openedPath = name
	return nil, errors.ErrUnsupported
}

func TestFileResolver_Resolve(t *testing.T) {
	tests := []struct {
		name string
		uri  string
		want string
	}{
		{
			name: "Absolute path",
			uri:  "file:///absolute/path",
			want: "/absolute/path",
		},
		{
			name: "Relative path",
			uri:  "file://relative/path",
			want: "./relative/path",
		},
		{
			name: "Relative path with ./",
			uri:  "file://./relative/path",
			want: "././relative/path",
		},
		{
			name: "Relative path with authority-like first component",
			uri:  "file://userinfo@host:123/relative/path",
			want: "./userinfo@host:123/relative/path",
		},
		{
			name: "Relative path with first component invalid for authority",
			uri:  "file://userinfo@host:notport/relative/path",
			want: "./userinfo@host:notport/relative/path",
		},
		{
			name: "Relative path with parent traversal",
			uri:  "file://../parent/path",
			want: "./../parent/path",
		},
		{
			name: "Relative path with percent-encoded space",
			uri:  "file://my%20dir/my%20file",
			want: "./my dir/my file",
		},
		{
			name: "Absolute path with percent-encoded space",
			uri:  "file:///my%20dir/my%20file",
			want: "/my dir/my file",
		},
		{
			name: "Uppercase scheme with relative path",
			uri:  "FILE://relative/path",
			want: "./relative/path",
		},
		{
			name: "Scheme only with no authority or path",
			uri:  "file://",
			want: "",
		},
		{
			name: "Current directory only",
			uri:  "file://.",
			want: "./.",
		},
		{
			name: "Parent directory only",
			uri:  "file://..",
			want: "./..",
		},
		{
			name: "Root absolute path",
			uri:  "file:///",
			want: "/",
		},
		{
			name: "Double leading slash absolute path",
			uri:  "file:////x",
			want: "//x",
		},
		{
			name: "Relative path with trailing slash",
			uri:  "file://relative/path/",
			want: "./relative/path/",
		},
		{
			name: "Relative path with percent-encoded slash decodes as a separator",
			uri:  "file://my%2Ffile",
			want: "./my/file",
		},
		{
			name: "Relative path with raw fragment delimiter drops the suffix",
			uri:  "file://a#b",
			want: "./a",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, openedPath(t, tt.uri, runtime.GOOS == "windows"))
		})
	}
}

func TestFileResolver_Resolve_DriveLetter(t *testing.T) {
	tests := []struct {
		uri     string
		windows string
		other   string
	}{
		{uri: "file:///C:/x", windows: "C:/x", other: "/C:/x"},
		{uri: "file:///a:b", windows: "a:b", other: "/a:b"},
		{uri: "file://C:/x", windows: "C:/x", other: "./C:/x"},
		{uri: `file://C:\x`, windows: `C:\x`, other: `./C:\x`},
	}

	for _, tt := range tests {
		t.Run(tt.uri, func(t *testing.T) {
			assert.Equal(t, filepath.ToSlash(tt.windows), openedPath(t, tt.uri, true))
			assert.Equal(t, filepath.ToSlash(tt.other), openedPath(t, tt.uri, false))
		})
	}
}

// openedPath returns the path that the resolver opens for uri, with forward slashes.
func openedPath(t *testing.T, uri string, windowsPaths bool) string {
	t.Helper()

	fs := &openRecordingFs{}
	resolver := NewFileResolver(fs)
	resolver.windowsPaths = windowsPaths

	_, err := resolver.Resolve(t.Context(), uri)
	require.ErrorIs(t, err, errors.ErrUnsupported)

	return filepath.ToSlash(fs.openedPath)
}

func TestFileResolver_Resolve_InvalidEscapeReportsOriginalURI(t *testing.T) {
	fs := &openRecordingFs{}
	resolver := NewFileResolver(fs)

	_, err := resolver.Resolve(t.Context(), "file://bad%zz")
	assert.ErrorContains(t, err, `"file://bad%zz"`)
	assert.NotContains(t, err.Error(), "localhost")

	var urlErr *url.Error
	require.ErrorAs(t, err, &urlErr)
	assert.Equal(t, "file://bad%zz", urlErr.URL)
}
