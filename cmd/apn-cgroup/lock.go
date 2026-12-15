package main

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

const resourceRuntimeDir = "/data/adb/apatch-native/runtime"
const resourceLockPath = resourceRuntimeDir + "/cgroup.lock"

type ResourceLock struct {
	file *os.File
}

func validatePrivateDirectory(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}

	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("unsafe directory: %s", path)
	}

	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("cannot inspect ownership: %s", path)
	}

	if stat.Uid != 0 || stat.Gid != 0 {
		return fmt.Errorf("directory must be root-owned: %s", path)
	}

	if info.Mode().Perm() != 0700 {
		return fmt.Errorf("unsafe directory permissions: %s", path)
	}

	return nil
}

func acquireResourceLock() (*ResourceLock, error) {
	if os.Geteuid() != 0 {
		return nil, fmt.Errorf("root privileges required")
	}

	for _, path := range []string{
		"/data/adb/apatch-native",
		resourceRuntimeDir,
	} {
		if err := validatePrivateDirectory(path); err != nil {
			return nil, err
		}
	}

	fd, err := syscall.Open(
		resourceLockPath,
		syscall.O_RDWR|
			syscall.O_CREAT|
			syscall.O_CLOEXEC|
			syscall.O_NOFOLLOW|
			syscall.O_NONBLOCK,
		0600,
	)
	if err != nil {
		return nil, err
	}

	file := os.NewFile(uintptr(fd), resourceLockPath)

	var stat syscall.Stat_t

	if err := syscall.Fstat(fd, &stat); err != nil {
		file.Close()
		return nil, err
	}

	if stat.Mode&syscall.S_IFMT != syscall.S_IFREG ||
		stat.Uid != 0 ||
		stat.Gid != 0 ||
		stat.Mode&0777 != 0600 ||
		stat.Nlink != 1 {

		file.Close()
		return nil, fmt.Errorf("unsafe resource lock file")
	}

	err = syscall.Flock(
		fd,
		syscall.LOCK_EX|syscall.LOCK_NB,
	)

	if err != nil {
		file.Close()

		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, fmt.Errorf(
				"resource lifecycle operation already active",
			)
		}

		return nil, err
	}

	return &ResourceLock{file: file}, nil
}

func (lock *ResourceLock) Close() error {
	return lock.file.Close()
}
