# Accounts and clients

## Administrator and user

The browser setup wizard creates the first administrator. The Linux installer prints a one-time protected setup link; containers and source installations use their configured private address. Use access management to make
separate regular accounts for other people rather than sharing administrator
credentials. The administrator manages server settings, library folders and
other users. Regular users have their own listening collections and do not get
the server administration menu.

## Sign-in and sessions

Use the profile security controls to change your password, set up two-factor
authentication or review and revoke sessions. Passkeys are optional and only
appear on a server configured to support them; see
[Configuration](configuration.md). A scheduled database restore invalidates web
sessions, so each user signs in again afterward.

## OpenSubsonic

An administrator configures the separate OpenSubsonic account in settings. Point
the client at the Audiofonyx server's base address and use those credentials,
not the browser account password. Use HTTPS for remote clients. Audiofonyx
implements a subset of the music API; compatibility varies by client and
podcast browsing through OpenSubsonic is not confirmed.
