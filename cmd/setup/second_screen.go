package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Second screen (SET-12): a page facing the customer (`<till>/second-screen`, whatever plugin offers one) opened
// full-screen on this PC's second monitor beside the till's kiosk, in a browser profile and a relaunch loop of
// its own. With one monitor it looks again every 30 s; the kiosk exit stops it. Chrome-style browsers and Edge
// only: a Firefox kiosk can't be placed on a monitor.

// secondExit tells the second loop to stop (the till's loop writes it when the kiosk exit is used).
const secondExit = "karots-kiosk2-exit"

// installedSecond is whether this PC chose a second screen (recorded by saveChoices).
func installedSecond(installDir string) bool {
	var ch struct {
		SecondScreen bool `json:"secondScreen"`
	}
	raw, err := os.ReadFile(filepath.Join(installDir, choicesFile))
	return err == nil && json.Unmarshal(raw, &ch) == nil && ch.SecondScreen
}

// secondOK says whether this kiosk browser can open a second screen (and logs why not).
func secondOK(j *Job, family string) bool {
	if !j.SecondScreen {
		return false
	}
	if family == famFirefox {
		fmt.Fprintln(j.Log, "second screen needs Chrome or Edge: this kiosk is Firefox-style, so no second screen")
		return false
	}
	return true
}

// secondArgs is the kiosk's full-screen form without its private window: the screen's link to its till lives
// in its profile, which an incognito / InPrivate window would forget at every start.
func secondArgs(family, url, profile string) string {
	return strings.NewReplacer(" --incognito", "", " --inprivate", "").Replace(kioskArgs(family, url, profile))
}

// linuxSecond is kiosk.sh's second loop: the second monitor's position from xrandr (the first one not marked
// primary), else wait 30 s and look again.
func linuxSecond(browser, family string) string {
	return fmt.Sprintf(`SECOND_EXIT=/tmp/%s
rm -f "$SECOND_EXIT"
# Second screen (SET-12): <till>/second-screen full-screen on the second monitor, in its own profile and loop.
second() {
  mkdir -p "$HOME/.karots-kiosk-2"
  while [ ! -e "$SECOND_EXIT" ]; do
    POS=$(xrandr --listmonitors 2>/dev/null | awk 'NR>1 && $2 !~ /\*/ {split($3,a,"+"); print a[2]","a[3]; exit}')
    if [ -n "$POS" ]; then
      %s %s --window-position=$POS
      sleep 1
    else
      sleep 30
    fi
  done
  rm -f "$SECOND_EXIT"
}
second &
`, secondExit, browser, secondArgs(family, "$URL/second-screen", "$HOME/.karots-kiosk-2"))
}

// windowsSecond is kiosk2.cmd: the second monitor's position from Windows Forms (the first screen that isn't
// primary), else wait 30 s and look again.
func windowsSecond(j *Job, browser, family string) string {
	profile := joinOS(j, j.Conf.InstallDir, "kiosk-profile-2")
	find := `powershell -NoProfile -Command "Add-Type -AssemblyName System.Windows.Forms; foreach ($x in [System.Windows.Forms.Screen]::AllScreens) { if (-not $x.Primary) { '{0},{1}' -f $x.Bounds.X,$x.Bounds.Y; break } }"`
	script := `@echo off
rem Second screen (SET-12): <till>/second-screen full-screen on the second monitor. Written by karots-setup.
set EXIT2=%TEMP%\` + secondExit + `
if not exist "` + profile + `" mkdir "` + profile + `"
:loop
if exist "%EXIT2%" ( del "%EXIT2%" & exit /b 0 )
set POS=
for /f "usebackq delims=" %%p in (` + "`" + find + "`" + `) do set POS=%%p
if "%POS%"=="" ( timeout /t 30 >NUL & goto loop )
start "" /wait "` + browser + `" ` + secondArgs(family, j.tillURL()+"/second-screen", profile) + ` --window-position=%POS%
timeout /t 1 >NUL
goto loop
`
	return strings.ReplaceAll(script, "\n", "\r\n")
}
