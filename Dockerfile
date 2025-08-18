FROM ubuntu:22.04

# Install base dependencies
RUN dpkg --add-architecture i386 && \
    apt-get update && \
    apt-get install -y wget curl unzip gnupg2 ca-certificates \
    sudo xvfb xauth x11-apps cabextract fonts-liberation \
    wine64 wine32 winbind locales tini

# Install winetricks
RUN wget -O /usr/local/bin/winetricks https://raw.githubusercontent.com/Winetricks/winetricks/master/src/winetricks && \
    chmod +x /usr/local/bin/winetricks

# Set Wine environment
ENV WINEARCH=win64
ENV WINEPREFIX=/wineprefix

# Initialize Wine prefix
RUN wineboot --init

# Install common required fonts/runtimes for Windows apps (OLE/COM issues)
RUN winetricks -q corefonts vcrun6

# Set up and install WinPython
WORKDIR /opt/winpy
RUN wget -O Winpython64-3.13.5.0dot.exe "https://github.com/winpython/winpython/releases/download/16.6.20250620final/Winpython64-3.13.5.0dot.exe"
RUN xvfb-run -a --server-args='-screen 0 1024x768x16' wine Winpython64-3.13.5.0dot.exe /VERYSILENT

# Set up and install MetaTrader 5
WORKDIR /opt/mt5
RUN wget -O mt5setup.exe "https://download.mql5.com/cdn/web/metaquotes.software.corp/mt5/mt5setup.exe"
RUN xvfb-run -a --server-args='-screen 0 1024x768x16' wine mt5setup.exe /silent

# Copy app code and install Python requirements
WORKDIR /app
COPY . /app
RUN xvfb-run -a --server-args='-screen 0 1024x768x16' wine "/wineprefix/drive_c/WinPython/python-3.13.5.amd64/Scripts/pip.exe" install -r requirements.txt

# Entrypoint setup
COPY docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh

EXPOSE 8000

CMD ["/docker-entrypoint.sh"]
