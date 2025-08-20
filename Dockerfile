FROM lscr.io/linuxserver/kasmvnc:latest

# Set environment variables
ENV CUSTOM_USER=mt5user
ENV PASSWORD=yourpassword
ENV TITLE="MetaTrader 5"

# Install Wine and dependencies
RUN apt-get update && apt-get install -y \
    wine \
    wget \
    xvfb \
    python3 \
    python3-pip \
    && rm -rf /var/lib/apt/lists/*

# Install Python MT5 library
RUN pip3 install MetaTrader5

# Download and install MT5
RUN wget -O mt5setup.exe "https://download.mql5.com/cdn/web/metaquotes.software.corp/mt5/mt5setup.exe" \
    && wine mt5setup.exe /S

# Copy startup scripts
COPY start-mt5.sh /usr/local/bin/
RUN chmod +x /usr/local/bin/start-mt5.sh

EXPOSE 3000 6901 8001

CMD ["/usr/local/bin/start-mt5.sh"]
