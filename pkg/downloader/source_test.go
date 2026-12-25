package downloader

import (
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"
	"kcl-lang.io/kpm/pkg/features"
)

func TestParseModSpecFromStr(t *testing.T) {
	tests := []struct {
		input    string
		expected ModSpec
	}{
		{"subhelloworld:0.0.1", ModSpec{Name: "subhelloworld", Version: "0.0.1"}},
		{"subhelloworld", ModSpec{Name: "subhelloworld", Version: ""}},
		{"subhelloworld:", ModSpec{Name: "subhelloworld", Version: ""}},
		{":0.0.1", ModSpec{Name: "", Version: "0.0.1"}},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			modspec := ModSpec{}
			err := modspec.FromString(tt.input)
			assert.NilError(t, err)
			assert.Equal(t, modspec.Name, tt.expected.Name)
			assert.Equal(t, modspec.Version, tt.expected.Version)
		})
	}
}

func TestLocalArchiveSourceDetection(t *testing.T) {
	tarSource := &Source{Local: &Local{Path: "/tmp/test.tar"}}
	assert.Equal(t, tarSource.IsLocalTarPath(), true)
	assert.Equal(t, tarSource.IsLocalTgzPath(), false)
	assert.Equal(t, tarSource.IsPackaged(), true)

	tgzSource := &Source{Local: &Local{Path: "/tmp/test.tgz"}}
	assert.Equal(t, tgzSource.IsLocalTarPath(), false)
	assert.Equal(t, tgzSource.IsLocalTgzPath(), true)
	assert.Equal(t, tgzSource.IsPackaged(), true)
}

func TestGitPathsPreserveDottedNames(t *testing.T) {
	if enabled, _ := features.Enabled(features.SupportNewStorage); enabled {
		features.Disable(features.SupportNewStorage)
		t.Cleanup(func() { features.Enable(features.SupportNewStorage) })
	}
	for _, url := range []string{"https://github.com/org/test.kcl", "https://github.com/org/test.kcl.git"} {
		for _, git := range []Git{{Tag: "v1"}, {Branch: "v1"}, {Commit: "v1"}} {
			git.Url = url
			source := Source{Git: &git}
			assert.Equal(t, source.LocalPath("cache"), filepath.Join("cache", "test.kcl_v1"))
			path, err := git.Hash()
			assert.NilError(t, err)
			assert.Equal(t, filepath.Base(filepath.Dir(path)), "test.kcl")
		}
	}
}
