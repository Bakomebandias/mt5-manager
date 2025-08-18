FROM ubuntu:22.04

RUN dpkg --add-architecture i386 && \
    apt-get update && \
    apt-get install -y sudo software-properties-common \
    xvfb xauth x11-apps wget curl unzip gnupg2 ca-certificates \
    python3-pip python3-dev git wine64 wine32 winbind locales

RUN pip3 install --upgrade pip

RUN locale-gen en_US.UTF-8
ENV LANG=en_US.UTF-8
ENV LANGUAGE=en_US:en
ENV LC_ALL=en_US.UTF-8

ENV DISPLAY=:1
ENV WINEDEBUG=-all

ENV WINEARCH=win64
ENV WINEPREFIX=/wineprefix

WORKDIR /opt/mt5
RUN wget -O mt5setup.exe "https://download.mql5.com/cdn/web/metaquotes.software.corp/mt5/mt5setup.exe" && \
    wine mt5setup.exe /silent

RUN pip3 install fastapi uvicorn MetaTrader5

WORKDIR /app
COPY . /app

EXPOSE 8000

COPY docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh

CMD ["/docker-entrypoint.sh"]
