package terraformtest

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// linkedCopy is a test that runs from a copy of its package, in which the
// journey is a symlink to the source file.
type linkedCopy struct {
	source string
	copy   string
}

func newLinkedCopy(t *testing.T, journey string) linkedCopy {
	t.Helper()
	source, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	layout := linkedCopy{source: filepath.Join(source, "testdata"), copy: t.TempDir()}
	writeDiscoveryFile(t, layout.source, "One.yaml", journey)
	symlinkOrSkip(t, filepath.Join(layout.source, "One.yaml"), filepath.Join(layout.copy, "One.yaml"))
	return layout
}

func symlinkOrSkip(t *testing.T, target, link string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(link), 0700))
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
}

func TestRecordingSourcePath(t *testing.T) {
	layout := newLinkedCopy(t, minimalDefinition)
	elsewhere := t.TempDir()
	// Source journeys whose checkpoint directory or file is a symlink.
	writeDiscoveryFile(t, elsewhere, "checkpoints/LinkedFile.tfstate", "")
	for _, name := range []string{"LinkedDirectory", "LinkedFile", "Checkpointed"} {
		writeDiscoveryFile(t, layout.source, name+"/"+name+".yaml", minimalDefinition)
		symlinkOrSkip(t, filepath.Join(layout.source, name, name+".yaml"), filepath.Join(layout.copy, name+".yaml"))
	}
	symlinkOrSkip(t, filepath.Join(elsewhere, "checkpoints"), filepath.Join(layout.source, "LinkedDirectory/checkpoints"))
	symlinkOrSkip(t, filepath.Join(elsewhere, "checkpoints/LinkedFile.tfstate"), filepath.Join(layout.source, "LinkedFile/checkpoints/LinkedFile.tfstate"))
	writeDiscoveryFile(t, layout.source, "Checkpointed/checkpoints/Checkpointed.tfstate", "")
	// A regular journey keeps its path even when its checkpoint directory is a symlink.
	writeDiscoveryFile(t, layout.copy, "Regular.yaml", minimalDefinition)
	symlinkOrSkip(t, filepath.Join(elsewhere, "checkpoints"), filepath.Join(layout.copy, "checkpoints"))
	for _, tc := range []struct {
		name       string
		directory  string
		path       string
		want       string
		wantLinked bool
		wantErr    error
	}{
		{name: "regular_file_keeps_path", path: filepath.Join(layout.copy, "Regular.yaml"), want: filepath.Join(layout.copy, "Regular.yaml")},
		{name: "regular_file_keeps_relative_path", directory: layout.copy, path: "Regular.yaml", want: "Regular.yaml"},
		{name: "link_resolves_to_source", path: filepath.Join(layout.copy, "One.yaml"), want: filepath.Join(layout.source, "One.yaml"), wantLinked: true},
		{name: "relative_link_resolves_to_source", directory: layout.copy, path: "One.yaml", want: filepath.Join(layout.source, "One.yaml"), wantLinked: true},
		{name: "link_accepts_existing_checkpoint", path: filepath.Join(layout.copy, "Checkpointed.yaml"), want: filepath.Join(layout.source, "Checkpointed/Checkpointed.yaml"), wantLinked: true},
		{name: "link_rejects_linked_checkpoint_directory", path: filepath.Join(layout.copy, "LinkedDirectory.yaml"), wantErr: errLinkedCheckpoint},
		{name: "link_rejects_linked_checkpoint_file", path: filepath.Join(layout.copy, "LinkedFile.yaml"), wantErr: errLinkedCheckpoint},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.directory != "" {
				t.Chdir(tc.directory)
			}
			got, linked, err := recordingSourcePath(tc.path)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
			require.Equal(t, tc.wantLinked, linked)
		})
	}
}

// Ambient Terraform logging would trip the recorder's logging guard first.
var clearedTerraformLogs = []string{"TF_LOG=", "TF_LOG_CORE=", "TF_LOG_PROVIDER=", "TF_ACC_LOG="}

