package cmd

import (
	"fmt"
	"strings"

	"github.com/InazumaV/V2bX/common/exec"
)

const (
	red    = "\033[0;31m"
	green  = "\033[0;32m"
	yellow = "\033[0;33m"
	cyan   = "\033[0;36m"
	plain  = "\033[0m"
)

func checkRunning() (bool, error) {
	o, err := exec.RunCommandByShell("systemctl is-active V2bX.service")
	state := strings.TrimSpace(o)
	if state == "active" {
		return true, nil
	}
	if state == "inactive" || state == "failed" || state == "activating" || state == "deactivating" || state == "unknown" {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return false, nil
}

func Err(msg ...any) string {
	return red + fmt.Sprint(msg...) + plain
}

func Ok(msg ...any) string {
	return green + fmt.Sprint(msg...) + plain
}

func Warn(msg ...any) string {
	return yellow + fmt.Sprint(msg...) + plain
}

func Info(msg ...any) string {
	return cyan + fmt.Sprint(msg...) + plain
}
