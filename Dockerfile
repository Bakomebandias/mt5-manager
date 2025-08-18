FROM ubuntu:22.04

RUN dpkg --add-architecture i386 && \
    apt-get update && \
    apt-get install -y sudo xvfb xauth x11-apps wget curl unzip gnupg2 ca-certificates wine64 wine32 winbind locales

ENV DISPLAY=:1
ENV WINEARCH=win64
ENV WINEPREFIX=/wineprefix

WORKDIR /opt/winpy
RUN wget -O winpython.zip "https://github.com/winpython/winpython/releases/download/5.3.20240516/Winpython64-3.11.8.0dot.exe"
RUN wine Winpython64-3.11.8.0dot.exe /VERYSILENT

WORKDIR /opt/mt5
RUN wget -O mt5setup.exe "https://download.mql5.com/cdn/web/metaquotes.software.corp/mt5/mt5setup.exe"
RUN wine mt5setup.exe /silent

WORKDIR /app
COPY . /app

COPY requirements.txt /app/requirements.txt

RUN wine /wineprefix/drive_c/WinPython/python-3.11.8.amd64/Scripts/pip.exe install -r /app/requirements.txt

EXPOSE 8000

COPY docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh

CMD ["/docker-entrypoint.sh"]
