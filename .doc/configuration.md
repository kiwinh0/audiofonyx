# Configuration

Audiofonyx reads environment variables at startup. The binary does not load a
`.env` file itself; Docker Compose uses `.env` for interpolation and only passes
variables declared in the Compose file. Restart the application after changing
its environment.

| Setting | Default | Purpose |
| --- | --- | --- |
| `AUDIOFONYX_HTTP_ADDR` | `127.0.0.1:8080` | Native HTTP listener. The container listens on port 8080 internally; the supplied Compose file binds it to loopback on the host. |
| `AUDIOFONYX_DATA_DIR` | `data` | Persistent server state. The supplied container uses `/data`. |
| `AUDIOFONYX_LOG_LEVEL` | `info` | Choose `debug`, `info`, `warn` or `error`. |
| `AUDIOFONYX_ACQUISITION_ATTEMPT_TIMEOUT` | `15m` | Maximum active time for one music acquisition attempt, excluding time in the queue. |
| `AUDIOFONYX_ALLOW_PRIVATE_FEED_HOSTS` | `false` | Keep this off unless you intentionally trust private-network podcast sources. |
| `AUDIOFONYX_TRUST_PROXY` | `false` | Set to `true` behind a reverse proxy or a tunnel, to see each visitor at their own address. See [Security](security.md). `AUDIOFONYX_PUBLIC_ORIGIN` with `AUDIOFONYX_TRUSTED_PROXY_IP`, from earlier versions, means the same. |
| `AUDIOFONYX_TRUST_PROXY_HOPS` | `1` | How many proxies or tunnels a request passes through. |
| `AUDIOFONYX_UPDATE_PUBLIC_KEY` | Official key in the container images and Linux service; unset in a source build | Trusted Ed25519 public key, encoded as 64 hexadecimal digits, to check the official releases. An empty value disables the check. |
| `AUDIOFONYX_UPDATE_MODE` | Notice only | Compose always uses notice mode. The Linux service sets `native`, and `AUDIOFONYX_UPDATE_SELF=1` to install from the page. See [Releases and updates](updates.md). |
| `AUDIOFONYX_PASSKEY_RP_ID`, `AUDIOFONYX_PASSKEY_ORIGIN` | Unset | Configure together to enable passkeys. The RP ID is the hostname; use a matching HTTPS origin in a deployment. |

The administrator configures library folders in the web interface. Use server
paths, or paths inside the container for Compose. Play music from a read-only
mount; use a separate writable destination where Audiofonyx needs to import
files. The **Tools** page manages media tool versions, not the Audiofonyx server
binary. Audio acquisition and processing can require external tools even though
the server does not require a separate database or Node.js runtime.
