package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
)

func validatePIDStateDirectory() error {
	if err := validatePrivateDirectory(
		"/data/adb/apatch-native",
	); err != nil {
		return err
	}

	return validatePrivateDirectory(resourceRuntimeDir)
}

func decodePIDState(data []byte) (PIDActivationState, error) {
	var state PIDActivationState

	if len(data) > maxResourceStateSize {
		return state, fmt.Errorf("PID state exceeds size limit")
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
		return state, fmt.Errorf("unexpected trailing PID state data")
	}

	return state, validatePIDActivationState(state)
}

func loadPIDState() (PIDActivationState, error) {
	var state PIDActivationState

	if os.Geteuid() != 0 {
		return state, fmt.Errorf("root privileges required")
	}

	if err := validatePIDStateDirectory(); err != nil {
		return state, err
	}

	fd, err := syscall.Open(
		pidStatePath,
		syscall.O_RDONLY|
			syscall.O_CLOEXEC|
			syscall.O_NOFOLLOW|
			syscall.O_NONBLOCK,
		0,
	)
	if err != nil {
		return state, err
	}

	file := os.NewFile(uintptr(fd), pidStatePath)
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

	return decodePIDState(data)
}

// Caller must hold the resource lifecycle lock.
func savePIDState(state PIDActivationState) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("root privileges required")
	}

	if err := validatePIDStateDirectory(); err != nil {
		return err
	}

	if err := validatePIDActivationState(state); err != nil {
		return err
	}

	bootID, err := currentBootID()
	if err != nil {
		return err
	}

	if state.BootID != bootID {
		return fmt.Errorf("stale PID activation identity")
	}

	previous, err := loadPIDState()

	switch {
	case err == nil:
		if err := validatePIDStateTransition(
			previous, state,
		); err != nil {
			return err
		}

	case errors.Is(err, os.ErrNotExist):
		if state.Phase != "pending" &&
			state.Phase != "external" {
			return fmt.Errorf(
				"invalid initial PID activation phase",
			)
		}

	default:
		return fmt.Errorf("existing PID state rejected: %w", err)
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	data = append(data, '\n')

	if len(data) > maxResourceStateSize {
		return fmt.Errorf("PID state exceeds size limit")
	}

	file, err := os.CreateTemp(
		resourceRuntimeDir,
		".pids-state-",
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

	if err := os.Rename(temp, pidStatePath); err != nil {
		return err
	}

	return syncResourceDirectory()
}
