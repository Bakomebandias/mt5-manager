FROM ubuntu:22.04

# Install dependencies
RUN dpkg --add-architecture i386 && \
    apt-get update && \
    apt-get install -y sudo xvfb xauth x11-apps wget curl unzip gnupg2 ca-certificates \
    wine64 wine32 winbind locales

# Set up environment
ENV DISPLAY=:99
ENV WINEARCH=win64
ENV WINEPREFIX=/wineprefix

# Initialize wine with xvfb
RUN Xvfb :99 -screen 0 1024x768x16 & \
    sleep 2 && \
    wineboot --init && \
    sleep 5 && \
    pkill Xvfb

# Download and install WinPython with xvfb
WORKDIR /opt/winpy
RUN wget -O Winpython64-3.13.5.0dot.exe "https://github.com/winpython/winpython/releases/download/16.6.20250620final/Winpython64-3.13.5.0dot.exe"
RUN Xvfb :99 -screen 0 1024x768x16 & \
    sleep 2 && \
    wine Winpython64-3.13.5.0dot.exe /VERYSILENT && \
    sleep 10 && \
    pkill Xvfb

# Download and install MT5 with xvfb
WORKDIR /opt/mt5
RUN wget -O mt5setup.exe "https://download.mql5.com/cdn/web/metaquotes.software.corp/mt5/mt5setup.exe"
RUN Xvfb :99 -screen 0 1024x768x16 & \
    sleep 2 && \
    wine mt5setup.exe /silent && \
    sleep 10 && \
    pkill Xvfb

# Set up application
WORKDIR /app
COPY . /app

# Install Python dependencies
RUN Xvfb :99 -screen 0 1024x768x16 & \
    sleep 2 && \
    wine "/wineprefix/drive_c/WinPython/python-3.13.5.amd64/Scripts/pip.exe" install -r requirements.txt && \
    pkill Xvfb

# Set up entrypoint
COPY docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh

EXPOSE 8000

CMD ["/docker-entrypoint.sh"]
