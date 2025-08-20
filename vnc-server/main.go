package main

import (
    "fmt"
    "log"
    "net/http"
    "os"
    "os/exec"
    "path/filepath"
    "syscall"
    "time"
    
    "github.com/gorilla/websocket"
)

type VNCManager struct {
    upgrader    websocket.Upgrader
    clients     map[*websocket.Conn]bool
    mt5Process  *exec.Cmd
    vncProcess  *exec.Cmd
    mt5Path     string
}

func NewVNCManager() *VNCManager {
    return &VNCManager{
        upgrader: websocket.Upgrader{
            CheckOrigin: func(r *http.Request) bool {
                return true
            },
        },
        clients: make(map[*websocket.Conn]bool),
        mt5Path: "/home/shubham/.var/app/com.usebottles.bottles/data/bottles/bottles/Mt5/drive_c/Program Files/ST Global Markets MetaTrader 5 Terminal/terminal64.exe",
    }
}

func (v *VNCManager) setupWinePrefix() error {
    os.Setenv("WINEARCH", "win64")
    os.Setenv("WINEPREFIX", "/home/shubham/.var/app/com.usebottles.bottles/data/bottles/bottles/Mt5")
    os.Setenv("DISPLAY", ":1")
    return nil
}

func (v *VNCManager) startVNCServer() error {
    log.Println("Starting TigerVNC server directly...")
    
    homeDir, err := os.UserHomeDir()
    if err != nil {
        return fmt.Errorf("failed to get home directory: %v", err)
    }
    
    // Create both old and new config directories for compatibility
    vncDir := filepath.Join(homeDir, ".vnc")
    configDir := filepath.Join(homeDir, ".config", "tigervnc")
    os.MkdirAll(vncDir, 0755)
    os.MkdirAll(configDir, 0755)
    
    // Kill any existing VNC server on display :1
    exec.Command("vncserver", "-kill", ":1").Run()
    time.Sleep(2 * time.Second)
    
    // Create password file in both locations
    passwdFile := filepath.Join(vncDir, "passwd")
    configPasswdFile := filepath.Join(configDir, "passwd")
    
    cmd := exec.Command("bash", "-c", "echo 'password' | vncpasswd -f > " + passwdFile)
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("failed to create VNC password: %v", err)
    }
    os.Chmod(passwdFile, 0600)
    
    // Copy to new location
    exec.Command("cp", passwdFile, configPasswdFile).Run()
    os.Chmod(configPasswdFile, 0600)
    
    // Create xstartup file
    xstartupFile := filepath.Join(vncDir, "xstartup")
    xstartupContent := `#!/bin/bash
unset SESSION_MANAGER
unset DBUS_SESSION_BUS_ADDRESS
export DISPLAY=:1

# Start window manager
if command -v startxfce4 >/dev/null 2>&1; then
    exec startxfce4
else
    # Fallback to basic X environment
    xsetroot -solid grey
    xterm -geometry 80x24+10+10 -ls &
    exec twm
fi
`
    if err := os.WriteFile(xstartupFile, []byte(xstartupContent), 0755); err != nil {
        return fmt.Errorf("failed to create xstartup: %v", err)
    }
    
    // Start VNC server directly (not via systemd)
    cmd = exec.Command("vncserver", ":1", 
        "-geometry", "1024x768", 
        "-depth", "24",
        "-localhost", "no")
    
    cmd.Env = os.Environ()
    
    // Start in background
    if err := cmd.Start(); err != nil {
        return fmt.Errorf("failed to start VNC server: %v", err)
    }
    
    log.Println("Waiting for VNC server to initialize...")
    time.Sleep(5 * time.Second)
    
    // Check if VNC server is running
    checkCmd := exec.Command("pgrep", "-f", "Xvnc.*:1")
    if err := checkCmd.Run(); err != nil {
        // Try to get more info about what went wrong
        logFiles, _ := filepath.Glob(filepath.Join(vncDir, "*.log"))
        for _, logFile := range logFiles {
            if content, readErr := os.ReadFile(logFile); readErr == nil {
                log.Printf("VNC log (%s): %s", logFile, string(content))
            }
        }
        return fmt.Errorf("VNC server failed to start - check logs above")
    }
    
    log.Println("VNC server started successfully on :1 (port 5901)")
    return nil
}

func (v *VNCManager) launchMT5() error {
    if _, err := os.Stat(v.mt5Path); os.IsNotExist(err) {
        return fmt.Errorf("MT5 executable not found at: %s", v.mt5Path)
    }
    
    log.Printf("Launching MT5 from Bottles installation: %s", v.mt5Path)
    
    v.mt5Process = exec.Command("wine", v.mt5Path)
    v.mt5Process.Env = append(os.Environ(), 
        "DISPLAY=:1",
        "WINEPREFIX=/home/shubham/.var/app/com.usebottles.bottles/data/bottles/bottles/Mt5",
        "WINEARCH=win64",
    )
    v.mt5Process.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
    
    if err := v.mt5Process.Start(); err != nil {
        return fmt.Errorf("failed to launch MT5: %v", err)
    }
    
    log.Println("MT5 launched successfully")
    return nil
}