// The recording writes the source YAML and checkpoint either way. A checkpoint
// missing beside the link fails the run, since replay of the copy can't read it.
func TestRecordingThroughLinkWritesSource(t *testing.T) {
	for _, tc := range []struct {
		name         string
		inCopy       bool
		wantErr      string
		wantCopySize int
	}{
		{name: "checkpoint_in_copy", inCopy: true, wantCopySize: 2},
		{name: "checkpoint_missing_from_copy", wantErr: "where it is missing; add it to the test's data files", wantCopySize: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			peer := recordingGroupPeer(t)
			server := httptest.NewServer(peer)
			t.Cleanup(server.Close)
			layout := newLinkedCopy(t, string(initialStateJourney(t)))
			if tc.inCopy {
				writeDiscoveryFile(t, layout.source, "checkpoints/One.tfstate", "previous checkpoint")
				symlinkOrSkip(t, filepath.Join(layout.source, "checkpoints/One.tfstate"), filepath.Join(layout.copy, "checkpoints/One.tfstate"))
			}
			profiles := t.TempDir()
			writeDiscoveryFile(t, profiles, "profiles", "[local]\nhost = "+server.URL+"\ntoken = recorder-secret\nworkspace_id = 9876543210123456\n")
			t.Setenv("DATABRICKS_CONFIG_FILE", filepath.Join(profiles, "profiles"))
			output, err := recorderSubprocess(t, layout.copy, "local", clearedTerraformLogs...)
			if tc.wantErr != "" {
				require.Error(t, err, output)
				require.Contains(t, output, tc.wantErr)
			} else {
				require.NoError(t, err, output)
			}
			updated, err := loadDefinition(filepath.Join(layout.source, "One.yaml"))
			require.NoError(t, err)
			require.Equal(t, "checkpoints/One.tfstate", updated.InitialState.Checkpoint)
			require.Contains(t, string(updated.checkpoint), `"workspace_id": "12345"`)
			link, err := os.Lstat(filepath.Join(layout.copy, "One.yaml"))
			require.NoError(t, err)
			require.Equal(t, os.ModeSymlink, link.Mode().Type(), "the copy's journey must stay a symlink")
			entries, err := os.ReadDir(layout.copy)
			require.NoError(t, err)
			require.Len(t, entries, tc.wantCopySize, "recording must not write into the copy")
			server.Close()
			run(t, updated)
		})
	}
}

// The guards run before the journey is resolved or a profile is loaded. The
// journey is a dangling link, so resolving it first would fail differently.
func TestRecordingGuardsRunBeforeLinkResolution(t *testing.T) {
	copyDirectory := t.TempDir()
	symlinkOrSkip(t, filepath.Join(t.TempDir(), "missing.yaml"), filepath.Join(copyDirectory, "One.yaml"))
	// Without a profile of that name, a guard regression cannot reach a real workspace.
	profiles := t.TempDir()
	writeDiscoveryFile(t, profiles, "profiles", "")
	isolated := append([]string{"DATABRICKS_CONFIG_FILE=" + filepath.Join(profiles, "profiles")}, clearedTerraformLogs...)
	for _, tc := range []struct {
		name   string
		filter string
		env    []string
		want   string
	}{
		{name: "ci", filter: "^TestDirectoryRunnerHelper$/^One$", env: []string{"CI=true"}, want: "recording is forbidden in CI (CI)"},
		{name: "broad_selection", filter: "^TestDirectoryRunnerHelper$", want: "recording requires -run with one exact anchored test path"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := append(append([]string{}, isolated...), tc.env...)
			output, err := recorderCommand(t, copyDirectory, "missing-profile", tc.filter, env...)
			require.Error(t, err, output)
			require.Contains(t, output, tc.want)
			require.NotContains(t, output, "no such file or directory")
			require.NotContains(t, output, "cannot load recorder profile")
		})
	}
}
