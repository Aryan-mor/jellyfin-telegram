# Troubleshooting

Start here when the install or the setup does not work. Find the message or symptom, then do
what it says. If nothing helps, see [Still stuck](#still-stuck) at the end.

Where things are, if you used the installer:

| | Windows | Linux |
|---|---|---|
| Program folder | `%LOCALAPPDATA%\kino` | `~/kino` |
| Settings | `.env` in that folder | `.env` in that folder |
| Log (send the last lines) | `data\kino.log` | `data/kino.log` |
| Data, sessions, first password | `data\` in that folder | `data/` in that folder |
| Settings | The **Kino** app | The **Kino** app |

## Install problems

**Windows says "Windows protected your PC" (SmartScreen).**
The program is new and not signed, so Windows warns. Click **More info**, then **Run anyway**.

**PowerShell says "running scripts is disabled".**
Use the `install-windows.cmd` file instead (double-click it). It runs the installer with the
right setting. Or, in a PowerShell window:
`irm https://github.com/Aryan-mor/kino/releases/latest/download/install.ps1 -OutFile $env:TEMP\kino-install.ps1; & $env:TEMP\kino-install.ps1`

**The installer window says only "Access is denied."**
Defender blocks the old `irm | iex` command line (`Trojan:Win32/Commando.B!ml`). Download a fresh
`install-windows.cmd` or `install-nightly-windows.cmd` from the latest release. Do not turn Defender off.

**The download fails or says 404.**
Check that you are online and that the [Releases page](https://github.com/Aryan-mor/kino/releases)
has at least one release. If a proxy or antivirus blocks GitHub, download the zip or tar.gz for
your system by hand, unpack it into an empty folder and run the one file inside.

**My antivirus deleted the file.**
Unsigned new programs are sometimes flagged by mistake. Restore it, add the program folder to the
exclusions, and run the installer again. You can compare the file with `SHA256SUMS.txt` on the release.

**Linux: "Unsupported CPU".**
Builds exist for x86-64 (`amd64`) and ARM64 (`arm64`) only.

**Linux: the service does not start.**
Run `journalctl --user -u kino -n 50` and read the last lines. If systemd is not
available for your user, run `~/kino/kino` in a terminal instead.

**Linux: the app does not open.**
Start it in a terminal to read the error: `~/kino/kino-desktop.AppImage`. If it
names FUSE, install `libfuse2` (Ubuntu 24.04: `libfuse2t64`), or start it with
`--appimage-extract-and-run`. If it names the sandbox, start it with `--no-sandbox`.

## The app does not reach the service

- **"The service does not answer."** Press **Start the service**. If nothing changes after a minute, read
  the last lines of `data/kino.log` in the program folder.
- **"The service needs an update."** The service is older than the app. Press **Update the service**, or
  run the install command from the README again.
- **"The code is not right any more."** Copy the code again in the app on the computer that runs the
  service, or read it in the file `panel.code` next to `.env`.
- **"cannot serve on ...: address already in use".** Another program uses port 8097, or
  kino is already running (check the Task Manager or `ps`). Stop the other one, or
  put `GATEWAY_LISTEN=0.0.0.0:8100` in `.env` to use another port.
- **Signing in or creating a channel is refused.** Do that in the app on the computer that runs the
  service, or over Tailscale. Other computers are refused on purpose.
- **A firewall question appears.** Allow it on private networks. It is only needed to open
  Kino from your phone or TV.

## Signing in with your phone number

**"this build has no built-in api_id. Open Advanced and enter yours".**
This build was made without the shared Telegram app. Open **Advanced** in the app and enter
your own `api_id` and `api_hash`:

1. Go to [my.telegram.org](https://my.telegram.org) and sign in with your phone number.
2. Open **API development tools** and create an app (any name).
3. Copy the `api_id` (a number) and `api_hash` (letters and digits) into the app.

If my.telegram.org shows only "ERROR", wait a few minutes and try again, try another network or
turn off a VPN. This is a Telegram-side problem that is usually temporary.

**The code does not arrive.**
It comes as a message **inside the Telegram app** (from "Telegram"), not as an SMS. Check your
other devices. Write the number with the country code, for example `+49...`. After several
attempts Telegram makes you wait; wait the time it says and try once.

**"Too many attempts" or "flood".**
Telegram limits how often you can ask for a code or create bots. Wait, without retrying, for
the time shown (it can be an hour or a day), then try again.

**It asks for a password.**
That is your Telegram two-step verification password, not the code.

**"Telegram allows 20 bots on one account, and this one is full".**
Delete bots you do not use in [@BotFather](https://t.me/BotFather) (`/mybots`), or give the
setup a link to one message in a channel whose bots are already admins.

**"@BotFather did not answer" or "did not give a token".**
Try again in a minute. If it keeps failing, create the bots by hand with `/newbot` in BotFather and
use the **Manual** option in the setup.

**"this Telegram account already has as many public channels as Telegram allows".**
Make one of your public channels private, or keep the new channel private.

## After the sign-in

**I do not know the user name or password.**
Open **Sign in details** in the app, or read `kino-credentials.json` in the `data` folder. If that file is
gone, press **Change password** on the **Overview** page of the app.

**The app on my TV does not find the server.**
Allow UDP port 7359 in the firewall of the computer that runs Kino, or type the address. A guest network often
keeps devices apart.

**"no key fits this file" when I restore a backup.**
Sign in under **Accounts** with the Telegram account that made the backup. Its key is a message with
`#kinobackupkey` in the Saved Messages of that account.

**"too many wrong passwords, wait a minute".**
Five wrong passwords lock the name for a minute. Wait, then try once more.

**There are no posters or descriptions.**
Titles are looked up in the first minutes after the start. If none come, TMDB may be blocked or the built-in key
may be over its limit. Put your own free key in `.env` as `TMDB_API_KEY` and restart.

**A film does not play, but others do.**
Kino sends the original file and never converts it. Try another player in the app, or another app.

**"Jellyfin did not start in time".** (only with `JELLYFIN_MANAGED=true`)
The first start downloads and prepares Jellyfin, which can take a few minutes on a slow disk.
Wait, then restart the program. If it fails again, read the Jellyfin log in `data/jellyfin/`.
Make sure the disk has at least 2 GB free.

**"no Jellyfin build for ...".**
There is no automatic Jellyfin for your system. Install Jellyfin yourself, then use
the existing-Jellyfin option in setup (it needs the address and an API key), or set `JELLYFIN_URL`.

**"checksum mismatch, refusing to run it".**
The Jellyfin download was damaged on the way. Run again; if it repeats, your network or proxy is
changing the file.

**A bot is marked red in the app.**
Open the channel in Telegram, go to *Administrators* and make sure the bot is an admin that can
post messages.

**I uploaded a video and nothing shows up.**
Wait a minute: the library is updated about once a minute. Then check that the file is a video
(not a photo). With an external Jellyfin, check that it has finished its first scan.

**Playback stutters or does not start.**
More bots give more speed. Add bots in the app under **Bots**. A slow home connection is also
a common cause.

## Start again from zero

This removes your settings and sign-in, not the videos in your Telegram channel.

1. Stop the program (Windows: end `kino.exe` in Task Manager; Linux:
   `systemctl --user stop kino`).
2. In the program folder, delete `.env` and the `data` folder (and `library` if you want a fresh
   library).
3. Open the app and start the service. The setup comes back.

## Update or remove

- **Update:** run the install command from the README again. Settings and library are kept.
- **Remove on Windows:** delete the program folder, the `kino` task in Task Scheduler,
  and **Kino** in *Settings > Apps*.
- **Remove on Linux:** `systemctl --user disable --now kino`, then delete
  `~/kino`, `~/.config/systemd/user/kino.service` and the
  `kino.desktop` files.

## Still stuck

Open an [issue](https://github.com/Aryan-mor/kino/issues) and include:

- your system (Windows or Linux, and the version) and the program version shown in the app,
- the exact message you saw, and what you clicked just before,
- the last lines of the log, `data/kino.log` in the program folder.

Hide your bot tokens, `api_hash`, the setup `code` and any phone numbers before you post.
