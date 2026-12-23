# Security

Audiofonyx is development software and has not been independently security-audited.
There is no supported release yet.

Please report vulnerabilities privately through GitHub’s **Security → Report a vulnerability**
flow if it is enabled. Do not open a public issue with details of an exploitable bug.
Include the affected version, what happened, and the expected impact. Do not include
credentials, session tokens or private library contents.

- The binary binds to `127.0.0.1` by default; the Linux service and the container listen on
  the network. Until the first administrator exists, whoever reaches the server first can
  create it. Complete setup before allowing remote access.
- The first-party API always needs a browser session or an API token, also before setup;
  only health, basic system information, setup and sign-in are public. OpenSubsonic uses its own
  credentials, or the account password for clients that send it (never for accounts with
  two-factor sign-in), and an address that sends twenty wrong passwords in a row for a name waits five minutes. Protect the data directory and keep the encryption key
  separate from any database snapshot you share.
- Use HTTPS for remote access and do not expose an unauthenticated installation.
  Download only from sources you trust; media tools process upstream data.
