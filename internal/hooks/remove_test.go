package hooks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const ourHook = "threadman ingest --provider claude"

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// fakeHome points the home directory, on every platform, at a temp folder.
func fakeHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PI_CODING_AGENT_DIR", "")
	return home
}

func TestRemoveCommandHookLeavesOtherHooks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	writeFile(t, path, `{
  "theme": "dark",
  "hooks": {
    "SessionStart": [{"matcher": "^startup$", "hooks": [{"type": "command", "command": "keep-me", "timeout": 10}]}],
    "Stop": [{"matcher": "", "hooks": [{"type": "command", "command": "other", "async": true}]}]
  }
}`)
	if err := mergeCommandHook(path, "Stop", ourHook); err != nil {
		t.Fatal(err)
	}

	if err := removeCommandHook(path, "Stop", ourHook); err != nil {
		t.Fatalf("remove: %v", err)
	}

	got := readSettings(t, path)
	if got["theme"] != "dark" {
		t.Errorf("top-level key lost: %v", got["theme"])
	}
	hooks := got["hooks"].(map[string]any)
	start := hooks["SessionStart"].([]any)[0].(map[string]any)
	if timeout := start["hooks"].([]any)[0].(map[string]any)["timeout"]; timeout != float64(10) {
		t.Errorf("another event's hook changed: timeout = %v", timeout)
	}
	stop := hooks["Stop"].([]any)
	if len(stop) != 1 {
		t.Fatalf("Stop matchers: got %d, want only the other tool's", len(stop))
	}
	other := stop[0].(map[string]any)["hooks"].([]any)[0].(map[string]any)
	if other["command"] != "other" || other["async"] != true {
		t.Errorf("the other Stop hook changed: %v", other)
	}
}

func TestRemoveCommandHookDropsWhatItEmptied(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	writeFile(t, path, `{"theme": "dark"}`)
	if err := mergeCommandHook(path, "Stop", ourHook); err != nil {
		t.Fatal(err)
	}

	if err := removeCommandHook(path, "Stop", ourHook); err != nil {
		t.Fatalf("remove: %v", err)
	}

	got := readSettings(t, path)
	if _, ok := got["hooks"]; ok {
		t.Errorf("an empty hooks key was left behind: %v", got["hooks"])
	}
	if got["theme"] != "dark" {
		t.Errorf("top-level key lost: %v", got["theme"])
	}
}

// Someone may have moved our hook into a matcher next to their own.
func TestRemoveCommandHookFromASharedMatcher(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	writeFile(t, path, `{"hooks": {"Stop": [{"matcher": "", "label": "mine", "hooks": [
  {"type": "command", "command": "other", "timeout": 5},
  {"type": "command", "command": "`+ourHook+`"}
]}]}}`)

	if err := removeCommandHook(path, "Stop", ourHook); err != nil {
		t.Fatalf("remove: %v", err)
	}

	matcher := readSettings(t, path)["hooks"].(map[string]any)["Stop"].([]any)[0].(map[string]any)
	if matcher["label"] != "mine" {
		t.Errorf("matcher field lost: %v", matcher["label"])
	}
	entries := matcher["hooks"].([]any)
	if len(entries) != 1 {
		t.Fatalf("hooks in the matcher: got %d, want 1", len(entries))
	}
	if entry := entries[0].(map[string]any); entry["command"] != "other" || entry["timeout"] != float64(5) {
		t.Errorf("the other hook changed: %v", entry)
	}
}

func TestRemoveCommandHookWithNothingToRemove(t *testing.T) {
	dir := t.TempDir()

	missing := filepath.Join(dir, "none", "settings.json")
	if err := removeCommandHook(missing, "Stop", ourHook); err != nil {
		t.Errorf("missing file: %v", err)
	}
	if exists(missing) {
		t.Error("a settings file was created")
	}

	// A file without our hook must come through byte for byte, formatting
	// and all.
	path := filepath.Join(dir, "settings.json")
	content := "{\n\t\"hooks\": {\"Stop\": [{\"matcher\": \"\", \"hooks\": [{\"type\": \"command\", \"command\": \"other\"}]}]}\n}\n"
	writeFile(t, path, content)
	if err := removeCommandHook(path, "Stop", ourHook); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if got, _ := os.ReadFile(path); string(got) != content {
		t.Errorf("file was rewritten:\n%s", got)
	}
}

