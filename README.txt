ABA Native Windows Preview

Uses Go and Walk to render real Windows common controls. No browser renderer,
Electron, HTML, JavaScript, or WebView2 is used by this executable.

Requires Windows 10/11 x64 and an existing ABA installation. Run aba-native.exe;
Windows will request administrator access. The existing installed ABA command-line
backend performs actions. This preview does not replace the installer or old GUI.

Implemented: native tabs and read-only data tables for overview, history, baits,
settings, trusted programs, bait catalog, network protection and inspection;
alert lookup, unfreeze, stop, quarantine, restore, scan profile, safe test,
installation checks and update checks. Actions require confirmation.

Not yet migrated: settings editors, trusted/catalog editing, tray notifications,
onboarding and the complete original GUI feature set. Do not remove the old GUI.

Validation: Windows x64 cross-compilation and go vet pass. Dependency check confirms
no Wails/WebView/Electron. This binary has not been run on Windows 10/11; visual,
accessibility and end-to-end runtime behavior remain unverified.

Build from repository root (Go on PATH):
  go tool go-winres make --in cmd/aba-native/winres/winres.json --out cmd/aba-native/rsrc --arch amd64
  cd cmd/aba-native
  go build -ldflags "-H=windowsgui" -o aba-native.exe .

Optimization update:
- Only the selected screen is built, with screen-specific backend reads.
- History renders 25 alerts per page; counts shown belong to the current page.
  Loading still uses ABA's existing bounded recent-alert window.
- Typed models are read directly, without the previous JSON round-trip.
- Windows receives row notifications only for changed values on refresh.
- Data loading, formatting and backend actions run outside the UI thread.
- Leaving a tab releases its table rows; Close report also clears its alert ID.
- No periodic polling; refreshes happen on navigation, explicit refresh or actions.
  Requests during a load are coalesced into the latest requested view.

Checks: native model tests with race detector, backend appapi tests, Windows
cross-build and vet pass. A 25-entry model formatting microbenchmark on Linux
allocated about 8.7 KB per operation; this is not application RAM usage and is
not a Windows measurement. Native UI runtime tests remain pending.

Windows Defender tab:
Uses the six requested reg.exe add commands with REG_DWORD 1 to request disabling
protection, or 0 to request re-enabling it. Requires confirmation and administrator
access. Re-enable sets zeros; it does not restore previous policy values. Each
write reports failures independently, then reads the registry and queries
Get-MpComputerStatus. Command success does not mean all protection is disabled
or restored. Windows may ignore or block the values. No Tamper Protection bypass
is attempted. Runtime behavior has not been tested on Windows.

Re-enable now also requests exact-file exclusions for existing installed ABA CLI,
service, desktop app and aba-native.exe. Missing files are skipped. Downloads,
quarantine folders and process-wide file access are not excluded. Each added path
is checked against Get-MpPreference; failures remain visible. These exclusions
persist until removed in Windows Security. Windows runtime verification is pending.

Malware scan tab:
Choose folder and scan recursively with ABA's existing installed YARA engine and
bundled rules. Includes progress, cancel, suspicious match details and error/skip
counts. Requires installed ABA and yara/yara64.exe. Uses the maximum inspection
profile's per-file size limit and stops after 10,000 directory entries; first 200
findings/errors are displayed. Links and oversized files are skipped. No automatic
deletion, uploads or Defender dependency. No matches is not a guarantee of safety.
Build, vet and existing scanner tests pass; Windows GUI runtime testing is pending.

Dashboard / Explorer / drivers update:
Protection dashboard combines ABA health, YARA startup check and Defender state.
Enable/remove Scan with ABA from the dashboard. This registers this executable's
current location for the current Windows user; keep it there. On Windows 11 the
entry may appear under Show more options. File and folder scans are supported.
Driver updates uses Windows Update's hardware matching, lists offered drivers
and installs the selected update after confirmation of its license terms. No
automatic reboot. Windows Update offerings are not necessarily the newest vendor
release. Failed or timed-out operations must be checked in Windows Update before
retrying. Windows runtime checks remain pending.
NVIDIA mode excludes NVIDIA-titled updates from this list and opens NVIDIA App
from its standard installation path. In NVIDIA App choose Game Ready and enable
Settings > Drivers > automatic downloads. ABA does not automate that setting,
compare NVIDIA versions or itself download a Game Ready driver. NVIDIA App
manages availability and downloads. This part requires manual setup.

Scan convenience update:
- Scan Downloads uses Windows' actual Downloads folder, including redirected paths.
- Scan file opens an individual-file picker.
- Scan results remain when switching tabs (until cleared, replaced or app closes).
- Export scan report saves the displayed results as JSON with timing information.
  Reports contain file paths; choose a new filename. Existing files are not overwritten.
- Clear scan results releases the retained report.
Tests, race checks for portable model/report code, Windows build and vet pass.
Windows UI runtime verification remains pending. Existing scan coverage limits apply.
