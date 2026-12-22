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
  `bitrates_kbps`, `default_bitrate_kbps` (128), and `byte_ranges: false`.
- GET `/api/v1/library/tracks/{id}/stream?format=mp3&max_bitrate=96` returns
  MP3 audio. The requested bitrate is an upper bound: if it falls between
  profiles, AudioFonyx chooses the lower profile. The selected audio bitrate
  is in the `X-Audiofonyx-Bitrate` response header; network overhead is separate.
  `format=raw` or no profile uses the original. A positive `max_bitrate`
  without a format selects MP3; `format=mp3` without a bitrate uses 128 kbps.
- Converted streams start at the beginning, have no byte range or reported
  length, and cannot be resumed or reliably sought. Use originals for seeking
  and offline copies. HEAD reports representation headers without encoding.
- Invalid profiles return 400, an unsupported input returns 422, and an
  unavailable or busy converter returns 503. Busy responses ask clients to
  retry after five seconds. At most two conversions run across both APIs;
  disconnects cancel conversion. Each request is limited to 15 seconds to
  the first encoded bytes and 15 minutes overall. Interrupted conversions
  can be retried from the beginning with a new request.

## Subsonic compatibility

Legacy [stream](https://opensubsonic.github.io/docs/endpoints/stream/) clients
can request `format=mp3` and/or `maxBitRate`. A bitrate-only request keeps
the original when its stored bitrate is already small enough. If the client
explicitly requests MP3, only an original MP3 within the selected bitrate
can be passed through. Configure MP3, not AAC or Opus, when using a
converted stream. `format=raw` and `/rest/download` always serve the
original. Errors use the normal Subsonic response envelope.

This does not implement the modern OpenSubsonic Transcoding or Transcode
Offset extensions, estimated content lengths, format negotiation or a
persistent transcode cache. Client-side playback and seeking support may
vary. Original playback is unchanged.

A future position-aware stream would need a separate time-offset contract and
client support for reopening the decoder at that position. It would not be a
byte range over the original file. True byte-range support would require
producing and addressing an immutable converted representation.
