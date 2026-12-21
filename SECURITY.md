# Security

Audiofonyx is development software and has not been independently security-audited.
There is no supported release yet.

Please report vulnerabilities privately through GitHub’s **Security → Report a vulnerability**
flow if it is enabled. Do not open a public issue with details of an exploitable bug.
Include the affected version, what happened, and the expected impact. Do not include
credentials, session tokens or private library contents.

- By default the server binds to `127.0.0.1`. Its first-party API is open until the
  first administrator is created. Complete setup locally before allowing remote access.
- Browser sessions and API tokens protect the first-party API after setup. OpenSubsonic
  uses its own credentials. Protect the data directory and keep the encryption key
  separate from any database snapshot you share.
- Use HTTPS for remote access and do not expose an unauthenticated installation.
  Download only from sources you trust; media tools process upstream data.
