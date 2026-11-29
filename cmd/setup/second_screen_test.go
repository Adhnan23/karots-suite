package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// SET-12: with Second screen, the Linux kiosk also opens /second-screen on the second monitor, in its own
// profile and its own relaunch loop, found again every 30 s; the kiosk exit stops it too.
func TestSET12_LinuxSecondScreen(t *testing.T) {
	j, _, r := linuxJob(t, "file", false)
	j.SecondScreen = true
	if err := linuxOpen(j); err != nil {
		t.Fatal(err)
	}
	k, _ := os.ReadFile(filepath.Join(r, "opt/karots-suite/kiosk.sh"))
	for _, want := range []string{`$URL/second-screen`, `--user-data-dir="$HOME/.karots-kiosk-2"`, `--window-position=$POS`, `xrandr --listmonitors`,
		`sleep 30`, `karots-kiosk2-exit`, `second &`} {
		if !strings.Contains(string(k), want) {
			t.Errorf("kiosk.sh lacks %q:\n%s", want, k)
		}
	}
	// it keeps its profile (its link to the till lives there): never incognito
	for _, l := range strings.Split(string(k), "\n") {
		if strings.Contains(l, "second-screen") && strings.Contains(l, "--incognito") {
			t.Fatalf("an incognito second screen forgets its link at every start:\n%s", l)
		}
	}
	// the till's own loop is unchanged: it still opens $URL first-class
	if !strings.Contains(string(k), `--kiosk --app=$URL --incognito`) {
		t.Fatalf("the till's loop changed:\n%s", k)
	}

	j, _, r = linuxJob(t, "file", false) // not chosen: nothing of it
	if err := linuxOpen(j); err != nil {
		t.Fatal(err)
	}
	if k, _ := os.ReadFile(filepath.Join(r, "opt/karots-suite/kiosk.sh")); strings.Contains(string(k), "second-screen") {
		t.Fatalf("a second screen nobody asked for:\n%s", k)
	}
}

// SET-12: a Firefox kiosk can't be placed on a monitor: Setup says so and opens no second screen.
func TestSET12_FirefoxGetsNoSecondScreen(t *testing.T) {
	j, rc, r := linuxJob(t, "file", false)
	j.SecondScreen = true
	var log bytes.Buffer
	j.Log = &log
	rc.answers["runuser -u shop -- xdg-settings get default-web-browser"] = "firefox.desktop\n"
	os.MkdirAll(filepath.Join(r, "usr/share/applications"), 0o755)
	os.WriteFile(filepath.Join(r, "usr/share/applications/firefox.desktop"), []byte("[Desktop Entry]\nName=Firefox\nExec=firefox %u\n"), 0o644)
	if err := linuxOpen(j); err != nil {
		t.Fatal(err)
	}
	if k, _ := os.ReadFile(filepath.Join(r, "opt/karots-suite/kiosk.sh")); strings.Contains(string(k), "second-screen") {
		t.Fatalf("a Firefox second screen:\n%s", k)
	}
	if !strings.Contains(log.String(), "second screen needs Chrome or Edge") {
		t.Fatalf("log: %s", log.String())
	}
}

// SET-12 on Windows: kiosk.cmd starts kiosk2.cmd beside it, which finds the second monitor with PowerShell
// and opens /second-screen there in its own profile; the kiosk exit tells it to stop.
func TestSET12_WindowsSecondScreen(t *testing.T) {
	j, rc := windowsJob(t, "file")
	j.SecondScreen = true
	rc.answers["ps> # karots:find-browser"] = "FOUND=C:\\Edge\\msedge.exe\n"
	if err := windowsOpen(j); err != nil {
		t.Fatal(err)
	}
	k, _ := os.ReadFile(at(joinOS(j, j.Conf.InstallDir, "kiosk.cmd")))
	k2, err := os.ReadFile(at(joinOS(j, j.Conf.InstallDir, "kiosk2.cmd")))
	if err != nil {
		t.Fatalf("no kiosk2.cmd: %v", err)
	}
	if !strings.Contains(string(k), `kiosk2.cmd`) || !strings.Contains(string(k), `karots-kiosk2-exit`) {
		t.Fatalf("kiosk.cmd doesn't start / stop the second screen:\n%s", k)
	}
	for _, want := range []string{`http://localhost:3000/second-screen`, `kiosk-profile-2`, `--window-position=%POS%`, `AllScreens`, `timeout /t 30`, `karots-kiosk2-exit`} {
		if !strings.Contains(string(k2), want) {
			t.Errorf("kiosk2.cmd lacks %q:\n%s", want, k2)
		}
	}
	if strings.Contains(string(k2), "--inprivate") {
		t.Fatalf("an InPrivate second screen forgets its link at every start:\n%s", k2)
	}
	if !strings.Contains(string(k2), "\r\n") {
		t.Fatal("kiosk2.cmd needs Windows line ends")
	}
}

// SET-12 + SET-3: the choice is this PC's, kept by an Update; the page's answer wins when it gives one.
func TestSET12_SecondScreenIsKept(t *testing.T) {
	dir := t.TempDir()
	if installedSecond(dir) {
		t.Fatal("on with nothing recorded")
	}
	j := &Job{SecondScreen: true}
	j.Conf.InstallDir, j.Conf.Open = dir, "kiosk"
	if err := saveChoices(j); err != nil {
		t.Fatal(err)
	}
	if !installedSecond(dir) || installedOpen(dir) != "kiosk" {
		t.Fatalf("recorded: second %v, open %q", installedSecond(dir), installedOpen(dir))
	}
}
