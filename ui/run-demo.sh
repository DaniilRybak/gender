#!/usr/bin/env bash
set -euo pipefail

# Run from the ui directory
cd "$(dirname "$0")"

mkdir -p tmp

# Start AI server if not running
if ! pgrep -f "ai_server_example.py" >/dev/null 2>&1; then
  echo "[AI] Starting server on 127.0.0.1:5000..."
  nohup python3 ai_server_example.py --host 127.0.0.1 --port 5000 >/dev/null 2>&1 &
  sleep 1
else
  echo "[AI] Server already running."
fi

# Start ffmpeg capture to tmp/webcam.jpg (Ctrl+C to stop)
if command -v ffmpeg >/dev/null 2>&1; then
  echo "[FFMPEG] Capturing camera 0 to tmp/webcam.jpg (30 fps, 1280x720)"
  ffmpeg -f avfoundation -framerate 30 -video_size 1280x720 -i "0" \
    -vf scale=640:-1 -q:v 2 -update 1 tmp/webcam.jpg
else
  echo "[FFMPEG] ffmpeg not found. Install via: brew install ffmpeg"
  echo "[ALT] Or use imagesnap: brew install imagesnap; then:\nwhile true; do imagesnap -w 0.2 tmp/webcam.jpg; sleep 0.2; done"
fi
