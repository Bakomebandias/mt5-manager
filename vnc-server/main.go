package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Manager struct {
	vncDisplay string
	vncPort    string
}

func (m *Manager) cleanup() {
	exec.Command("pkill", "-f", "Xvnc").Run()
	exec.Command("pkill", "-f", "wine").Run()
	exec.Command("rm", "-f", "/tmp/.X*-lock").Run()
	time.Sleep(1 * time.Second)
}

func (m *Manager) findFreeDisplay() (string, string) {
	for i := 10; i <= 99; i++ {
		display := fmt.Sprintf(":%d", i)
		port := fmt.Sprintf("%d", 5900+i)
		lockFile := fmt.Sprintf("/tmp/.X%d-lock", i)

		if _, err := os.Stat(lockFile); os.IsNotExist(err) {
			conn, err := net.DialTimeout("tcp", "localhost:"+port, 300*time.Millisecond)
			if err != nil {
				return display, port
			}
			conn.Close()
		}
	}
	return ":99", "5999"
}

func (m *Manager) waitPort(port string) bool {
	fmt.Printf("Waiting for port %s to be ready...\n", port)
	for i := 0; i < 30; i++ {
		conn, err := net.DialTimeout("tcp", "localhost:"+port, time.Second)
		if err == nil {
			conn.Close()
			fmt.Printf("Port %s is ready!\n", port)
			return true
		}
		fmt.Printf("Attempt %d/30: Port %s not ready yet\n", i+1, port)
		time.Sleep(time.Second)
	}
	return false
}

func (m *Manager) createVncPassword(pass string, vncDir string) error {
	cmd := exec.Command("vncpasswd")
	cmd.Dir = vncDir
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		stdin.Close()
		return err
	}
	_, _ = io.WriteString(stdin, pass+"\n")
	_, _ = io.WriteString(stdin, pass+"\n")
	stdin.Close()
	return cmd.Wait()
}

func (m *Manager) startVnc() error {
	m.cleanup()
	m.vncDisplay, m.vncPort = m.findFreeDisplay()

	home := os.Getenv("HOME")
	if home == "" {
		return fmt.Errorf("HOME not set")
	}
	vncDir := filepath.Join(home, ".vnc")
	if err := os.MkdirAll(vncDir, 0755); err != nil {
		return err
	}

	fmt.Println("Creating VNC password...")
	if err := m.createVncPassword("password", vncDir); err != nil {
		fmt.Printf("warning: vncpasswd failed: %v\n", err)
	}

	xstartup := `#!/bin/bash
unset SESSION_MANAGER
unset DBUS_SESSION_BUS_ADDRESS
[ -r $HOME/.Xresources ] && xrdb $HOME/.Xresources
xsetroot -solid grey
# start XFCE components (or your preferred DE)
nohup xfce4-panel >/dev/null 2>&1 &
nohup xfwm4 >/dev/null 2>&1 &
exec xfce4-session
`
	xstartupPath := filepath.Join(vncDir, "xstartup")
	if err := os.WriteFile(xstartupPath, []byte(xstartup), 0755); err != nil {
		return fmt.Errorf("failed to write xstartup: %w", err)
	}

	fmt.Printf("Starting VNC server on display %s...\n", m.vncDisplay)

	tryArgs := [][]string{
		{m.vncDisplay, "-localhost", "no"},
		{m.vncDisplay},
	}

	var lastErr error
	success := false
	for _, args := range tryArgs {
		fmt.Printf("Attempting: vncserver %s\n", strings.Join(args, " "))
		cmd := exec.Command("vncserver", args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			fmt.Printf("vncserver attempt failed: %v\n", err)
			lastErr = err
			continue
		} else {
			success = true
			break
		}
	}

	if !success {
		return fmt.Errorf("VNC start failed (tried multiple argument variants): %v\nCheck: ls -la ~/.vnc/ && cat ~/.vnc/*.log", lastErr)
	}

	dispNumStr := strings.TrimPrefix(m.vncDisplay, ":")
	dispNum, err := strconv.Atoi(dispNumStr)
	if err == nil {
		m.vncPort = fmt.Sprintf("%d", 5900+dispNum)
	} else {
		fmt.Printf("warning: couldn't parse display %s to compute port\n", m.vncDisplay)
	}

	if !m.waitPort(m.vncPort) {
		return fmt.Errorf("VNC port %s not ready after 30 seconds", m.vncPort)
	}

	return nil
}

