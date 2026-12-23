# Accounts and clients

## Administrator and user

The browser setup wizard creates the first administrator. Use access management to make
separate regular accounts for other people rather than sharing administrator
credentials. The administrator manages server settings, library folders and
other users. Regular users have their own listening collections and do not get
the server administration menu.

## Sign-in and sessions

Use the profile security controls to change your password, set up two-factor
authentication or review and revoke sessions. A scheduled database restore invalidates web
sessions, so each user signs in again afterward.

Passkeys need no setting on the server. Open Audiofonyx at its `https://`
address, with a domain name rather than an IP address, and add one in the same
security controls. A passkey belongs to that name: it only signs in, and is
only listed and removed, at the address where it was added. Behind a reverse
proxy or a tunnel, the proxy must pass on the address the visitor opened, in
`Host` or `X-Forwarded-Host`, and `X-Forwarded-Proto: https`.

## Profile appearance

Open the account menu and choose **Appearance**. The language menu shows the
English and Spanish names alongside flags. Language is a browser-local
preference; changing it does not change the account or the server's library.

## Client accounts in the next release

These controls are part of the current development candidate, not the
published beta 2. On beta 2, the administrator configures the separate,
server-wide OpenSubsonic account in server settings. Use its credentials,
not a browser account password.

### AudioFonyx on Android

Sign into the intended account in the browser. Open the account menu and select
**Tokens → Create token**. Give the token a device-specific label, confirm your
current password, and enter an authenticator code if two-factor authentication is enabled.
The new token is restricted to media and other supported operations on your
own account, including reading your personal notifications and marking them
as read. It does not expose another account's feed or server administration.
Choose a lifetime of 1–365 days,
or leave it blank for the default of 90 days. Copy the token when it is shown and
paste it into the app's separate token field, not the server URL.

The **Access tokens** list shows scope and expiry and lets you revoke the token
without changing the browser account password. Use a different token for each
device. Existing legacy tokens keep their prior API access until revoked; do
not assume they acquired the new media-only restrictions. A token cannot issue
or manage device credentials: sign in through the browser for that.

### OpenSubsonic clients such as Amperfy

1. In the account menu, open **Tokens → OpenSubsonic credentials** and choose
   **Create OpenSubsonic credential**. Use a label for this device and confirm
   your current password and authenticator code if enabled.
2. Copy the generated username and app password. The generated password is
   displayed only at creation and cannot be retrieved later.
3. In Amperfy, select a Subsonic account and enter the server base URL, for
   example `https://music.example.net`, without adding a `/rest` suffix.
   Use the generated username and app password, not your browser login or the
   Android media token. Use HTTPS for network access.
4. To disconnect that device or replace a lost password, revoke the credential
   from the same browser page and create a replacement if needed.

These credentials work independently of the optional legacy OpenSubsonic
account. A configured legacy account retains its separate collections and queue;
it is not mapped to an Audiofonyx user. Use account-specific credentials for new
clients. OpenSubsonic supports a subset of the API, and client features vary.
For the requests sent by Amperfy v2.1.1, the development server applies a
single playlist update atomically: a rename, comment, removals and additions
either all succeed or none do. Removal indexes refer to the playlist before
the edit; additions go at the end and can repeat a track. The protocol does
not detect a stale playlist revision, so refresh after edits on another device.

See the [server compatibility notes](../docs/amperfy-compatibility.md) for
supported operations. Amperfy is a compatibility reference; playback on a
physical iPhone or CarPlay has not been verified.
