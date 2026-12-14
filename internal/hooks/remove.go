package hooks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Remove undoes Setup for one provider. Removing a hook that isn't installed
// is not an error.
func Remove(provider string) error {
	switch provider {
	case "claude":
		return RemoveClaude()
	case "opencode":
		return RemoveOpencode()
	case "pi":
		return RemovePi()
	default:
		return fmt.Errorf("unknown provider: %s", provider)
	}
}

func RemoveAll() []error {
	var errs []error
	for _, fn := range []func() error{RemoveClaude, RemoveOpencode, RemovePi} {
		if err := fn(); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

func RemoveClaude() error {
	path, err := claudeSettingsPath()
	if err != nil {
		return err
	}
	return removeCommandHook(path, claudeHookEvent, claudeHookCommand)
}

func RemoveOpencode() error {
	pluginPath, configPath, err := opencodePaths()
	if err != nil {
		return err
	}
	// The config entry goes first: an entry left pointing at a deleted plugin
	// is worse than a plugin file nothing loads.
	if err := removeOpencodePlugin(configPath, pluginPath); err != nil {
		return err
	}
	return removeFile(pluginPath)
}

func RemovePi() error {
	path, err := piExtensionPath()
	if err != nil {
		return err
	}
	return removeFile(path)
}

func removeFile(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	return nil
}

// removeCommandHook takes the hook entries that run command out of eventName
// in a settings.json. Every other hook and key is kept as it was written, a
// matcher or event left with no hooks is dropped, and a file that doesn't
// have the hook is not rewritten.
func removeCommandHook(settingsPath, eventName, command string) error {
	data, err := os.ReadFile(settingsPath)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && len(bytes.TrimSpace(data)) == 0) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", settingsPath, err)
	}

	raw := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("parse %s: %w", settingsPath, err)
	}
	hooksRaw, ok := raw["hooks"]
	if !ok {
		return nil
	}
	hooksMap := map[string]json.RawMessage{}
	if err := json.Unmarshal(hooksRaw, &hooksMap); err != nil {
		return fmt.Errorf("parse hooks in %s: %w", settingsPath, err)
	}
	eventRaw, ok := hooksMap[eventName]
	if !ok {
		return nil
	}
	var matchers []json.RawMessage
	if err := json.Unmarshal(eventRaw, &matchers); err != nil {
		return fmt.Errorf("parse %s hooks in %s: %w", eventName, settingsPath, err)
	}

	changed := false
	kept := make([]json.RawMessage, 0, len(matchers))
	for _, rawMatcher := range matchers {
		// Matchers and entries stay as raw JSON so fields threadman doesn't
		// model survive. One that doesn't parse isn't ours, and is kept.
		matcher := map[string]json.RawMessage{}
		var entries []json.RawMessage
		if json.Unmarshal(rawMatcher, &matcher) != nil || json.Unmarshal(matcher["hooks"], &entries) != nil {
			kept = append(kept, rawMatcher)
			continue
		}

		rest := make([]json.RawMessage, 0, len(entries))
		for _, rawEntry := range entries {
			var entry hookEntry
			if json.Unmarshal(rawEntry, &entry) == nil && entry.Command == command {
				continue
			}
			rest = append(rest, rawEntry)
		}
		if len(rest) == len(entries) {
			kept = append(kept, rawMatcher)
			continue
		}
		changed = true
		if len(rest) == 0 {
			continue
		}
		if matcher["hooks"], err = json.Marshal(rest); err != nil {
			return err
		}
		updated, err := json.Marshal(matcher)
		if err != nil {
			return err
		}
		kept = append(kept, updated)
	}
	if !changed {
		return nil
	}

	if len(kept) == 0 {
		delete(hooksMap, eventName)
	} else if hooksMap[eventName], err = json.Marshal(kept); err != nil {
		return err
	}
	if len(hooksMap) == 0 {
		delete(raw, "hooks")
	} else if raw["hooks"], err = json.Marshal(hooksMap); err != nil {
		return err
	}

	out, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(settingsPath, out, 0600)
}

// removeOpencodePlugin takes pluginPath out of the plugin list in opencode's
// config, leaving every other plugin and key alone.
func removeOpencodePlugin(configPath, pluginPath string) error {
	data, err := os.ReadFile(configPath)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && len(bytes.TrimSpace(data)) == 0) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read opencode config: %w", err)
	}

	raw := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("parse opencode config: %w", err)
	}
	pluginsRaw, ok := raw["plugin"]
	if !ok {
		return nil
	}
	// Entries stay raw: a plugin can be listed as something other than a
	// plain path, and those aren't ours.
	var plugins []json.RawMessage
	if err := json.Unmarshal(pluginsRaw, &plugins); err != nil {
		return fmt.Errorf("parse plugin list: %w", err)
	}

	rest := make([]json.RawMessage, 0, len(plugins))
	for _, p := range plugins {
		var path string
		if json.Unmarshal(p, &path) == nil && path == pluginPath {
			continue
		}
		rest = append(rest, p)
	}
	if len(rest) == len(plugins) {
		return nil
	}

	if len(rest) == 0 {
		delete(raw, "plugin")
	} else if raw["plugin"], err = json.Marshal(rest); err != nil {
		return err
	}
	out, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath, out, 0600)
}
