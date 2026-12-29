package terraformtest

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/databricks/terraform-provider-databricks/qa/httpfixture"
)

const recorderProfileEnv = "TEST_RECORDER_PROFILE_NAME"

// Recording is deliberately selected before loading credentials. An inherited
// environment variable must not turn a suite or a CI job into live API traffic.
func recordingSelection(parent string, files []testFile, profile, filter string) error {
	if profile == "" {
		return nil
	}
	for _, name := range []string{"CI", "GITHUB_ACTIONS", "TF_BUILD", "BUILDKITE", "JENKINS_URL"} {
		if value := os.Getenv(name); value != "" && value != "false" && value != "0" {
			return fmt.Errorf("recording is forbidden in CI (%s)", name)
		}
	}
	for _, name := range []string{"TF_LOG", "TF_LOG_CORE", "TF_LOG_PROVIDER", "TF_ACC_LOG"} {
		if os.Getenv(name) != "" {
			return fmt.Errorf("disable %s before recording; live payloads must not be written to debug logs", name)
		}
	}
	for _, file := range files {
		parts := strings.Split(parent+"/"+file.name, "/")
		for i := range parts {
			parts[i] = "^" + regexp.QuoteMeta(parts[i]) + "$"
		}
		if filter == strings.Join(parts, "/") {
			return nil
		}
	}
	return fmt.Errorf("recording requires -run with one exact anchored test path, e.g. '^%s$/^%s$'", parent, files[0].name)
}

type recordingHTTP struct{ capture *httpfixture.CaptureTransport }

func (r recordingHTTP) StartStep(label string, _ []httpfixture.Call) error {
	return r.capture.StartStep(label)
}

func (r recordingHTTP) Verify() error { return r.capture.Verify() }

var errLinkedCheckpoint = errors.New("recording writes the checkpoint only as a regular file beside the journey")

// A journey can be a symlink to its source file, as when the test runs from a
// copy of the package. Replacing the link would update only the copy, so
// recording reads and writes the file it points to. Other paths are unchanged.
func recordingSourcePath(path string) (source string, linked bool, err error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", false, err
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return path, false, nil
	}
	source, err = filepath.EvalSymlinks(path)
	if err != nil {
		return "", false, err
	}
	source, err = filepath.Abs(source)
	if err != nil {
		return "", false, err
	}
	// The checkpoint write follows links, so a linked checkpoint would land
	// somewhere other than beside the source journey.
	checkpoint := filepath.Join(filepath.Dir(source), recordedCheckpoint(source))
	for _, target := range []string{filepath.Dir(checkpoint), checkpoint} {
		if info, err := os.Lstat(target); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return "", false, fmt.Errorf("%s is a symlink: %w", target, errLinkedCheckpoint)
		}
	}
	return source, true, nil
}

// Replay of the copy reads the checkpoint beside the linked journey, so a
// checkpoint the recording created must also be added to the copy.
func checkpointBesideLink(link, source string) error {
	relative := recordedCheckpoint(source)
	if _, err := os.Stat(filepath.Join(filepath.Dir(link), relative)); err != nil {
		return fmt.Errorf("recorded %s, but replay reads checkpoints beside %s, where it is missing; add it to the test's data files",
			filepath.Join(filepath.Dir(source), relative), link)
	}
	return nil
}

func recordFile(t *testing.T, discovered, profileName string) {
	t.Helper()
	path, linked, err := recordingSourcePath(discovered)
	if err != nil {
		t.Fatal(err)
	}
	if linked {
		t.Logf("recording into %s", path)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	definition, err := decodeDefinition(bytes.NewReader(original))
	if err != nil {
		t.Fatal(err)
	}
	// The normalizer reads routing IDs from every step's HCL, config_file included.
	if err := definition.loadFiles(filepath.Dir(path)); err != nil {
		t.Fatal(err)
	}
	if err := validateRecordingSetup(definition); err != nil {
		t.Fatal(err)
	}
	if err := validateRecordableCalls(definition); err != nil {
		t.Fatal(err)
	}
	profile, err := loadRecordingProfile(profileName)
	if err != nil {
		t.Fatal(err)
	}
	recordLoadedFile(t, path, original, definition, profile)
	if linked && definition.InitialState != nil && !t.Failed() {
		if err := checkpointBesideLink(discovered, path); err != nil {
			t.Error(err)
		}
	}
}

// A live service cannot reproduce scripted wire behavior, and a refresh would
// replace those calls with the captured ones, so such journeys are not recorded.
// Nor is an expected destroy failure: forgetting its resources would leave them live.
func validateRecordableCalls(d *testDefinition) error {
	if d.Destroy.ExpectError != nil {
		return fmt.Errorf("destroy: recording cannot leave the resources a failed destroy keeps in the workspace; edit this journey by hand")
	}
	for i, s := range d.Steps {
		if err := recordableCalls(stepLabel(i, s.Name), s.Calls); err != nil {
			return err
		}
	}
	return recordableCalls("destroy", d.Destroy.Calls)
}

func recordableCalls(label string, calls []httpfixture.Call) error {
	for i, call := range calls {
		if r := call.Response; r.Delay != "" || r.Fault != "" || r.StatusLine != "" {
			return fmt.Errorf("%s: call %d: recording cannot reproduce a response delay, fault or status_line; edit this journey by hand", label, i+1)
		}
	}
	return nil
}

func recordLoadedFile(t *testing.T, path string, original []byte, definition *testDefinition, profile *recordingProfile) {
	t.Helper()
	normalizer, err := newRecordingNormalizer(definition, profile.config)
	if err != nil {
		t.Fatal(err)
	}
	live, err := recordingDefinition(path, original, definition, normalizer)
	if err != nil {
		t.Fatal(err)
	}
	if definition.InitialState != nil || definition.Recording != nil {
		recordWithSetup(t, path, original, definition, live, profile, normalizer)
		return
	}
	updated := captureRecording(t, original, definition, live, profile, normalizer)
	if updated == nil || !verifyRecordedFile(t, path, updated) {
		return
	}
	if err := replaceRecording(path, original, updated); err != nil {
		t.Fatal(err)
	}
}

func captureRecording(t *testing.T, original []byte, definition, live *testDefinition, profile *recordingProfile, normalizer *recordingNormalizer) []byte {
	t.Helper()
	capture := httpfixture.NewCaptureTransport(profile.transport())
	// resource.Test uses Fatal/Goexit on unexpected errors. A child test lets
	// cleanup finish and gives us a success result before touching the YAML.
	if !t.Run("record", func(t *testing.T) {
		runTerraform(t, live, recordingHTTP{capture}, profile.customize(capture), nil)
	}) {
		return nil
	}
	steps, err := capture.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	updated, err := refreshRecording(original, definition, steps, normalizer)
	if err != nil {
		t.Fatal(err)
	}
	return updated
}

func verifyRecordedFile(t *testing.T, path string, updated []byte) bool {
	t.Helper()
	return t.Run("replay", func(t *testing.T) {
		replayed, err := decodeDefinition(bytes.NewReader(updated))
		if err != nil {
			t.Fatal(err)
		}
		if err := replayed.loadFiles(filepath.Dir(path)); err != nil {
			t.Fatal(err)
		}
		run(t, replayed)
	})
}

func testRunFilter() string {
	if value := flag.Lookup("test.run"); value != nil {
		return value.Value.String()
	}
	return ""
}
