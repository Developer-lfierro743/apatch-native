package main

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestPIDAtomicArchive(t *testing.T) {
	dir := t.TempDir()

	source := filepath.Join(dir, "manifest.json")
	archive := filepath.Join(dir, "archive.json")

	if err := os.WriteFile(
		source, []byte("original"), 0600,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		archive, []byte("existing"), 0600,
	); err != nil {
		t.Fatal(err)
	}

	err := renamePIDStateNoReplace(source, archive)

	if !errors.Is(err, syscall.EEXIST) {
		t.Fatalf("expected collision rejection: %v", err)
	}

	data, err := os.ReadFile(archive)
	if err != nil || string(data) != "existing" {
		t.Fatal("existing archive modified")
	}

	data, err = os.ReadFile(source)
	if err != nil || string(data) != "original" {
		t.Fatal("source modified after collision")
	}

	if err := os.Remove(archive); err != nil {
		t.Fatal(err)
	}

	if err := renamePIDStateNoReplace(
		source, archive,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Lstat(source); !os.IsNotExist(err) {
		t.Fatal("source still exists after archival")
	}

	data, err = os.ReadFile(archive)
	if err != nil || string(data) != "original" {
		t.Fatal("archived content mismatch")
	}

	t.Log("APN_ATOMIC_ARCHIVAL_VERIFIED")
}
