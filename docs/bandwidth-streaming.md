# Bandwidth-limited streaming

AudioFonyx serves original audio by default. The original source is unchanged,
retains normal HTTP byte ranges and remains the only option for downloads. A
bandwidth-limited stream is generated on demand; it is not saved, indexed or
counted as a listen. Installed clients must opt in explicitly.

The server checks whether its FFmpeg supports both seekable file-descriptor
input and the libmp3lame encoder at startup. Restart AudioFonyx after installing
or upgrading FFmpeg. If that check fails, original streams still work and the
native API does not advertise MP3 transcoding. The transcoder only reads
an already opened local track and cannot open URLs or other files. Debian 13
provides FFmpeg 7.1 with this input protocol, including the AudioFonyx container
runtime. Debian 12's FFmpeg 5.1, including older Bookworm-based images, does
not have it. On those installations, only original streaming is available.

## Native API

- Authenticated GET `/api/v1/library/stream-capabilities` always returns
  `original_byte_ranges: true`. If available, `mp3` also contains
  `bitrates_kbps`, `default_bitrate_kbps` (128), `byte_ranges: false`, and
  `time_offset: true`.
- GET `/api/v1/library/tracks/{id}/stream?format=mp3&max_bitrate=96` returns
  MP3 audio. The requested bitrate is an upper bound: if it falls between
  profiles, AudioFonyx chooses the lower profile. The selected audio bitrate
  is in the `X-Audiofonyx-Bitrate` response header; network overhead is separate.
  `format=raw` or no profile uses the original. A positive `max_bitrate`
  without a format selects MP3; `format=mp3` without a bitrate uses 128 kbps.
- Converted streams have no byte range or reported total response length.
  To seek, cancel the current response and open a new converted stream with
  `start_ms` set to the absolute position in the indexed track. For example,
  `format=mp3&max_bitrate=96&start_ms=12000` starts at 12 seconds.
  Converted responses include `X-Audiofonyx-Start-Ms`. Add that position
  to elapsed playback to report the track timeline; encoder delay and
  padding make this unsuitable for sample-exact splicing. The client must
  supply its own timeline controls; the MP3 representation itself is not
  seekable. Originals and offline downloads continue to use normal ranges.
  HEAD reports representation headers without encoding.
- `start_ms` must be a nonnegative integer on a converted request. A positive
  position must precede the known indexed duration. Invalid syntax or
  combining an offset with raw streaming returns 400
  (`invalid_stream_position`); positions at or beyond the end or with an
  unknown duration return 422 (`stream_position_out_of_bounds`).
- Invalid profiles return 400, an unsupported input returns 422, and an
  unavailable or busy converter returns 503. Busy responses ask clients to
  retry after five seconds. At most two conversions run across both APIs;
  disconnects cancel conversion. Each request is limited to 15 seconds to
  the first encoded bytes. After that there is no total limit, but a stream
  that sends nothing for five minutes, such as one paused for long, is closed
  so that others can use its slot. An interrupted conversion can be resumed
  with a new request and `start_ms`.

## Subsonic compatibility

Legacy [stream](https://opensubsonic.github.io/docs/endpoints/stream/) clients
can request `format=mp3` and/or `maxBitRate`. A bitrate-only request keeps
the original when its stored bitrate is already small enough. If the client
explicitly requests MP3, only an original MP3 within the selected bitrate
can be passed through; without a bitrate, any original MP3 is. Configure MP3, not AAC or Opus, when using a
converted stream. `format=raw` and `/rest/download` always serve the
original. Errors use the normal Subsonic response envelope.

With FFmpeg available, `getOpenSubsonicExtensions` advertises
[`transcodeOffset` version 1](https://opensubsonic.github.io/docs/extensions/transcodeoffset/).
Clients can send `timeOffset` in whole seconds to restart music streaming.
A positive offset prevents original-file passthrough. If a format and
bitrate are omitted, the server selects the default MP3 profile. Explicit
`format=raw` still means no conversion, so it cannot be combined with a
positive offset. The download endpoint ignores streaming parameters and
returns the original, as before.

Amperfy's [Subsonic client at dd74c68](https://github.com/BLeeEZ/amperfy/blob/dd74c68/AmperfyKit/Api/Subsonic/SubsonicApi.swift)
uses the extension to enable reopening a stream at a time offset. Its source
also uses a raw download for original offline copies and reports scrobbles
separately. The server continues to support these independent flows.
Radio stations, ratings and recommendation-based mixes are not part of this
compatibility change. The modern OpenSubsonic Transcoding decision endpoints,
estimated content lengths and persistent transcode caches are not implemented.
No physical iOS or CarPlay client was used to verify this contract.

## Optional seekable MP3

Native playback may opt in with `?format=mp3&max_bitrate=96&seekable=1`.
Do not combine it with `start_ms`. Check the optional `mp3.seekable`
capability first; it is only advertised when FFmpeg and temporary storage
are available. Its limits are 8 minutes of indexed duration, 64 MiB input
and 20 MiB encoded output. Unknown-duration and larger tracks should
use the original. This feature does not affect downloads or OpenSubsonic.

The first request materializes a complete MP3 before responding. Byte ranges
(`206`), its total size, a strong ETag and standard `If-Range` semantics refer
to that MP3, never to the source file. Each request checks the source content;
changing the file invalidates the representation. One seekable representation
is retained in an unlinked temporary file, with at most one materialization
and the existing shared FFmpeg concurrency bound. A busy encoder or an
incompatible concurrent request can return 503; preserve original playback
as a fallback. Generation is bounded to 45 seconds and cancels on disconnect.

### Verification and client notes

The HTTP fixture was verified with Debian 13 FFmpeg 7.1.6 on Linux ARM64 and
emulated AMD64. The cached QA containers were limited to one CPU and 512 MiB
and had no network access apart from their own loopback. Tests verified exact
ranges against the full representation, rejection of out-of-range values,
HEAD, a second authenticated account's access to the shared library, refusal
after its token was revoked (including on a cache hit), and a stale If-Range
falling back to the full new representation after the source changed. Separate
tests verified encoder cancellation and resource release. These were synthetic
audio tests, not measurements of first-byte latency across real libraries.

Cold requests, including HEAD, must wait for encoding. The server allows up to
45 seconds, but a client may choose a shorter preparation budget and use the
original on failure. Converted MP3 is constant bitrate with a known length.
A Media3 client should verify actual seekability and use the
[constant-bitrate MP3 seeking option](https://developer.android.com/reference/androidx/media3/extractor/mp3/Mp3Extractor)
only for this representation if needed. The API tests do not establish device
playback, seek precision, or acceptable cold-start latency for all source files.
