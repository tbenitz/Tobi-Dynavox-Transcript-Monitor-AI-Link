package main

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"
)

// Keep launching deterministic: select a real installed .exe, without a
// shell or user-controlled arguments. This command never receives transcript
// contents as arguments: the clipboard is the only handoff.
func validateSpeechEXE(path string) error {
    if path == "" { return fmt.Errorf("Choose the clipboard speech EXE in Settings > Output.") }
    if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".exe") {
        return fmt.Errorf("Select a full Windows .exe file path (not a shortcut or installer).")
    }
    stat, err := os.Stat(path)
    if err != nil || stat.IsDir() { return fmt.Errorf("The speech executable does not exist: %s", path) }
    return nil
}
