# Listening and managing a library

## Music and collections

A downloaded song gets the sleeve of its record, not the picture of the video: the one of the catalogue
it was asked for from, else one found in Deezer by artist and record or title, else the middle of the
video picture cut square. For files you already have, **Maintenance → Repair covers** rewrites the
picture inside each `.m4a` or `.mp3` (the sound is not touched, the old picture is lost). It changes
downloaded files whose picture is not square, pictures that were only cut before, and any other file whose picture has the 16:9 shape of a
video.

Open **Library** to browse artists, albums and songs. Artists show their photo: put an `artist.jpg` in
the artist's own folder (`Music/Artist name/artist.jpg`) to choose it. Otherwise the server looks it up
in Deezer by name, which sends that name to Deezer, and shows the initial when there is none. Use **Search** to find music
already indexed; remote catalog results are not files in your library. Select a
song to play it, or use its actions menu to add it to the queue or save it to a
playlist. **Collection** shows the current account's favorites, playlists and
listening history. The queue belongs to the account in that browser; do not
assume it synchronizes to another device.

An administrator adds folders and runs the library scan. Audiofonyx indexes
existing files rather than uploading them. The file remains on the server and
needs to stay readable for playback. See [First run](first-run.md) if the library
is empty.

### Play and save a song

![The Songs tab with a synthetic track and the bottom player](media/library-songs.png)

1. In **Library → Songs**, search for a title or artist if needed.
2. Select **Play** on the row. The track and progress appear in the bottom player.
3. Open its actions menu to save the song to **Favorites** or add it to a playlist.
   Check the result in **Collection**.
4. To play something later without interrupting the song already playing, add it
   to the queue instead of selecting Play.

## Podcasts

Use **Podcasts** to find a feed or add a supported RSS address. Episode downloads
are separate from subscribing. A feed may fail while already downloaded
episodes or local music remain playable. Do not disable private-network feed
restrictions to work around an unrelated feed error.

## Changes in the next release

Music browsing and search exclude podcast episodes. Find episodes in **Podcasts**;
already downloaded episodes remain playable from their podcast view. A library
rescan should not turn them into songs.

Regular users can remove entries, reorder tracks or delete a playlist they own
in **Collection**. Removing a playlist or an entry does not delete the audio
file. This does not grant access to another person's playlist or to server
library administration. These changes are under development and are not part of
the published beta 2.

### Listening history and device queues

The development candidate records eligible web music listens after 30 seconds
of actual playback, or half the track's known duration if that is shorter. If
duration is unknown, the threshold is 30 seconds. Seeking, buffering, and only
opening a track do not count as listening time. Existing history is not
rewritten; older and third-party clients can report listens differently. See
[Listening history and device resume](../docs/listening-history.md).

When **Continue from another device** is available in the expanded web player,
pause playback here, choose a saved queue from your account, and use **Review
saved queue** before confirming **Copy and leave paused**. This replaces the
queue on this device and restores the saved position without starting playback.
It does not stop or change the source device. If a queue changed while you were
reviewing it, review it again before copying. This is an explicit copy, not
continuous synchronization or remote control.

### Optional bandwidth-limited audio

Original audio remains the default and is the only download format. A compatible
client can request on-demand MP3 at a lower bitrate when the server advertises
conversion support. This requires a compatible FFmpeg; when it is unavailable,
use the original stream. Original streams retain HTTP byte ranges. Converted
streams have no byte ranges and are not saved to the library. Clients that
implement the time-offset protocol can reopen a converted stream at a specific
position rather than seek within the existing response. This is supported by
a reviewed upstream Amperfy revision, not by Amperfy v2.1.1. Use original
audio for offline copies. The [bandwidth streaming reference](../docs/bandwidth-streaming.md)
explains the protocols and limits. Server support does not mean the Android
or car app has conversion or converted-seeking controls.

## Music requests and downloads

Regular users can request music where the feature is available. Administrators
review requests; approval is not the same as a completed download or a playable
track. Check the request or download status before looking for the result in
the library. Only download or import material you have permission to use.

In the next release, a supported media client can read your personal request
notifications and mark them as read with your media token. This is an in-app
feed, not push notifications and not the administrator's request queue.
