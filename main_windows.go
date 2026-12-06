package main

import (
	"context"
	"fmt"
	"github.com/vulnix0x4/a-better-antivirus/internal/paths"
	"golang.org/x/sys/windows/registry"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func explorerMenu(enable bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	for _, kind := range []string{"*", "Directory"} {
		base := `Software\Classes\` + kind + `\shell\ABA.Scan`
		if !enable {
			for _, key := range []string{base + `\command`, base} {
				if e := registry.DeleteKey(registry.CURRENT_USER, key); e != nil && e != registry.ErrNotExist {
					return e
				}
			}
			continue
		}
		k, _, e := registry.CreateKey(registry.CURRENT_USER, base, registry.SET_VALUE)
		if e != nil {
			return e
		}
		e = k.SetStringValue("", "Scan with ABA")
		k.Close()
		if e != nil {
			return e
		}
		k, _, e = registry.CreateKey(registry.CURRENT_USER, base+`\command`, registry.SET_VALUE)
		if e != nil {
			return e
		}
		e = k.SetStringValue("", fmt.Sprintf(`"%s" --scan="%%1"`, exe))
		k.Close()
		if e != nil {
			return e
		}
	}
	return nil
}

func protectionRows() []field {
	rows := defenderStatus()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(paths.InstallDir(), "yara", "yara64.exe"), "--version")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.CombinedOutput()
	status := strings.TrimSpace(string(out))
	if err != nil {
		status = "Unavailable: " + err.Error()
	}
	return append([]field{{"YARA engine", status}, {"Dashboard scope", "ABA service and health appear below; Defender status is independently reported."}}, rows...)
}