func TestRemoveClaudeUndoesSetup(t *testing.T) {
	home := fakeHome(t)
	path := filepath.Join(home, ".claude", "settings.json")
	writeFile(t, path, `{"model": "opus"}`)

	if err := SetupClaude(); err != nil {
		t.Fatal(err)
	}
	if _, ok := readSettings(t, path)["hooks"]; !ok {
		t.Fatal("setup wrote no hook")
	}
	for i := range 2 {
		if err := RemoveClaude(); err != nil {
			t.Fatalf("RemoveClaude #%d: %v", i+1, err)
		}
	}

	got := readSettings(t, path)
	if _, ok := got["hooks"]; ok {
		t.Errorf("hook left behind: %v", got["hooks"])
	}
	if got["model"] != "opus" {
		t.Errorf("setting lost: %v", got["model"])
	}
}

func TestRemoveOpencodeUndoesSetup(t *testing.T) {
	home := fakeHome(t)
	config := filepath.Join(home, ".config", "opencode", "opencode.json")
	plugin := filepath.Join(home, ".config", "opencode", "plugins", "threadman.ts")
	writeFile(t, config, `{"theme": "dark", "plugin": ["someone-elses-plugin"]}`)
	if err := SetupOpencode(); err != nil {
		t.Fatal(err)
	}
	if !exists(plugin) {
		t.Fatal("setup wrote no plugin")
	}
	list := readSettings(t, config)["plugin"].([]any)
	if len(list) != 2 {
		t.Fatalf("plugins after setup: %v", list)
	}
	// A plugin can also be listed with options. Remove has to leave an entry
	// like that alone.
	ours, err := json.Marshal(list[1])
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, config, `{"theme": "dark", "plugin": ["someone-elses-plugin", ["with-options", {"a": 1}], `+string(ours)+`]}`)

	for i := range 2 {
		if err := RemoveOpencode(); err != nil {
			t.Fatalf("RemoveOpencode #%d: %v", i+1, err)
		}
	}

	if exists(plugin) {
		t.Error("plugin file left behind")
	}
	got := readSettings(t, config)
	if got["theme"] != "dark" {
		t.Errorf("setting lost: %v", got["theme"])
	}
	rest := got["plugin"].([]any)
	if len(rest) != 2 || rest[0] != "someone-elses-plugin" {
		t.Fatalf("other plugins changed: %v", rest)
	}
	if opts, ok := rest[1].([]any); !ok || len(opts) != 2 || opts[0] != "with-options" {
		t.Errorf("plugin with options changed: %v", rest[1])
	}
}

func TestRemoveOpencodeDropsAnEmptyPluginList(t *testing.T) {
	home := fakeHome(t)
	config := filepath.Join(home, ".config", "opencode", "opencode.json")

	if err := SetupOpencode(); err != nil {
		t.Fatal(err)
	}
	if err := RemoveOpencode(); err != nil {
		t.Fatal(err)
	}

	if _, ok := readSettings(t, config)["plugin"]; ok {
		t.Error("an empty plugin list was left behind")
	}
}

func TestRemovePiUndoesSetup(t *testing.T) {
	agentDir := t.TempDir()
	t.Setenv("PI_CODING_AGENT_DIR", agentDir)
	ext := filepath.Join(agentDir, "extensions", "threadman.ts")
	neighbour := filepath.Join(agentDir, "extensions", "other.ts")
	writeFile(t, neighbour, "export default function () {}\n")

	if err := SetupPi(); err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		if err := RemovePi(); err != nil {
			t.Fatalf("RemovePi #%d: %v", i+1, err)
		}
	}

	if exists(ext) {
		t.Error("extension left behind")
	}
	if !exists(neighbour) {
		t.Error("another extension was removed")
	}
}

func TestRemoveUnknownProvider(t *testing.T) {
	if err := Remove("nope"); err == nil {
		t.Error("want an error for an unknown provider")
	}
}
