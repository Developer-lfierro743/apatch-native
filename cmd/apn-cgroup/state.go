package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

const resourceStatePath = resourceRuntimeDir + "/cgroup-state.json"
const resourceProbeStatePath = resourceRuntimeDir + "/cgroup-state.probe.json"

const resourceStateSchema = 1
const maxResourceStateSize = 64 * 1024

type OwnedGroup struct {
	Hierarchy   int      `json:"hierarchy"`
	Controllers []string `json:"controllers"`
	Path        string   `json:"path"`
	Device      uint64   `json:"device"`
	Inode       uint64   `json:"inode"`
}

type ResourceState struct {
	Schema  int          `json:"schema"`
	Backend string       `json:"backend"`
	BootID  string       `json:"boot_id"`
	State   string       `json:"state"`
	Groups  []OwnedGroup `json:"groups"`
}

var bootIDPattern = regexp.MustCompile(
	`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`,
)

func currentBootID() (string, error) {
	data, err := os.ReadFile(
		"/proc/sys/kernel/random/boot_id",
	)
	if err != nil {
		return "", err
	}

	value := strings.TrimSpace(string(data))

	if !bootIDPattern.MatchString(value) {
		return "", fmt.Errorf("invalid host boot identity")
	}

	return value, nil
}

func validateStatePath(path string) error {
	switch path {
	case resourceStatePath, resourceProbeStatePath:
	default:
		return fmt.Errorf("unsupported resource state path")
	}

	if err := validatePrivateDirectory(
		"/data/adb/apatch-native",
	); err != nil {
		return err
	}

	return validatePrivateDirectory(resourceRuntimeDir)
}

func validateResourceState(state ResourceState) error {
	if state.Schema != resourceStateSchema {
		return fmt.Errorf("unsupported resource state schema")
	}

	if state.Backend != "hybrid" {
		return fmt.Errorf("unsupported resource backend")
	}

	if !bootIDPattern.MatchString(state.BootID) {
		return fmt.Errorf("invalid state boot identity")
	}

	switch state.State {
	case "creating", "ready", "removing":
	default:
		return fmt.Errorf("invalid transaction state")
	}

	if len(state.Groups) > 64 {
		return fmt.Errorf("too many resource groups")
	}

	seen := make(map[int]bool)

	for _, group := range state.Groups {
		if group.Hierarchy <= 0 ||
			group.Device == 0 ||
			group.Inode == 0 {
			return fmt.Errorf("invalid group identity")
		}

		if seen[group.Hierarchy] {
			return fmt.Errorf("duplicate hierarchy")
		}

		seen[group.Hierarchy] = true

		if !filepath.IsAbs(group.Path) ||
			filepath.Clean(group.Path) != group.Path ||
			filepath.Base(group.Path) != "apatch-native" {
			return fmt.Errorf("invalid resource group path")
		}

		if len(group.Controllers) == 0 {
			return fmt.Errorf("missing group controllers")
		}
	}

	return nil
}

func validateStateFile(file *os.File) error {
	var st syscall.Stat_t

	if err := syscall.Fstat(
		int(file.Fd()), &st,
	); err != nil {
		return err
	}

	if st.Mode&syscall.S_IFMT != syscall.S_IFREG ||
		st.Uid != 0 ||
		st.Gid != 0 ||
		st.Mode&07777 != 0600 ||
		st.Nlink != 1 {
		return fmt.Errorf("unsafe resource state file")
	}

	if st.Size > maxResourceStateSize {
		return fmt.Errorf("resource state file too large")
	}

	return nil
}

func loadResourceState(path string) (ResourceState, error) {
	var state ResourceState

	if err := validateStatePath(path); err != nil {
		return state, err
	}

	fd, err := syscall.Open(
		path,
		syscall.O_RDONLY|
			syscall.O_CLOEXEC|
			syscall.O_NOFOLLOW|
			syscall.O_NONBLOCK,
		0,
	)
	if err != nil {
		return state, err
	}

	file := os.NewFile(uintptr(fd), path)
	defer file.Close()

	if err := validateStateFile(file); err != nil {
		return state, err
	}

	data, err := io.ReadAll(
		io.LimitReader(file, maxResourceStateSize+1),
	)
	if err != nil {
		return state, err
	}

	if len(data) > maxResourceStateSize {
		return state, fmt.Errorf("resource state exceeds size limit")
	}

	if err := rejectDuplicateJSONKeys(data); err != nil {
		return state, err
	}

	decoder := json.NewDecoder(bytes.NewReader(data))

	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&state); err != nil {
		return state, err
	}

	var extra any

	if err := decoder.Decode(&extra); err != io.EOF {
		return state, fmt.Errorf("unexpected trailing state data")
	}

	return state, validateResourceState(state)
}

func syncResourceDirectory() error {
	dir, err := os.Open(resourceRuntimeDir)
	if err != nil {
		return err
	}

	return errors.Join(dir.Sync(), dir.Close())
}

func saveResourceState(
	path string,
	state ResourceState,
) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("root privileges required")
	}

	if err := validateStatePath(path); err != nil {
		return err
	}

	if err := validateResourceState(state); err != nil {
		return err
	}

	// Never replace an invalid existing state file.
	if _, err := loadResourceState(path); err != nil &&
		!errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("existing state rejected: %w", err)
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	data = append(data, '\n')

	if len(data) > maxResourceStateSize {
		return fmt.Errorf("resource state exceeds size limit")
	}

	file, err := os.CreateTemp(
		resourceRuntimeDir,
		".cgroup-state-",
	)
	if err != nil {
		return err
	}

	temp := file.Name()

	defer os.Remove(temp)
	defer file.Close()

	if err := file.Chown(0, 0); err != nil {
		return err
	}

	if err := file.Chmod(0600); err != nil {
		return err
	}

	if _, err := file.Write(data); err != nil {
		return err
	}

	if err := file.Sync(); err != nil {
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	if err := os.Rename(temp, path); err != nil {
		return err
	}

	return syncResourceDirectory()
}
