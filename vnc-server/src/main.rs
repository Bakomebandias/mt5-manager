use std::{
    env,
    fs,
    io,
    os::unix::fs::PermissionsExt,
    path::PathBuf,
    process::{Command, Stdio},
    time::Duration,
};
use tokio::{net::TcpStream, time::sleep};

struct Manager {
    vnc_display: String,
    vnc_port: u16,
}

impl Manager {
    fn cleanup() {
        let _ = Command::new("pkill").args(["-f", "Xvnc"]).output();
        let _ = Command::new("pkill").args(["-f", "x11vnc"]).output();
        let _ = Command::new("pkill").args(["-f", "wine"]).output();
        let _ = Command::new("rm").args(["-rf", "/tmp/.X*-lock"]).output();
        std::thread::sleep(Duration::from_secs(2));
    }

    async fn find_free_display() -> (String, u16) {
        for i in 10..100 {
            let display = format!(":{}", i);
            let port = 5900 + i;
            let lock_file = format!("/tmp/.X{}-lock", i);

            if !PathBuf::from(&lock_file).exists() {
                if TcpStream::connect(format!("127.0.0.1:{}", port))
                    .await
                    .is_err()
                {
                    return (display, port);
                }
            }
        }
        (":99".to_string(), 5999)
    }

    async fn wait_port(port: u16) -> bool {
        for _i in 1..=30 {
            if TcpStream::connect(format!("127.0.0.1:{}", port))
                .await
                .is_ok()
            {
                return true;
            }
            sleep(Duration::from_millis(200)).await;
        }
        false
    }

    async fn start_vnc(&mut self) -> io::Result<()> {
        Self::cleanup();
        let (display, port) = Self::find_free_display().await;
        self.vnc_display = display.clone();
        self.vnc_port = port;

        let home = env::var("HOME").unwrap_or_else(|_| "/tmp".to_string());
        let vnc_dir = PathBuf::from(&home).join(".vnc");
        fs::create_dir_all(&vnc_dir)?;

        let child = Command::new("sh")
            .arg("-c")
            .arg("echo 'password' | vncpasswd -f")
            .stdout(Stdio::piped())
            .spawn()?;
        
        let output = child.wait_with_output()?;
        if output.status.success() {
            fs::write(vnc_dir.join("passwd"), &output.stdout)?;
        }

        let xstartup = format!("#!/bin/bash
export DISPLAY={}
fluxbox &
exec xterm
", display);
        
        let xstartup_path = vnc_dir.join("xstartup");
        fs::write(&xstartup_path, xstartup)?;
        
        let metadata = fs::metadata(&xstartup_path)?;
        let mut permissions = metadata.permissions();
        permissions.set_mode(0o755);
        fs::set_permissions(&xstartup_path, permissions)?;

        let vnc_passwd = vnc_dir.join("passwd");
        
        Command::new("Xvnc")
            .arg(&display)
            .arg("-geometry").arg("1920x1080")
            .arg("-depth").arg("24")
            .arg("-rfbauth").arg(&vnc_passwd)
            .arg("-rfbport").arg(port.to_string())
            .arg("-SecurityTypes").arg("VncAuth")
            .arg("-AlwaysShared")
            .arg("-dpi").arg("96")
            .spawn()?;

        sleep(Duration::from_secs(2)).await;

        Command::new("sh")
            .arg(&xstartup_path)
            .env("DISPLAY", &display)
            .spawn()?;

        if !Self::wait_port(port).await {
            return Err(io::Error::new(
                io::ErrorKind::TimedOut,
                format!("VNC port {} not ready", port),
            ));
        }

        Ok(())
    }

    fn start_mt5(&self) -> io::Result<()> {
        let home = env::var("HOME").unwrap_or_else(|_| "/tmp".to_string());
        let prefix = format!("{}/.wine_mt5", home);
        let src = format!(
            "{}/.var/app/com.usebottles.bottles/data/bottles/bottles/Mt5/drive_c/Program Files/ST Global Markets MetaTrader 5 Terminal/",
            home
        );
        let dst = format!("{}/drive_c/mt5/", prefix);

        let _ = Command::new("rm").args(["-rf", &prefix]).output();
        Command::new("mkdir")
            .args(["-p", &format!("{}/drive_c", prefix)])
            .output()?;

        if !PathBuf::from(&src).exists() {
            return Err(io::Error::new(
                io::ErrorKind::NotFound,
                format!("MT5 source path not found: {}", src),
            ));
        }

        Command::new("mkdir").args(["-p", &dst]).output()?;
        Command::new("cp").args(["-r", &src, &dst]).output()?;

        let mt5_path = format!(
            "{}ST Global Markets MetaTrader 5 Terminal/terminal64.exe",
            dst
        );
        
        if !PathBuf::from(&mt5_path).exists() {
            return Err(io::Error::new(
                io::ErrorKind::NotFound,
                format!("MT5 executable not found: {}", mt5_path),
            ));
        }

        Command::new("bash")
            .arg("-c")
            .arg(format!(
                "WINEPREFIX='{}' DISPLAY='{}' WINEARCH=win64 WINEDEBUG=-all wine '{}' &",
                prefix, self.vnc_display, mt5_path
            ))
            .spawn()?;

        Ok(())
    }
}

#[tokio::main]
async fn main() -> io::Result<()> {
    let mut manager = Manager {
        vnc_display: String::new(),
        vnc_port: 0,
    };

    if let Err(e) = manager.start_vnc().await {
        eprintln!("VNC Error: {}", e);
        std::process::exit(1);
    }

    println!("VNC Server running on localhost:{}", manager.vnc_port);
    println!("Password: password");

    sleep(Duration::from_secs(10)).await;

    match manager.start_mt5() {
        Ok(()) => println!("MT5 launched"),
        Err(e) => {
            eprintln!("MT5 Error: {}", e);
            println!("VNC running without MT5");
        }
    }

    loop {
        sleep(Duration::from_secs(3600)).await;
    }
}
