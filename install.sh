#!/bin/sh
# One-step installer for Linux.
#   curl -fsSL https://github.com/Aryan-mor/jellyfin-telegram/releases/latest/download/install.sh | sh
# It downloads the latest build into ~/jellyfin-telegram, makes it start at login (systemd user
# service) and installs the desktop app, where the setup happens. Run it again to update; settings
# and library are kept. JFTG_NO_APP=1 leaves the desktop app out.
set -eu

repo="Aryan-mor/jellyfin-telegram"
dir="${JFTG_DIR:-$HOME/jellyfin-telegram}"

case "$(uname -m)" in
  x86_64|amd64) arch=amd64 app_arch=x86_64 ;;
  aarch64|arm64) arch=arm64 app_arch=arm64 ;;
  *) echo "Unsupported CPU: $(uname -m)" >&2; exit 1 ;;
esac

mkdir -p "$dir"
# A later run with no channel set stays on the channel already installed.
channel="${JFTG_CHANNEL:-}"
if [ -z "$channel" ] && [ -f "$dir/channel" ]; then
  channel=$(tr -d '[:space:]' < "$dir/channel")
fi
case "$channel" in
  nightly) channel=nightly ;;
  *) channel=stable ;;
esac
printf '%s\n' "$channel" > "$dir/channel"

echo "Downloading jellyfin-telegram ($channel)..."
tmp="$(mktemp)"
if [ "$channel" = nightly ]; then
  # The releases page, not the API. The API rate limit made this installer fail.
  tag=$(curl -fsSL -A jellyfin-telegram "https://github.com/$repo/releases.atom" | awk '
      match($0, /v[0-9]+\.[0-9]+\.[0-9]+-nightly\.[0-9]+/) {
        print substr($0, RSTART, RLENGTH)
        exit
      }
    ')
  if [ -z "$tag" ]; then
    echo "No nightly release yet." >&2
    exit 1
  fi
  release="https://github.com/$repo/releases/download/$tag"
else
  release="https://github.com/$repo/releases/latest/download"
fi
curl -fsSL "$release/jellyfin-telegram-linux-$arch.tar.gz" -o "$tmp"
systemctl --user stop jellyfin-telegram 2>/dev/null || true
tar xzf "$tmp" -C "$dir"
rm -f "$tmp"
chmod +x "$dir/jellyfin-telegram"

# The desktop app, where the setup and the settings are. A server without a screen does not need it:
# the app on another computer connects to this one.
has_screen() { [ -n "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ]; }

write_launcher() {
  cat > "$1" <<EOF
[Desktop Entry]
Type=Application
Name=Jellyfin Telegram
Comment=Set up and manage jellyfin-telegram
Exec="$app"
Terminal=false
Categories=AudioVideo;
EOF
}

install_app() {
  echo "Downloading the Jellyfin Telegram app..."
  curl -fsSL "$release/jellyfin-telegram-desktop-linux-$app_arch.AppImage" -o "$app.new" || return 1
  chmod +x "$app.new"
  mv -f "$app.new" "$app"
  mkdir -p "$HOME/.local/share/applications"
  write_launcher "$HOME/.local/share/applications/jellyfin-telegram.desktop"
  desk="$(xdg-user-dir DESKTOP 2>/dev/null || echo "$HOME/Desktop")"
  if [ -d "$desk" ]; then
    write_launcher "$desk/jellyfin-telegram.desktop"
    chmod +x "$desk/jellyfin-telegram.desktop"
    command -v gio >/dev/null 2>&1 && gio set "$desk/jellyfin-telegram.desktop" metadata::trusted true 2>/dev/null || true
  fi
}

app="$dir/jellyfin-telegram-desktop.AppImage"
app_ready=no
if [ "${JFTG_NO_APP:-}" != 1 ] && has_screen; then
  if install_app; then
    app_ready=yes
  else
    rm -f "$app.new"
    echo "The app could not be downloaded. Get it from https://github.com/$repo/releases" >&2
  fi
fi

if command -v systemctl >/dev/null 2>&1 && systemctl --user show-environment >/dev/null 2>&1; then
  unitdir="$HOME/.config/systemd/user"
  mkdir -p "$unitdir"
  cat > "$unitdir/jellyfin-telegram.service" <<EOF
[Unit]
Description=jellyfin-telegram
After=network-online.target

[Service]
WorkingDirectory=$dir
ExecStart=$dir/jellyfin-telegram serve
Restart=on-failure

[Install]
WantedBy=default.target
EOF
  systemctl --user daemon-reload
  systemctl --user enable --now jellyfin-telegram
  # Keep it running after logout and start it at boot.
  loginctl enable-linger "$USER" 2>/dev/null || true
  sleep 2
  echo
  echo "Installed and running."
  if [ "$app_ready" = yes ]; then
    echo "The app opens now. Later, find Jellyfin Telegram in your applications menu."
    nohup "$app" >/dev/null 2>&1 &
  elif ! has_screen; then
    # Empty when the setup was finished before: the service prints these only until then.
    connect="$(journalctl --user -u jellyfin-telegram -n 40 --no-pager -o cat 2>/dev/null | grep -E '^ +(http|code )' || true)"
    if [ -n "$connect" ]; then
      echo "Open the Jellyfin Telegram app and connect it to one of these addresses with this code:"
      printf '%s\n' "$connect"
    fi
  fi
else
  echo "systemd is not available for your user, starting it in this terminal."
  cd "$dir" && exec ./jellyfin-telegram
fi