func (v *VNCManager) launchMT5WithBottles() error {
    log.Println("Launching MT5 via Bottles...")
    
    bottlesCmd := exec.Command("flatpak", "run", "com.usebottles.bottles", 
        "--bottle", "Mt5", 
        "--executable", v.mt5Path)
    bottlesCmd.Env = append(os.Environ(), "DISPLAY=:1")
    bottlesCmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
    
    if err := bottlesCmd.Start(); err != nil {
        log.Printf("Bottles launch failed, trying direct wine: %v", err)
        return v.launchMT5()
    }
    
    v.mt5Process = bottlesCmd
    log.Println("MT5 launched via Bottles")
    return nil
}

func (v *VNCManager) handleWebSocket(w http.ResponseWriter, r *http.Request) {
    conn, err := v.upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Printf("WebSocket upgrade failed: %v", err)
        return
    }
    defer conn.Close()

    v.clients[conn] = true
    defer delete(v.clients, conn)

    log.Printf("VNC client connected: %s", conn.RemoteAddr())

    for {
        _, message, err := conn.ReadMessage()
        if err != nil {
            log.Printf("Client disconnected: %v", err)
            break
        }
        
        switch string(message) {
        case "launch_mt5":
            if err := v.launchMT5WithBottles(); err != nil {
                log.Printf("Failed to launch MT5: %v", err)
                conn.WriteMessage(websocket.TextMessage, []byte("error: "+err.Error()))
            } else {
                conn.WriteMessage(websocket.TextMessage, []byte("mt5_launched"))
            }
        case "launch_mt5_direct":
            if err := v.launchMT5(); err != nil {
                log.Printf("Failed to launch MT5 direct: %v", err)
                conn.WriteMessage(websocket.TextMessage, []byte("error: "+err.Error()))
            } else {
                conn.WriteMessage(websocket.TextMessage, []byte("mt5_launched_direct"))
            }
        case "kill_mt5":
            if v.mt5Process != nil && v.mt5Process.Process != nil {
                syscall.Kill(-v.mt5Process.Process.Pid, syscall.SIGTERM)
                conn.WriteMessage(websocket.TextMessage, []byte("mt5_killed"))
            }
        }
    }
}

func (v *VNCManager) initializeEnvironment() error {
    log.Println("Setting up Wine environment...")
    if err := v.setupWinePrefix(); err != nil {
        return fmt.Errorf("failed to setup Wine: %v", err)
    }
    
    log.Println("Starting VNC server...")
    if err := v.startVNCServer(); err != nil {
        return fmt.Errorf("failed to start VNC: %v", err)
    }
    
    return nil
}

func (v *VNCManager) startHTTPServer() {
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "text/html")
        fmt.Fprintf(w, `
<!DOCTYPE html>
<html>
<head>
    <title>MT5 VNC Manager</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; background: #1a1a1a; color: #fff; }
        button { padding: 10px 20px; margin: 10px; font-size: 16px; background: #007acc; color: white; border: none; border-radius: 5px; cursor: pointer; }
        button:hover { background: #005a9e; }
        #status { margin: 20px 0; padding: 10px; background: #333; border-radius: 5px; }
        .vnc-info { background: #0a4d0a; padding: 15px; border-radius: 5px; margin: 10px 0; }
    </style>
</head>
<body>
    <h1>🚀 MT5 VNC Manager</h1>
    <div id="status">Status: Ready</div>
    
    <div class="vnc-info">
        <h3>🖥️ VNC Connection Details</h3>
        <p><strong>VNC Server:</strong> localhost:5901 (Display :1)</p>
        <p><strong>Password:</strong> password</p>
        <p><strong>Connect with:</strong></p>
        <ul>
            <li><code>vncviewer localhost:5901</code></li>
            <li><code>vncviewer localhost:1</code></li>
        </ul>
    </div>
    
    <button onclick="launchMT5()">🍷 Launch MT5 (Bottles)</button>
    <button onclick="launchMT5Direct()">🔧 Launch MT5 (Direct Wine)</button>
    <button onclick="killMT5()">❌ Kill MT5</button>
    
    <script>
        const ws = new WebSocket('ws://localhost:2331/ws');
        const status = document.getElementById('status');
        
        ws.onopen = function() {
            status.textContent = 'Status: Connected to VNC Manager';
        };
        
        ws.onmessage = function(event) {
            const msg = event.data;
            if (msg.startsWith('error:')) {
                status.textContent = 'Status: ' + msg;
                status.style.background = '#cc0000';
            } else {
                status.textContent = 'Status: ' + msg;
                status.style.background = '#007a00';
            }
            setTimeout(() => {
                status.style.background = '#333';
            }, 3000);
        };
        
        function launchMT5() {
            ws.send('launch_mt5');
        }
        
        function launchMT5Direct() {
            ws.send('launch_mt5_direct');
        }
        
        function killMT5() {
            ws.send('kill_mt5');
        }
    </script>
</body>
</html>`)
    })

    http.HandleFunc("/ws", v.handleWebSocket)
    
    log.Println("HTTP server starting on :2331")
    log.Fatal(http.ListenAndServe(":2331", nil))
}

func main() {
    manager := NewVNCManager()
    
    if err := manager.initializeEnvironment(); err != nil {
        log.Fatalf("Failed to initialize environment: %v", err)
    }
    
    log.Println("VNC Manager ready!")
    log.Println("Connect via VNC client to localhost:5901 (password: password)")
    log.Println("Web interface: http://localhost:2331")
    manager.startHTTPServer()
}
