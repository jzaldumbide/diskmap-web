#!/bin/sh
CONF=/etc/config/qpkg.conf
QPKG_NAME="DiskMapWeb"
QPKG_ROOT=`/sbin/getcfg $QPKG_NAME Install_Path -f ${CONF}`
PIDFILE="/var/run/diskmap-web.pid"
LOGFILE="${QPKG_ROOT}/diskmap-web.log"
BIN="${QPKG_ROOT}/diskmap-web"

export DISKMAP_PORT="8790"
export DISKMAP_DATA_DIR="${QPKG_ROOT}/data"

case "$1" in
  start)
    ENABLED=$(/sbin/getcfg $QPKG_NAME Enable -u -d FALSE -f $CONF)
    if [ "$ENABLED" != "TRUE" ]; then
      echo "$QPKG_NAME is disabled."
      exit 1
    fi
    if [ -f "$PIDFILE" ] && kill -0 "$(cat "$PIDFILE")" 2>/dev/null; then
      echo "$QPKG_NAME is already running."
      exit 0
    fi
    mkdir -p "$DISKMAP_DATA_DIR"
    chmod +x "$BIN"
    nohup "$BIN" >> "$LOGFILE" 2>&1 &
    echo $! > "$PIDFILE"
    echo "$QPKG_NAME started on port $DISKMAP_PORT."
    ;;

  stop)
    if [ -f "$PIDFILE" ]; then
      PID=$(cat "$PIDFILE")
      if kill -0 "$PID" 2>/dev/null; then
        kill "$PID"
        sleep 1
        kill -9 "$PID" 2>/dev/null || true
      fi
      rm -f "$PIDFILE"
    fi
    echo "$QPKG_NAME stopped."
    ;;

  restart)
    $0 stop
    $0 start
    ;;

  status)
    if [ -f "$PIDFILE" ] && kill -0 "$(cat "$PIDFILE")" 2>/dev/null; then
      echo "$QPKG_NAME is running (PID $(cat "$PIDFILE"))."
      exit 0
    else
      echo "$QPKG_NAME is not running."
      exit 1
    fi
    ;;

  *)
    echo "Usage: $0 {start|stop|restart|status}"
    exit 1
    ;;
esac

exit 0
