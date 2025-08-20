package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

type Manager struct {
	mtxProcess *exec.Cmd
	vncProcess *exec.Cmd
	vncDisplay string
	vncPort    string
}

func (m *Manager) cleanup() {
	exec.Command("pkill", "-f", "Xvnc").Run()
	exec.Command("pkill", "-f", "wine").Run()
	exec.Command("rm", "-f", "/tmp/.X*-lock").Run()
	time.Sleep(2 * time.Second)
}

func (m *Manager) findFreeDisplay() (string, string) {
	for i := 10; i <= 99; i++ {
		display := fmt.Sprintf(":%d", i)
		port := fmt.Sprintf("%d", 5900+i)
		lockFile := fmt.Sprintf("/tmp/.X%d-lock", i)
		
		if _, err := os.Stat(lockFile); os.IsNotExist(err) {
			conn, err := net.DialTimeout("tcp", "localhost:"+port, 500*time.Millisecond)
			if err != nil {
				return display, port
			}
			conn.Close()
		}
	}
	return ":99", "5999"
}

func (m *Manager) waitPort(port string) bool {
	for i := 0; i < 30; i++ {
		conn, err := net.DialTimeout("tcp", "localhost:"+port, time.Second)
		if err == nil {
			conn.Close()
			return true
		}
		time.Sleep(time.Second)
	}
	return false
}

func (m *Manager) startVnc() error {
	m.cleanup()
	
	m.vncDisplay, m.vncPort = m.findFreeDisplay()
	
	home := os.Getenv("HOME")
	vncDir := filepath.Join(home, ".vnc")
	os.MkdirAll(vncDir, 0755)
	
	exec.Command("bash", "-c", "echo 'password' | vncpasswd -f > "+filepath.Join(vncDir, "passwd")).Run()
	os.Chmod(filepath.Join(vncDir, "passwd"), 0600)

	xstartup := "#!/bin/bash\nstartxfce4 &\n"
	os.WriteFile(filepath.Join(vncDir, "xstartup"), []byte(xstartup), 0755)

	cmd := fmt.Sprintf("Xvnc %s -geometry 1280x800 -depth 24 -rfbport %s -desktop MT5 -SecurityTypes None -AlwaysShared", 
		m.vncDisplay, m.vncPort)
	
	m.vncProcess = exec.Command("bash", "-c", cmd+" > /tmp/vnc.log 2>&1 &")
	
	if err := m.vncProcess.Start(); err != nil {
		return fmt.Errorf("VNC start failed: %v", err)
	}

	if !m.waitPort(m.vncPort) {
		return fmt.Errorf("VNC port %s not ready - check: cat /tmp/vnc.log", m.vncPort)
	}

	time.Sleep(3 * time.Second)
	exec.Command("bash", "-c", fmt.Sprintf("DISPLAY=%s startxfce4 > /tmp/xfce.log 2>&1 &", m.vncDisplay)).Start()

	return nil
}

func (m *Manager) startMt5() error {
	prefix := os.Getenv("HOME") + "/.wine_mt5"
	exec.Command("rm", "-rf", prefix).Run()
	time.Sleep(time.Second)
	os.MkdirAll(prefix+"/drive_c", 0755)
	
	src := os.Getenv("HOME") + "/.var/app/com.usebottles.bottles/data/bottles/bottles/Mt5/drive_c/Program Files/ST Global Markets MetaTrader 5 Terminal/"
	dst := prefix + "/drive_c/mt5/"
	exec.Command("mkdir", "-p", dst).Run()
	exec.Command("cp", "-r", src, dst).Run()
	
	mt5Path := dst + "ST Global Markets MetaTrader 5 Terminal/terminal64.exe"
	
	cmd := exec.Command("wine", mt5Path)
	cmd.Env = append(os.Environ(), 
		"WINEPREFIX="+prefix, 
		"DISPLAY="+m.vncDisplay, 
		"WINEARCH=win64", 
		"WINEDEBUG=-all",
		"WINEDLLOVERRIDES=dbghelp=d,dbgcore=d")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	
	return cmd.Start()
}

func main() {
	m := &Manager{}
	if err := m.startVnc(); err != nil {
		log.Fatalf("VNC Error: %v", err)
	}
	fmt.Printf("VNC: localhost:%s (password: password)\n", m.vncPort)
	
	time.Sleep(5 * time.Second)
	if err := m.startMt5(); err != nil {
		log.Fatalf("MT5 Error: %v", err)
	}
	fmt.Println("MT5 launched - connect with vncviewer")
	
	select {}
}