func (m *Manager) startMt5() error {
	fmt.Println("Setting up Wine prefix for MT5...")

	home := os.Getenv("HOME")
	if home == "" {
		return fmt.Errorf("HOME not set")
	}
	prefix := filepath.Join(home, ".wine_mt5")
	_ = exec.Command("rm", "-rf", prefix).Run()
	_ = os.MkdirAll(prefix+"/drive_c", 0755)

	// <-- EDIT THIS PATH if your MT5 files live elsewhere -->
	src := "/home/shubham/.var/app/com.usebottles.bottles/data/bottles/bottles/Mt5/drive_c/Program Files/ST Global Markets MetaTrader 5 Terminal/"
	dst := filepath.Join(prefix, "drive_c", "mt5")

	if _, err := os.Stat(src); os.IsNotExist(err) {
		return fmt.Errorf("MT5 source path not found: %s", src)
	}

	_ = exec.Command("mkdir", "-p", dst).Run()
	_ = exec.Command("cp", "-r", src, dst).Run()

	// Some distributors put the exe directly under the folder; adapt as needed
	mt5Path := filepath.Join(dst, "ST Global Markets MetaTrader 5 Terminal", "terminal64.exe")
	if _, err := os.Stat(mt5Path); os.IsNotExist(err) {
		// Try alternative common location
		mt5PathAlt := filepath.Join(dst, "terminal64.exe")
		if _, err2 := os.Stat(mt5PathAlt); err2 == nil {
			mt5Path = mt5PathAlt
		} else {
			return fmt.Errorf("MT5 executable not found: tried %s and %s", mt5Path, mt5PathAlt)
		}
	}

	fmt.Printf("Found MT5 executable: %s\n", mt5Path)

	// Give the desktop some time to become responsive
	fmt.Println("Waiting 8s for desktop to settle before launching MT5...")
	time.Sleep(8 * time.Second)

	// Prepare log file so we can inspect wine output
	logDir := filepath.Join(home, ".vnc")
	_ = os.MkdirAll(logDir, 0755)
	logFile := filepath.Join(logDir, "mt5-launch.log")
	f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to open mt5 log: %w", err)
	}
	defer f.Close()

	// Build command and env
	cmd := exec.Command("wine", mt5Path)
	// Set environment so wine uses the right prefix and display
	cmd.Env = append(os.Environ(),
		"WINEPREFIX="+prefix,
		"DISPLAY="+m.vncDisplay,
		"WINEARCH=win64",
	)
	cmd.Stdout = f
	cmd.Stderr = f

	fmt.Printf("Launching MT5 with WINEPREFIX=%s DISPLAY=%s (logs -> %s)\n", prefix, m.vncDisplay, logFile)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start wine: %w", err)
	}

	// Give it a few seconds to start and then check if a wine process exists
	for i := 0; i < 8; i++ {
		// crude check: see if any wine process exists
		ps := exec.Command("pgrep", "-a", "wine")
		out, _ := ps.CombinedOutput()
		if len(out) > 0 {
			fmt.Printf("wine process found (attempt %d)\n", i+1)
			return nil
		}
		time.Sleep(1 * time.Second)
	}

	// If we are here, no wine process found — return error and point to log
	return fmt.Errorf("wine/MT5 process did not appear shortly after launch; check log: %s", logFile)
}

func main() {
	fmt.Println("Starting VNC + MT5 Manager...")

	m := &Manager{}
	if err := m.startVnc(); err != nil {
		log.Fatalf("VNC Error: %v", err)
	}

	fmt.Printf("✅ VNC Server running!\n")
	fmt.Printf("🔗 Connect: vncviewer localhost:%s\n", m.vncPort)
	fmt.Printf("🔑 Password: password\n")

	// Allow desktop to fully initialize
	fmt.Println("Waiting an additional 6s for desktop session to settle...")
	time.Sleep(6 * time.Second)

	if err := m.startMt5(); err != nil {
		log.Printf("MT5 Error: %v", err)
		fmt.Println("VNC is still running without MT5 — check mt5-launch.log for details")
	} else {
		fmt.Println("✅ MT5 launched (check the VNC desktop).")
	}

	fmt.Println("Press Ctrl+C to stop")
	select {}
}
