package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

var crypt = syscall.NewLazyDLL("crypt32.dll")

type dataBlob struct {
	Size uint32
	Data *byte
}

func protectAI(data []byte, decrypt bool) ([]byte, error) {
	if len(data) == 0 || len(data) > 8<<20 {
		return nil, fmt.Errorf("Invalid credential data size")
	}
	in := dataBlob{uint32(len(data)), &data[0]}
	var out dataBlob
	name := "CryptProtectData"
	if decrypt {
		name = "CryptUnprotectData"
	}
	r := call(crypt, name, p(unsafe.Pointer(&in)), 0, 0, 0, 0, 1, p(unsafe.Pointer(&out))) // CRYPTPROTECT_UI_FORBIDDEN; current Windows user
	runtime.KeepAlive(data)
	if r == 0 {
		return nil, fmt.Errorf("Windows credential encryption/decryption failed")
	}
	defer call(kernel, "LocalFree", p(unsafe.Pointer(out.Data)))
	if out.Data == nil || out.Size > 8<<20 {
		return nil, fmt.Errorf("Invalid encrypted credential response")
	}
	v := append([]byte(nil), unsafe.Slice(out.Data, int(out.Size))...)
	if decrypt {
		clear(unsafe.Slice(out.Data, int(out.Size)))
	}
	return v, nil
}
func aiStorePath() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" || !filepath.IsAbs(base) {
		return "", fmt.Errorf("Windows LocalAppData unavailable; credentials cannot be saved")
	}
	return filepath.Join(base, "SecondMemory", "ai-profiles.dpapi"), nil
}
func loadAIProfiles() ([]aiProfile, error) {
	path, e := aiStorePath()
	if e != nil {
		return nil, e
	}
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	raw, e := protectAI(b, true)
	if e != nil {
		return nil, e
	}
	defer clear(raw)
	var v []aiProfile
	if json.Unmarshal(raw, &v) != nil {
		return nil, fmt.Errorf("Could not read AI profiles")
	}
	return v, nil
}
func saveAIProfiles(v []aiProfile) error {
	path, e := aiStorePath()
	if e != nil {
		return e
	}
	raw, e := json.Marshal(v)
	if e != nil {
		return e
	}
	defer clear(raw)
	enc, e := protectAI(raw, false)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	return atomicWrite(path, enc)
}
