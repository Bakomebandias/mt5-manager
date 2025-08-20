#!/bin/bash
chown -R vncuser:vncuser /home/vncuser
exec /usr/bin/supervisord -c /etc/supervisor/conf.d/supervisord.conf