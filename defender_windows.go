package main

import (
	"context"
	"encoding/json"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

type driverUpdate struct {
	ID       string
	Revision int
	Title    string
	Eula     string
}

func driverPowerShell(script string, timeout time.Duration) ([]byte, error) {
	system, e := windows.GetSystemDirectory()
	if e != nil {
		return nil, e
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(system, `WindowsPowerShell\v1.0\powershell.exe`), "-NoProfile", "-NonInteractive", "-Command", "$ErrorActionPreference='Stop'; [Console]::OutputEncoding=[System.Text.Encoding]::UTF8; "+script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, e := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("operation timed out; check Windows Update before retrying")
	}
	if e != nil {
		return nil, fmt.Errorf("%v: %s", e, out)
	}
	return out, nil
}

func findDrivers() ([]driverUpdate, error) {
	out, e := driverPowerShell(`$s=New-Object -ComObject Microsoft.Update.Session; $s.ClientApplicationID='ABA'; $r=$s.CreateUpdateSearcher().Search("IsInstalled=0 and IsHidden=0 and Type='Driver'"); if ($r.ResultCode -ne 2) {throw 'Driver search did not complete successfully'}; $a=@(); foreach($u in $r.Updates){$a+= [pscustomobject]@{ID=$u.Identity.UpdateID;Revision=$u.Identity.RevisionNumber;Title=$u.Title;Eula=$u.EulaText}}; ConvertTo-Json -InputObject @($a) -Depth 4 -Compress`, 10*time.Minute)
	if e != nil {
		return nil, e
	}
	var result []driverUpdate
	e = json.Unmarshal([]byte(strings.TrimPrefix(string(out), "\ufeff")), &result)
	return result, e
}

func installDriver(u driverUpdate) (string, error) {
	if !regexp.MustCompile(`^[0-9A-Fa-f-]{36}$`).MatchString(u.ID) || u.Revision < 0 {
		return "", fmt.Errorf("invalid driver identity")
	}
	script := fmt.Sprintf(`$s=New-Object -ComObject Microsoft.Update.Session; $s.ClientApplicationID='ABA'; $r=$s.CreateUpdateSearcher().Search("IsInstalled=0 and IsHidden=0 and Type='Driver' and UpdateID='%s' and RevisionNumber=%d"); if($r.ResultCode -ne 2 -or $r.Updates.Count -ne 1){throw 'Selected driver is no longer available; search again'}; $u=$r.Updates.Item(0); if(-not $u.EulaAccepted){$u.AcceptEula()}; $c=New-Object -ComObject Microsoft.Update.UpdateColl; [void]$c.Add($u); $d=$s.CreateUpdateDownloader(); $d.Updates=$c; $dr=$d.Download(); if($dr.ResultCode -ne 2){throw 'Driver download failed or was incomplete'}; $i=$s.CreateUpdateInstaller(); $i.Updates=$c; $r=$i.Install(); if($r.ResultCode -ne 2){throw ('Installation incomplete. Result='+$r.ResultCode+' HResult='+$r.GetUpdateResult(0).HResult)}; 'Installed successfully. Restart required: '+$r.RebootRequired`, u.ID, u.Revision)
	out, e := driverPowerShell(script, time.Hour)
	return strings.TrimSpace(string(out)), e
}

func openNvidiaApp() error {
	base, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		return err
	}
	path := filepath.Join(base, "NVIDIA Corporation", "NVIDIA app", "CEF", "NVIDIA app.exe")
	fi, err := os.Stat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return fmt.Errorf("NVIDIA App was not found at its standard location. Install it from https://www.nvidia.com/en-us/software/nvidia-app/ or open your existing installation manually")
	}
	cmd := exec.Command(path)
	if err = cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
