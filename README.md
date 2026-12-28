# Discord Rich Presence for Silo

Discord Rich Presence for Silo (DRPS) is an application that displays your [Silo Server](https://github.com/Silo-Server/silo-server) status on [Discord](https://discord.com/) using [Rich Presence](https://docs.discord.com/developers/rich-presence/overview).

[![Latest Release](https://img.shields.io/github/v/release/makifun/discord-rich-presence-silo?label=Latest%20Release)](https://github.com/makifun/discord-rich-presence-silo/releases/latest)
[![Build Status](https://img.shields.io/github/actions/workflow/status/makifun/discord-rich-presence-silo/release.yml?label=Build&logo=github)](https://github.com/makifun/discord-rich-presence-silo/actions/workflows/release.yml)

## Features

- Automatically displays your Silo Server playback activity (movies and TV episodes) on Discord with poster artwork, progress, buttons, external links, and metadata.
- Web-based user interface for managing all settings, discovering Silo accounts and profiles, and viewing live logs.
- Ability to customise all fields shown in your Rich Presence for each media type using template strings.
- Support for Windows, Linux (including Docker), and macOS.

## Usage

### Getting Started

If you're on Linux, you can [run DRPS with Docker](#docker).

1. Download the latest release for your platform and extract it.
2. Run the executable file.
3. Open the web interface to configure DRPS:
   - Click the DRPS icon in your system tray and select **Web UI**, or
   - Navigate to [http://localhost:8040](http://localhost:8040), or
   - Run the executable file again.
4. In Silo Server, create an administrator API key with the `admin:monitor:read` scope (or an unscoped administrator key).
5. In DRPS, click **Add Server** and enter the Silo Server URL and API key. Select the account and profile to monitor, then save.

On Windows and Linux, DRPS has an icon in the system tray. Clicking this allows you to launch the web interface in your default browser.

Information about each config property and templating is available in the web interface.

The web interface is meant for local access only and must not be exposed to the internet. Even if you expose it, all connections from external networks are blocked by default.

### Discord Setup

Discord must be running on the same machine as DRPS.

The **"Share my activity"** setting must be enabled in Discord for Rich Presence to work.

Navigate to **Discord Settings → Activity Settings → Activity Privacy** to enable it.

### CLI Flags

| Flag                | Environment Variable   | Default Value                                                                                                                                                                                                               | Description              |
| ------------------- | ---------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------ |
| `--data-dir`        | `DRPS_DATA_DIR`        | `drps` in user config directory<details><summary>User config directory path</summary>`%APPDATA%` on Windows<br />`$XDG_CONFIG_HOME` or `$HOME/.config` on Linux<br />`$HOME/Library/Application Support` on macOS</details> | Path to data directory   |
| `--config-file`     | `DRPS_CONFIG_FILE`     | `config.yml` in data directory                                                                                                                                                                                              | Path to config file      |
| `--cache-file`      | `DRPS_CACHE_FILE`      | `cache.json` in data directory                                                                                                                                                                                              | Path to cache file       |
| `--log-file`        | `DRPS_LOG_FILE`        |                                                                                                                                                                                                                             | Path to log file         |
| `--disable-web-ui`  | `DRPS_DISABLE_WEB_UI`  | `false`                                                                                                                                                                                                                     | Disable web interface    |
| `--disable-systray` | `DRPS_DISABLE_SYSTRAY` | `false`                                                                                                                                                                                                                     | Disable system tray icon |

Environment variables take precedence over default values but are overridden by explicitly passed flags.

## Docker

### Image

`ghcr.io/makifun/discord-rich-presence-silo` — built and published by the [Release workflow](.github/workflows/release.yml).

### Docker Compose Example

```yaml
services:
  drps:
    container_name: drps
    image: ghcr.io/makifun/discord-rich-presence-silo:latest
    restart: unless-stopped
    ports:
      - 127.0.0.1:8040:8040
    environment:
      DRPS_UID: 1000
      DRPS_GID: 1000
    volumes:
      - ./data:/app/data
      - /run/user/1000:/run/app
```

Once DRPS is running, navigate to [http://localhost:8040](http://localhost:8040). Click **Add Server** and complete the Silo setup flow with your server URL and API key.

Make sure to bind the port only to `127.0.0.1` as shown above.

### Volumes

| Path        | Purpose                                                     |
| ----------- | ----------------------------------------------------------- |
| `/app/data` | Directory for persistent config and cache storage           |
| `/run/app`  | Discord's runtime directory for inter-process communication |

Discord's runtime directory is determined by the first set environment variable from the list below, checked in the environment where Discord is running:

1. `XDG_RUNTIME_DIR`
2. `TMPDIR`
3. `TMP`
4. `TEMP`

If none are set, `/tmp` is used.

For example, if `XDG_RUNTIME_DIR` is `/run/user/1000`, mount that directory into the container at `/run/app`.

### Environment Variables

| Variable                    | Description                                            |
| --------------------------- | ------------------------------------------------------ |
| `DRPS_UID`                  | UID of the user running Discord (find by running `id`) |
| `DRPS_GID`                  | GID of the user running Discord (find by running `id`) |
| `DRPS_NO_RUNTIME_DIR_CHOWN` | Set to `true` to skip ownership change of `/run/app`   |

When both `DRPS_UID` and `DRPS_GID` are set, DRPS changes ownership of `/run/app` and `/app` to match the specified UID and GID to prevent permission issues.

### Containerised Discord

To run Discord in a container as well, mount a shared directory from the host into both the Discord container (as Discord's runtime directory) and the DRPS container (at `/run/app`). Ensure that the shared directory is owned by the user the containerised Discord process runs as.

<details>

<summary>Example</summary>

**Docker Compose example using [kasmweb/discord](https://hub.docker.com/r/kasmweb/discord)**

```yaml
services:
  kasmweb-discord:
    container_name: kasmweb-discord
    image: kasmweb/discord:1.14.0
    restart: unless-stopped
    ports:
      - 127.0.0.1:6901:6901
    shm_size: 512m
    environment:
      VNC_PW: password
      XDG_RUNTIME_DIR: /run/user/1000
    volumes:
      - ./discord:/home/kasm-user/.config/discord
      - ./runtime:/run/user/1000
    user: 0:0
    entrypoint: sh -c "chown -R kasm-user:kasm-user /home/kasm-user && chmod 700 /run/user/1000 && chown -R kasm-user:kasm-user /run/user/1000 && su kasm-user -c '/dockerstartup/kasm_default_profile.sh /dockerstartup/vnc_startup.sh /dockerstartup/kasm_startup.sh'"
  drps:
    container_name: drps
    image: ghcr.io/makifun/discord-rich-presence-silo:latest
    restart: unless-stopped
    ports:
      - 127.0.0.1:8040:8040
    volumes:
      - ./data:/app/data
      - ./runtime:/run/app:ro
    depends_on:
      - kasmweb-discord
```

</details>

### Docker on Windows and macOS

DRPS's container image is Linux-based. Docker uses virtualisation to run Linux containers on Windows and macOS. In such cases, for DRPS to communicate with Discord, Discord needs to run in a Linux container as well, as per the instructions above.

## Other Information

### Image Upload Providers

DRPS downloads poster images from your Silo Server and uploads them to an external image host to enable Discord to fetch and serve those images. The following image upload providers are available:

- [Litterbox](https://litterbox.catbox.moe/) (default)
- [ImgBB](https://imgbb.com/)
- [Imgur](https://imgur.com/)
- [Copyparty](https://github.com/9001/copyparty) (self-hosted)

### Antivirus False Positives

DRPS is written in [Go](https://go.dev/), and unfortunately, antivirus programs frequently misidentify compiled Go binaries.

This issue is directly addressed in Go's [official documentation](https://go.dev/doc/faq#virus):

> **Why does my virus-scanning software think my Go distribution or compiled binary is infected?**
>
> This is a common occurrence, especially on Windows machines, and is almost always a false positive. Commercial virus scanning programs are often confused by the structure of Go binaries, which they don’t see as often as those compiled from other languages.
>
> In any case, if you believe the report is in error, please report a bug to the supplier of your virus scanner. Maybe in time virus scanners can learn to understand Go programs.

If you encounter this false positive issue, add an exception for DRPS's executable in your antivirus settings.

If you'd like to verify the safety of DRPS, everything is fully transparent:

- You can inspect the complete source code in this repository.
- The released executables are built automatically using GitHub Actions. [[Workflow Runs](https://github.com/makifun/discord-rich-presence-silo/actions/workflows/release.yml)]
- GitHub generates attestations to prove that the released executables are built using the exact code and automated workflow you see in this repository.
