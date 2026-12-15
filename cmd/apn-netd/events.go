package main

import (
	"fmt"
	"syscall"
	"time"
)

func watchNetworkEvents(events chan<- struct{}, done <-chan struct{}) {
	const groups = 0x1 | 0x10 | 0x40 | 0x80

	fd, err := syscall.Socket(
		syscall.AF_NETLINK,
		syscall.SOCK_RAW|
			syscall.SOCK_CLOEXEC,
		syscall.NETLINK_ROUTE,
	)
	if err != nil {
		fmt.Println("Netlink unavailable:", err)
		return
	}
	defer syscall.Close(fd)

	err = syscall.Bind(fd, &syscall.SockaddrNetlink{
		Family: syscall.AF_NETLINK,
		Groups: groups,
	})
	if err != nil {
		fmt.Println("Netlink bind failed:", err)
		return
	}

	timeout := syscall.Timeval{Sec: 1}
	if err := syscall.SetsockoptTimeval(
		fd, syscall.SOL_SOCKET,
		syscall.SO_RCVTIMEO, &timeout,
	); err != nil {
		fmt.Println("Netlink timeout setup failed:", err)
		return
	}

	fmt.Println("APN_NETLINK_MONITOR_READY")

	buf := make([]byte, 65536)

	for {
		select {
		case <-done:
			return
		default:
		}

		n, _, err := syscall.Recvfrom(fd, buf, 0)
		if err == syscall.EAGAIN ||
			err == syscall.EINTR {
			continue
		}
		if err != nil {
			fmt.Println("Netlink receive failed:", err)
			return
		}
		if n == 0 {
			continue
		}

		select {
		case events <- struct{}{}:
		default:
		}

		time.Sleep(150 * time.Millisecond)
	}
}
