package main

import (
    "os"
    "path/filepath"
    "runtime"
    "testing"
)
func TestSpeechExecutableValidation(t *testing.T) {
    if validateSpeechEXE("") == nil || validateSpeechEXE("speak.exe") == nil { t.Fatal("missing or relative executable allowed") }
    dir:=t.TempDir()
    path:=filepath.Join(dir,"speaker.exe")
    if err:=os.WriteFile(path,[]byte("test"),0600);err!=nil {t.Fatal(err)}
    if err:=validateSpeechEXE(path);err!=nil {t.Fatal(err)}
    if runtime.GOOS=="windows" && validateSpeechEXE(filepath.Join(dir,"bad.txt"))==nil {t.Fatal("extension check") }
}
