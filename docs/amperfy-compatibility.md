# Amperfy compatibility

This audit compared the requests sent by
[Amperfy v2.1.1 at c165a7a](https://github.com/BLeeEZ/amperfy/blob/c165a7a8df7bbf4f593dd75b2e34719d74c7851f/AmperfyKit/Api/Subsonic/SubsonicServerApi.swift)
with the server's Subsonic routes and response shapes. A revocable
OpenSubsonic device credential is the safest way in. The account name and
password also work for accounts without two-factor sign-in, through the
client's legacy login, which autodetect tries by itself
([ADR 0022](adr/0022-account-password-for-opensubsonic.md)). This has not been
tried on a physical iPhone.

| Client operation | Server behavior |
| --- | --- |
| Browse and search | Music folders, indexes, artists, albums, songs, genres, random songs and paginated search are implemented. Album lists accept Amperfy's offset and size; search uses independent category limits and offsets. |
| Play or download | Raw streaming and downloads preserve original bytes and HTTP ranges. The MP3 preference can convert when the selected FFmpeg is available. v2.1.1 does not send the extended seek parameter; converted-stream reopening was found in the separately reviewed [upstream client revision](bandwidth-streaming.md#subsonic-compatibility). |
| Favorites and history | Star/unstar and getStarred2 use the owning account. The client sends scrobble submission and timestamp; now-playing notifications do not count as history. |
| Personal playlists | Read, create, update and delete are scoped to the owner. A combined rename/comment/insert/remove update is one transaction. Removal indexes select occurrences in the pre-edit list; additions are appended, duplicates are retained, and surviving occurrence identifiers stay stable. An invalid index or unknown added track rejects the whole edit. The protocol does not carry a playlist revision, so refresh after external edits. |
| Podcasts and lyrics | Read-only podcast channels, their episode lists, newest episodes, ready local media and song lyrics are supported. Deleting a shared podcast episode through a compatibility device is not supported. |

Internet radio, rating and recommendation mixes are also unsupported. A
request for any of these operations returns a protocol error rather than
pretending to manage data or returning invented results. The server does
not synchronize Amperfy's local cache or internal player queue as first-party
state.

The combined playlist edit was exercised over HTTP with Amperfy's request
fields, a synthetic two-track library and separate account device credentials.
Server protocol coverage is not verification on a physical iPhone or CarPlay.
