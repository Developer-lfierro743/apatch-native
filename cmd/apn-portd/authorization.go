package main

import (
	"fmt"
	"net"
	"os"
	"syscall"
)

func authorizePeer(conn net.Conn) error {
	unixConn, ok := conn.(*net.UnixConn)
	if !ok {
		return fmt.Errorf("unsupported connection type")
	}

	raw, err := unixConn.SyscallConn()
	if err != nil {
		return err
	}

	var cred *syscall.Ucred
	var credErr error

	err = raw.Control(func(fd uintptr) {
		cred, credErr = syscall.GetsockoptUcred(
			int(fd),
			syscall.SOL_SOCKET,
			syscall.SO_PEERCRED,
		)
	})

	if err != nil {
		return err
	}

	if credErr != nil {
		return credErr
	}

	if cred == nil {
		return fmt.Errorf("missing peer credentials")
	}

	expected := uint32(os.Geteuid())

	if cred.Uid != expected {
		return fmt.Errorf(
			"unauthorized peer: uid=%d pid=%d",
			cred.Uid,
			cred.Pid,
		)
	}

	return nil
}
