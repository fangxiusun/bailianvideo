package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func detach() {
	exePath, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get path: %v\n", err)
		os.Exit(1)
	}
	exePath, _ = filepath.Abs(exePath)
	var args []string
	for _, arg := range os.Args[1:] {
		if arg != "-daemon" && arg != "--daemon" &&
			!strings.HasPrefix(arg, "-daemon=") && !strings.HasPrefix(arg, "--daemon=") {
			args = append(args, arg)
		}
	}
	cmd := exec.Command(exePath, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP | 0x00000008,
	}
	cmd.Stdin = nil
	logFile, err := os.OpenFile(filepath.Join(filepath.Dir(exePath), "bailianvideo-web.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err == nil {
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	} else {
		cmd.Stdout = nil
		cmd.Stderr = nil
	}
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start daemon: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("PID: %d\n", cmd.Process.Pid)
}
