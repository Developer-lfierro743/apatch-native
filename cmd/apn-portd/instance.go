package main

import (
	"fmt"
	"os"
	"syscall"
)

func acquireInstance(path string) (*os.File, error) {
	fd, err := syscall.Open(
		path,
		syscall.O_CREAT|
			syscall.O_RDWR|
			syscall.O_CLOEXEC|
			syscall.O_NOFOLLOW,
		0600,
	)

	if err != nil {
		return nil, err
	}

	f := os.NewFile(uintptr(fd), path)

	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}

	stat, ok := info.Sys().(*syscall.Stat_t)

	if !ok ||
		!info.Mode().IsRegular() ||
		stat.Uid != uint32(os.Geteuid()) ||
		stat.Nlink != 1 ||
		info.Mode().Perm() != 0600 {

		f.Close()
		return nil, fmt.Errorf("unsafe instance lock")
	}

	if err := syscall.Flock(
		fd,
		syscall.LOCK_EX|syscall.LOCK_NB,
	); err != nil {
		f.Close()
		return nil, fmt.Errorf(
			"cannot acquire instance lock: %w", err,
		)
	}

	return f, nil
}

func recoverSocket(path string) error {
	info, err := os.Lstat(path)

	if os.IsNotExist(err) {
		return nil
	}

	if err != nil {
		return err
	}

	if info.Mode()&os.ModeSocket == 0 {
		return fmt.Errorf(
			"refusing to remove non-socket path: %s",
			path,
		)
	}

	stat, ok := info.Sys().(*syscall.Stat_t)

	if !ok || stat.Uid != uint32(os.Geteuid()) {
		return fmt.Errorf("unsafe socket ownership")
	}

	return os.Remove(path)
}
