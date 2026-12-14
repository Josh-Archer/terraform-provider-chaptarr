package workflows

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestReleasePromotionNeedsConsumerReplay(t *testing.T) {
	t.Parallel()
	release := readRepoFile(t, ".github/workflows/release.yml")
	if !strings.Contains(release, "consumer-replay-gate:") {
		t.Fatal("release workflow is missing the consumer replay gate")
	}
	if !strings.Contains(release, "needs: consumer-replay-gate") {
		t.Fatal("signed release job does not wait for the consumer replay gate")
	}
	if !strings.Contains(release, "Consumer Replay") {
		t.Fatal("release gate does not look for the Consumer Replay check")
	}
	if strings.Contains(release, "workflow_dispatch:") && strings.Contains(release, "gh workflow run release.yml") {
		t.Fatal("release workflow must not dispatch itself")
	}
}

func TestCIRunsReplayAndBothEngines(t *testing.T) {
	t.Parallel()
	ci := readRepoFile(t, ".github/workflows/ci.yml")
	for _, needle := range []string{
		"name: Consumer Replay (arr-config)",
		"name: Acceptance Terraform (",
		"CHAPTARR_ENGINE: terraform",
		"bash ./scripts/test-consumer-replay.sh",
		"bash ./scripts/test-acceptance.sh",
		"terraform_version: ${{ matrix.terraform-version }}",
	} {
		if !strings.Contains(ci, needle) {
			t.Fatalf("ci.yml missing %q", needle)
		}
	}
	// The existing OpenTofu acceptance matrix stays in place.
	if strings.Count(ci, "chaptarr-version: \"0.9.929\"") < 1 ||
		!strings.Contains(ci, "chaptarr-version: \"0.9.925\"") ||
		!strings.Contains(ci, "chaptarr-version: \"0.9.914\"") {
		t.Fatal("OpenTofu acceptance matrix was reduced")
	}
}

func TestRegistryInstallChecksBothRegistries(t *testing.T) {
	t.Parallel()
	workflow := readRepoFile(t, ".github/workflows/registry-install.yml")
	for _, needle := range []string{
		"tool: [terraform, tofu]",
		"registry.opentofu.org/josh-archer/chaptarr",
		"registry.terraform.io/josh-archer/chaptarr",
		"zh:",
		"types: [published]",
	} {
		if !strings.Contains(workflow, needle) {
			t.Fatalf("registry-install.yml missing %q", needle)
		}
	}
	if strings.Contains(workflow, "pull_request:") {
		t.Fatal("registry install check must not run on pull requests")
	}
}

func TestLifecycleMatrixDocumentsEnginePins(t *testing.T) {
	t.Parallel()
	workflow := readRepoFile(t, ".github/workflows/lifecycle.yml")
	for _, needle := range []string{
		`engine_version: "1.11.2"`,
		`engine_version: "1.17.1"`,
		`engine_version: "1.13.9"`,
		"engine: terraform",
		"engine: tofu",
	} {
		if !strings.Contains(workflow, needle) {
			t.Fatalf("lifecycle.yml missing %q", needle)
		}
	}
}

func TestConsumerReplayRefusesAmbientTargets(t *testing.T) {
	t.Parallel()
	script := readRepoFile(t, "scripts/test-consumer-replay.sh")
	for _, needle := range []string{
		"discarding ambient Chaptarr endpoint",
		"refusing non-loopback target",
		"99.99.99",
		"filesystem_mirror",
		"test/consumer/arr-config",
	} {
		if !strings.Contains(script, needle) {
			t.Fatalf("consumer replay script missing %q", needle)
		}
	}
}

// goreleaserPins returns the version input of every goreleaser-action step.
// A step without distribution/version yields "" so an unpinned step fails.
func goreleaserPins(t *testing.T, workflow string) []string {
	t.Helper()
	var pins []string
	lines := strings.Split(workflow, "\n")
	for i, line := range lines {
		if !strings.Contains(line, "uses: goreleaser/goreleaser-action@") {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " -"))
		version, distribution := "", false
		for _, next := range lines[i+1:] {
			trimmed := strings.TrimSpace(next)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			if len(next)-len(strings.TrimLeft(next, " ")) < indent || strings.HasPrefix(trimmed, "- ") {
				break
			}
			if trimmed == "distribution: goreleaser" {
				distribution = true
			}
			if v, ok := strings.CutPrefix(trimmed, "version: "); ok {
				version = v
			}
		}
		if !distribution {
			version = ""
		}
		pins = append(pins, version)
	}
	return pins
}

func TestReleaseUsesSnapshotGoReleaserVersion(t *testing.T) {
	t.Parallel()
	snapshot := goreleaserPins(t, readRepoFile(t, ".github/workflows/ci.yml"))
	if len(snapshot) != 1 || snapshot[0] == "" {
		t.Fatalf("ci.yml release snapshot must pin exactly one GoReleaser version, got %q", snapshot)
	}
	release := goreleaserPins(t, readRepoFile(t, ".github/workflows/release.yml"))
	if len(release) != 2 {
		t.Fatalf("release.yml should have signed and unsigned GoReleaser steps, got %d", len(release))
	}
	for _, pin := range release {
		if pin != snapshot[0] {
			t.Fatalf("release.yml GoReleaser pin %q does not match the ci.yml snapshot pin %q", pin, snapshot[0])
		}
	}
}

// Secrets must reach scripts through env, never through template expansion
// in run: text, which writes them into the runner's generated script file.
var secretAsMappingValue = regexp.MustCompile(`^\s*[A-Za-z_][A-Za-z0-9_-]*: "?\$\{\{ secrets\.`)

func TestSecretsAreNotExpandedIntoScripts(t *testing.T) {
	t.Parallel()
	paths, err := filepath.Glob(filepath.Join("..", "..", ".github", "workflows", "*.yml"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no workflows found: %v", err)
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for n, line := range strings.Split(string(data), "\n") {
			if strings.Contains(line, "secrets.") && strings.Contains(line, "${{") && !secretAsMappingValue.MatchString(line) {
				t.Errorf("%s:%d expands a secret outside an env/with value: %s", filepath.Base(path), n+1, strings.TrimSpace(line))
			}
		}
	}
}

func TestConsumerReadinessCitesPinnedContract(t *testing.T) {
	t.Parallel()
	var manifest struct {
		Contract struct {
			Tag string `json:"tag"`
		} `json:"contract"`
	}
	if err := json.Unmarshal([]byte(readRepoFile(t, "compatibility/chaptarr.json")), &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Contract.Tag == "" {
		t.Fatal("compatibility/chaptarr.json has no contract tag")
	}
	doc := readRepoFile(t, "docs/consumer-readiness.md")
	for _, phrase := range []string{
		"contract is Chaptarr `" + manifest.Contract.Tag + "`",
		"The current pin, `" + manifest.Contract.Tag + "`",
	} {
		if !strings.Contains(doc, phrase) {
			t.Fatalf("docs/consumer-readiness.md must say %q to match compatibility/chaptarr.json", phrase)
		}
	}
}

func readRepoFile(t *testing.T, path string) string {
	t.Helper()
	root := filepath.Join("..", "..")
	data, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
