FROM ubuntu:22.04

RUN dpkg --add-architecture i386 && \
    apt-get update && \
    apt-get install -y sudo xvfb xauth x11-apps wget curl unzip gnupg2 ca-certificates \
    wine64 wine32 winbind locales winetricks

ENV DISPLAY=:1
ENV WINEARCH=win64
ENV WINEPREFIX=/wineprefix

RUN wineboot --init

# Add these packages for better Windows compatibility
RUN winetricks -q vcrun2019 corefonts

WORKDIR /opt/winpy
# Using WinPython 2025-03 final with Python 3.13.5
RUN wget -O Winpython64-3.13.5.0dot.exe "https://github.com/winpython/winpython/releases/download/16.6.20250620final/Winpython64-3.13.5.0dot.exe"
RUN wine Winpython64-3.13.5.0dot.exe /VERYSILENT

WORKDIR /opt/mt5
RUN wget -O mt5setup.exe "https://download.mql5.com/cdn/web/metaquotes.software.corp/mt5/mt5setup.exe"
RUN wine mt5setup.exe /silent

WORKDIR /app
COPY . /app

# Update the Python path to match the new WinPython version (Python 3.13.5)
RUN wine "/wineprefix/drive_c/WinPython/python-3.13.5.amd64/Scripts/pip.exe" install -r requirements.txt

COPY docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh

EXPOSE 8000

CMD ["/docker-entrypoint.sh"]