// schema-classifier walks two `terraform providers schema -json` dumps and
// reports which deltas are breaking. With the text and markdown formats it
// exits 1 on any breaking change unless --allow-breaking is set; the json
// format reports every change and exits 0.
//
// Scope: this tool classifies only what Terraform Core sees in the schema
// dump. Provider-side concepts (ForceNew, ConflictsWith, validators,
// DiffSuppressFunc, etc.) are not present in that dump and are intentionally
// out of scope.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
)

func main() {
	err := run(os.Args[1:], os.Stdout, os.Stderr)
	code := exitCode(err)
	if code == 2 {
		fmt.Fprintln(os.Stderr, "schema-classifier:", err)
	}
	os.Exit(code)
}

// exitCode maps run's result to the process exit code: 0 on success, 1 when a
// gating format found breaking changes, 2 on an invocation error.
func exitCode(err error) int {
	switch err.(type) {
	case nil:
		return 0
	case errBreaking:
		return 1
	default:
		return 2
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("schema-classifier", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		basePath      = fs.String("base", "", "path to base schema JSON")
		headPath      = fs.String("head", "", "path to head schema JSON")
		format        = fs.String("format", "text", "output format: text, markdown or json")
		allowBreaking = fs.Bool("allow-breaking", false, "do not exit non-zero on breaking changes (for local dev)")
	)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: schema-classifier --base BASE.json --head HEAD.json [--format text|markdown|json] [--allow-breaking]")
		fmt.Fprintln(stderr, "")
		fmt.Fprintln(stderr, "Classifies Terraform provider schema deltas as breaking or non-breaking. The text")
		fmt.Fprintln(stderr, "and markdown formats exit non-zero when any breaking change is present; json")
		fmt.Fprintln(stderr, "prints every change entry and exits 0. Scope is limited to what Terraform Core")
		fmt.Fprintln(stderr, "sees in the schema dump; provider-side concepts like ForceNew, ConflictsWith, and")
		fmt.Fprintln(stderr, "validators are not in the dump and are out of scope.")
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *basePath == "" || *headPath == "" {
		fs.Usage()
		return fmt.Errorf("--base and --head are required")
	}

	base, err := loadSchema(*basePath)
	if err != nil {
		return fmt.Errorf("load base: %w", err)
	}
	head, err := loadSchema(*headPath)
	if err != nil {
		return fmt.Errorf("load head: %w", err)
	}

	changes := Classify(base, head)
	gates, err := writeReport(stdout, *format, changes)
	if err != nil {
		return err
	}
	if gates && HasBreaking(changes) && !*allowBreaking {
		return errBreaking{}
	}
	return nil
}

// writeReport writes changes in format and reports whether that format gates
// on breaking changes. The json format only reports, so its callers decide.
func writeReport(w io.Writer, format string, changes []Change) (gates bool, err error) {
	switch format {
	case "text":
		writeText(w, changes)
		return true, nil
	case "markdown":
		writeMarkdown(w, changes)
		return true, nil
	case "json":
		return false, writeJSON(w, changes)
	default:
		return false, fmt.Errorf("unknown --format %q (expected text, markdown or json)", format)
	}
}

// jsonReport is the --format json output. Its shape is a contract that
// downstream tools decode: see the README before changing it.
type jsonReport struct {
	Changes []jsonChange `json:"changes"`
}

type jsonChange struct {
	Kind          string       `json:"kind"`
	Severity      string       `json:"severity"`
	Provider      string       `json:"provider"`
	ArtifactKind  ArtifactKind `json:"artifact_kind"`
	Artifact      string       `json:"artifact"`
	Element       Element      `json:"element"`
	AttributePath string       `json:"attribute_path"`
	Path          string       `json:"path"`
	Message       string       `json:"message"`
}

func writeJSON(w io.Writer, changes []Change) error {
	// A non-nil slice, so an empty diff encodes as [] rather than null.
	report := jsonReport{Changes: make([]jsonChange, 0, len(changes))}
	for _, c := range changes {
		report.Changes = append(report.Changes, jsonChange{
			Kind:          c.Kind,
			Severity:      jsonSeverity(c.Severity),
			Provider:      c.Provider,
			ArtifactKind:  c.ArtifactKind,
			Artifact:      c.Artifact,
			Element:       c.Element,
			AttributePath: c.AttributePath,
			Path:          c.Path,
			Message:       c.Message,
		})
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(report)
}

// jsonSeverity is the stable JSON spelling of s. It is separate from
// Severity.String, whose "BREAKING" is report wording.
func jsonSeverity(s Severity) string {
	if s == Breaking {
		return "breaking"
	}
	return "non-breaking"
}

type errBreaking struct{}

func (errBreaking) Error() string { return "breaking schema changes detected" }

func loadSchema(path string) (*ProviderSchemas, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s ProviderSchemas
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := checkSchemaDump(b); err != nil {
		return nil, fmt.Errorf("%s is not a \"terraform providers schema -json\" dump: %w", path, err)
	}
	return &s, nil
}

// supportedFormatVersion matches the format_version of the schema dumps that
// this classifier reads. Terraform changes the major version only when the
// dump's shape changes incompatibly.
var supportedFormatVersion = regexp.MustCompile(`^1\.[0-9]+$`)

// checkSchemaDump rejects a document that isn't a schema dump of a supported
// format_version. Such a document would otherwise load as a schema with no
// providers, or a provider with no resources, so as a head it would report
// them all as removed.
func checkSchemaDump(b []byte) error {
	// Exact keys, since the struct decoder also accepts FORMAT_VERSION.
	var top map[string]json.RawMessage
	if err := json.Unmarshal(b, &top); err != nil {
		return err
	}
	if err := checkFormatVersion(top["format_version"]); err != nil {
		return err
	}
	var providers map[string]json.RawMessage
	if raw, ok := top["provider_schemas"]; ok {
		if err := json.Unmarshal(raw, &providers); err != nil {
			return fmt.Errorf("provider_schemas: %w", err)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(providers)) {
		if string(providers[name]) == "null" {
			return fmt.Errorf("provider %q has a null schema", name)
		}
	}
	if len(providers) > 0 {
		return nil
	}
	// Plans, state and other Terraform JSON documents also carry a 1.x
	// format_version, but only a schema dump has nothing else when empty.
	for _, key := range slices.Sorted(maps.Keys(top)) {
		if key != "format_version" && key != "provider_schemas" {
			return fmt.Errorf("it has no providers and has the key %q", key)
		}
	}
	return nil
}

// checkFormatVersion checks the raw format_version value of a dump, which is
// nil when the key is missing.
func checkFormatVersion(raw json.RawMessage) error {
	var version string
	if raw != nil {
		if err := json.Unmarshal(raw, &version); err != nil {
			return fmt.Errorf("format_version: %w", err)
		}
	}
	switch {
	case version == "":
		return errors.New("format_version is missing")
	case !supportedFormatVersion.MatchString(version):
		return fmt.Errorf("format_version %q is not supported (want 1.x)", version)
	}
	return nil
}

func writeText(w io.Writer, changes []Change) {
	if len(changes) == 0 {
		fmt.Fprintln(w, "No schema changes detected.")
		return
	}
	var breaking, nonBreaking []Change
	for _, c := range changes {
		if c.Severity == Breaking {
			breaking = append(breaking, c)
		} else {
			nonBreaking = append(nonBreaking, c)
		}
	}
	if len(breaking) > 0 {
		fmt.Fprintf(w, "BREAKING CHANGES (%d):\n", len(breaking))
		for _, c := range breaking {
			fmt.Fprintf(w, "  - [%s] %s\n      %s\n", c.Kind, c.Path, c.Message)
		}
	}
	if len(nonBreaking) > 0 {
		if len(breaking) > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "Non-breaking changes (%d):\n", len(nonBreaking))
		for _, c := range nonBreaking {
			fmt.Fprintf(w, "  - [%s] %s\n      %s\n", c.Kind, c.Path, c.Message)
		}
	}
}

func writeMarkdown(w io.Writer, changes []Change) {
	if len(changes) == 0 {
		fmt.Fprintln(w, "_No schema changes detected._")
		return
	}
	var breaking, nonBreaking []Change
	for _, c := range changes {
		if c.Severity == Breaking {
			breaking = append(breaking, c)
		} else {
			nonBreaking = append(nonBreaking, c)
		}
	}
	if len(breaking) > 0 {
		fmt.Fprintf(w, "### Breaking changes (%d)\n\n", len(breaking))
		writeMarkdownTable(w, breaking)
		fmt.Fprintln(w)
	}
	if len(nonBreaking) > 0 {
		fmt.Fprintf(w, "<details><summary>Non-breaking changes (%d)</summary>\n\n", len(nonBreaking))
		writeMarkdownTable(w, nonBreaking)
		fmt.Fprintln(w, "</details>")
	}
}

func writeMarkdownTable(w io.Writer, changes []Change) {
	fmt.Fprintln(w, "| Kind | Path | Description |")
	fmt.Fprintln(w, "|---|---|---|")
	for _, c := range changes {
		fmt.Fprintf(w, "| `%s` | `%s` | %s |\n",
			c.Kind, c.Path, strings.ReplaceAll(c.Message, "|", "\\|"))
	}
}
