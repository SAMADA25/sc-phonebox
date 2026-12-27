package main

import (
	"errors"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

func box(text string, icon uintptr) {
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString("sc-phonebox")
	// Direct Windows call: pointers to local strings, valid for the duration of the call.
	// nosemgrep: go.lang.security.audit.unsafe.use-of-unsafe-block
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), icon)
}

func quiet(name string, args ...string) *exec.Cmd {
	// Only called with taskkill, reg and our own program, without a shell.
	c := exec.Command(name, args...) // #nosec G204 -- see above // nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}

func localDir() string { return filepath.Join(os.Getenv("LOCALAPPDATA"), "sc-phonebox") }

// logToFile: there is no console on Windows, so messages go to log.txt (reset on each start).
func logToFile() {
	if f, err := os.Create(filepath.Join(localDir(), "log.txt")); err == nil {
		log.SetOutput(f)
		log.SetFlags(log.LstdFlags)
	}
}

// setup is what a double-click does. Run it again to update.
func setup() {
	if err := setupErr(); err != nil {
		box("Installation failed.\n\n"+err.Error(), 0x10)
		return
	}
	m := "Installed.\n\nThe Star Citizen page is in PhoneBox, and sc-phonebox starts with Windows.\n\n" +
		"In the game: Options > Comms, FOIP, VR & Head Tracking\n- Game Telemetry: Yes\n- Game Telemetry Actions: Yes"
	if c, err := loadConfig(); err == nil && c.passphrase() == "" {
		m += "\n\nThe game's passphrase was not found yet. That is normal if telemetry has never been turned on."
	}
	box(m, 0x40)
}

func setupErr() error {
	if _, err := os.Stat(filepath.Join(os.Getenv("APPDATA"), "PhoneBox", "config.json")); err != nil { // #nosec G703 -- read only, the user's %APPDATA%
		return errors.New("Install PhoneBox on this PC first and open it once, then run this program again.")
	}
	src, err := os.Executable()
	if err != nil {
		return err
	}
	exe := filepath.Join(localDir(), "sc-phonebox.exe")
	// Stop an older copy (never this process), so the file can be replaced.
	_ = quiet("taskkill", "/F", "/IM", "sc-phonebox.exe", "/FI", "PID ne "+strconv.Itoa(os.Getpid())).Run()
	if !strings.EqualFold(src, exe) {
		if err := copyFile(src, exe); err != nil {
			return err
		}
	}
	if err := installFor(exe); err != nil {
		return err
	}
	saveGameDir()
	if out, err := quiet("reg", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "sc-phonebox", "/t", "REG_SZ",
		"/d", `"`+exe+`" serve`, "/f").CombinedOutput(); err != nil {
		return errors.New("start with Windows: " + strings.TrimSpace(string(out)))
	}
	return quiet(exe, "serve").Start()
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	in, err := os.Open(src) // #nosec G304 -- our own executable
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst) // #nosec G304 -- %LOCALAPPDATA%\sc-phonebox
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func drives() (d []string) {
	for l := 'C'; l <= 'Z'; l++ {
		d = append(d, string(l)+`:\`)
	}
	return d
}
