package main

import (
	"context"
	"fmt"
	"github.com/vulnix0x4/a-better-antivirus/internal/paths"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func defenderCommand(executable string, args ...string) (string, error) {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(system, executable), args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return string(out), ctx.Err()
	}
	return strings.TrimSpace(string(out)), err
}

func defenderStatus() []field {
	rows := []field{{"Scope", "Registry preferences do not prove Defender is fully disabled."}}
	for _, p := range defenderPolicies {
		key, err := registry.OpenKey(registry.LOCAL_MACHINE, strings.TrimPrefix(p.path, `HKLM\`), registry.QUERY_VALUE|registry.WOW64_64KEY)
		value := "Not configured"
		if err == nil {
			n, _, e := key.GetIntegerValue(p.name)
			key.Close()
			if e == nil {
				value = fmt.Sprint(n)
			} else if e != registry.ErrNotExist {
				value = "Read failed: " + e.Error()
			}
		} else if err != registry.ErrNotExist {
			value = "Read failed: " + err.Error()
		}
		rows = append(rows, field{p.name, value})
	}
	out, err := defenderCommand(`WindowsPowerShell\v1.0\powershell.exe`, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference='Stop'; Get-MpComputerStatus | Format-List AMServiceEnabled,AntivirusEnabled,RealTimeProtectionEnabled,BehaviorMonitorEnabled,OnAccessProtectionEnabled,IsTamperProtected,AMRunningMode | Out-String -Width 200`)
	if err != nil {
		rows = append(rows, field{"Status check failed", fmt.Sprintf("%v: %s", err, out)})
		return rows
	}
	for _, line := range strings.Split(out, "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok {
			rows = append(rows, field{strings.TrimSpace(k), strings.TrimSpace(v)})
		}
	}
	return rows
}

func setDefenderPolicies(disable bool) []field {
	var rows []field
	for i, p := range defenderPolicies {
		out, err := defenderCommand("reg.exe", defenderArgs(i, disable)...)
		result := "Command completed; check reported status below"
		if err != nil {
			result = fmt.Sprintf("FAILED: %v: %s", err, out)
		}
		rows = append(rows, field{"Write / " + p.name, result})
	}
	if !disable {
		rows = append(rows, excludeInstalledABA()...)
	}
	return append(rows, defenderStatus()...)
}

// Exclude only existing installed executables, never a directory or process's IO.
func excludeInstalledABA() []field {
	var rows []field
	for _, path := range []string{paths.InstalledCLI(), paths.InstalledService(), paths.InstalledApp(), filepath.Join(paths.InstallDir(), "aba-native.exe")} {
		fi, err := os.Lstat(path)
		if err != nil || !fi.Mode().IsRegular() {
			rows = append(rows, field{"Exclusion / " + path, "Skipped: installed executable not found"})
			continue
		}
		if strings.ContainsAny(path, "*?[]\r\n") {
			rows = append(rows, field{"Exclusion / " + path, "Skipped: unsupported path"})
			continue
		}
		quoted := "'" + strings.ReplaceAll(path, "'", "''") + "'"
		script := "$ErrorActionPreference='Stop'; $p=" + quoted + "; Add-MpPreference -ExclusionPath $p; if (@((Get-MpPreference).ExclusionPath) -notcontains $p) { throw 'Exclusion could not be verified' }; 'Verified in Defender preferences'"
		out, e := defenderCommand(`WindowsPowerShell\v1.0\powershell.exe`, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", script)
		if e != nil {
			out = fmt.Sprintf("FAILED: %v: %s", e, out)
		}
		rows = append(rows, field{"Exclusion / " + path, out})
	}
	return rows
}
