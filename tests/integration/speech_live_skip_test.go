//go:build integration

package integration

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestElevenLabsLiveTests_SkipWhenKeyUnsetInCI runs the live ElevenLabs
// speech tests in a child process with CI set and ELEVENLABS_API_KEY removed.
// They must be reported as skipped, matching the optional Anthropic tests.
func TestElevenLabsLiveTests_SkipWhenKeyUnsetInCI(t *testing.T) {
	cmd := exec.Command(os.Args[0],
		"-test.run=^TestSpeech(SynthesizeNode_ElevenLabsLive|SynthesizeNode_ElevenLabsLiveStream|TranscribeNode_ElevenLabsLive)$",
		"-test.v",
		"-test.count=1",
	)
	cmd.Env = envWithoutKeys(os.Environ(), "ELEVENLABS_API_KEY")
	cmd.Env = append(cmd.Env, "CI=true", "GITHUB_ACTIONS=true")

	out, err := cmd.CombinedOutput()
	log := string(out)
	if err != nil {
		t.Fatalf("live ElevenLabs tests failed without ELEVENLABS_API_KEY (want skip): %v\n%s", err, log)
	}

	for _, name := range []string{
		"TestSpeechSynthesizeNode_ElevenLabsLive",
		"TestSpeechSynthesizeNode_ElevenLabsLiveStream",
		"TestSpeechTranscribeNode_ElevenLabsLive",
	} {
		if !strings.Contains(log, "--- SKIP: "+name) {
			t.Errorf("expected %s to be skipped\n%s", name, log)
		}
	}
	if strings.Contains(log, "--- FAIL:") {
		t.Fatalf("live ElevenLabs tests reported a failure without a key:\n%s", log)
	}
	if !strings.Contains(log, "ELEVENLABS_API_KEY not set, skipping optional ElevenLabs integration test") {
		t.Fatalf("expected the Anthropic-style skip message\n%s", log)
	}
}

// TestSkipIfNoElevenLabsKey_RunsWhenKeySet proves the live-test gate stays
// open when a key is present, including under CI. It does not call ElevenLabs.
func TestSkipIfNoElevenLabsKey_RunsWhenKeySet(t *testing.T) {
	if os.Getenv("PETALFLOW_ELEVENLABS_SKIP_PROBE") == "1" {
		skipIfNoElevenLabsKey(t)
		t.Log("elevenlabs live tests proceed when ELEVENLABS_API_KEY is set")
		return
	}

	cmd := exec.Command(os.Args[0],
		"-test.run=^TestSkipIfNoElevenLabsKey_RunsWhenKeySet$",
		"-test.v",
		"-test.count=1",
	)
	cmd.Env = append(envWithoutKeys(os.Environ(), "ELEVENLABS_API_KEY"),
		"PETALFLOW_ELEVENLABS_SKIP_PROBE=1",
		"ELEVENLABS_API_KEY=ek-present",
		"CI=true",
		"GITHUB_ACTIONS=true",
	)

	out, err := cmd.CombinedOutput()
	log := string(out)
	if err != nil {
		t.Fatalf("helper failed when ELEVENLABS_API_KEY was set: %v\n%s", err, log)
	}
	if strings.Contains(log, "--- SKIP:") {
		t.Fatalf("helper skipped even though ELEVENLABS_API_KEY was set:\n%s", log)
	}
	if !strings.Contains(log, "elevenlabs live tests proceed when ELEVENLABS_API_KEY is set") {
		t.Fatalf("helper did not continue into the test body:\n%s", log)
	}
}

// envWithoutKeys returns env with the named keys removed so a child test
// process cannot inherit a developer credential.
func envWithoutKeys(env []string, keys ...string) []string {
	drop := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		drop[key] = struct{}{}
	}
	filtered := make([]string, 0, len(env))
	for _, kv := range env {
		name, _, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		if _, skip := drop[name]; skip {
			continue
		}
		filtered = append(filtered, kv)
	}
	return filtered
}
