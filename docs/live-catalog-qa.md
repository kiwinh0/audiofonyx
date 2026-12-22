# Live catalog profile smoke test

On 2026-12-22, a macOS ARM64 build from clean source revision
`40de36395f4f3e637dad9c0cfd127a47192ecf8f` (binary SHA-256
`caf7320632e8b80548a4fbe38a8e8c9b6b46b42814a4661ad1e9d909758b706a`)
ran on loopback with a disposable empty database and a synthetic local
administrator. One authenticated AudioFonyx request to
`GET /api/v1/catalog/artists/27?profile=1` made a live Deezer public artist
profile lookup. It returned HTTP 200 with artist ID 27, Daft Punk. No provider
account, real library, downloads or further provider requests were used.
The test server and temporary state were removed.

This supplements the controlled catalog test fixtures with one live profile
response. It does not verify charts, discographies, broad provider availability,
quota behavior, or the Discover screen on Android or Android Auto. It did not
change any published artifact.
