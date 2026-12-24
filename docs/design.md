# Design language

Audiofonyx is a **personal sound archive**, not a dashboard. The interface is deliberately calm:
quiet neutral surfaces, one indigo accent, excellent typography, clear hierarchy and short,
purposeful motion. It should feel like a well-made desktop music app you could live in every day,
not like a theme applied for effect.

Previous passes (Estudio, Papel, Lado B, Emisora and the shelf experiment) are discarded. Do not
reuse their neon glow, editorial-poster, hard-border, printed-card or album-spine devices.

## Principles

1. **One primary action per screen.** Everything else is a link, secondary button or detail.
2. **Order is part of the interface.** Every top-level page reads: heading → state/alerts →
   snapshot → controls → primary content → secondary details.
3. **Calm density.** Plenty of white space, one accent colour, consistent spacing, restrained
   borders and soft elevation. Nothing should compete with the content.
4. **Familiar affordances, carefully finished.** Rounded cards, pills, an app sidebar, a compact
   bottom player and a mobile tab bar are used because they are understandable, not because they
   are novel.
5. **State is honest.** Loading has skeletons, empty states explain what will appear and how to
   start, failures say what happened and what to do next. Numbers come from the API.
6. **Motion is short.** 150–600 ms fades, lifts and image zooms; a small equaliser and a progress
   line while music plays. `prefers-reduced-motion` disables every loop.
7. **Accessible by construction.** Semantic HTML, one `h1` per screen, visible focus,
   `aria-current` on navigation, a skip link and AA contrast in both themes.

## Colour

Source of truth: `web/src/routes/layout.css` (custom properties mapped to Tailwind through
`@theme inline`). Dark (`data-theme="dark"`) is the default; light is a full companion theme that the reader can choose.

| Role | Light | Dark |
| --- | --- | --- |
| `--canvas` | `#f6f6f7` | `#0d0d10` |
| `--surface` | `#ffffff` | `#161619` |
| `--surface-raised` | `#f0f0f2` | `#1f1f24` |
| `--line` / `--line-strong` | `#e7e7ea` / `#d6d6db` | `#2a2a30` / `#3b3b43` |
| `--ink` | `#18181b` | `#f4f4f5` |
| `--muted` | `#5f5f67` | `#a1a1aa` |
| `--faint` | `#9b9ba3` | `#74747d` |
| `--accent` | `#4f46e5` | `#818cf8` |
| `--accent-strong` | `#4338ca` | `#a5b4fc` |
| `--accent-ink` | `#ffffff` | `#101018` |
| `--success` / `--mint` | `#16a34a` | `#34d399` |
| `--danger` / `--warning` | `#dc2626` / `#d97706` | `#f87171` / `#fbbf24` |

- Indigo is the single interactive accent: primary buttons, links, selected navigation, focus,
  active tab, progress and equaliser. Status colours are reserved for status.
- Surfaces are opaque white/dark cards with a 1 px hairline border and a very soft shadow. There
  are no glows, blurred gradient blobs, hard offset shadows, scanlines, grid paper or film grain.
- A single, barely visible radial wash of the accent sits behind the content (`.app-bg::before`)
  so the neutral canvas is not completely flat. It is decoration only.
- The theme toggle stores the choice in `localStorage` (`audiofonyx.theme`) and applies
  `<html data-theme="light|dark">` before first paint.

## Typography

- **UI and display: Geist Variable.** One family throughout, using weight and scale for hierarchy:
  650–680 for page titles (tight tracking, -0.03em), 600 for card titles and buttons, 400–500 for
  body and metadata.
- **Technical labels: Geist Mono Variable.** 10–11 px, uppercase, modest tracking, used for small
  kickers, counters, durations and status chips.
- Fonts are self-hosted through `@fontsource-variable/*`; no external font request is made.

## Shape and depth

- Radius scale: cards/panels 1 rem, large cards 1.5 rem, controls/inputs 0.75 rem, pills fully
  rounded, avatars circular.
- Borders are 1 px `--line`; hover borders use `--line-strong`. Primary buttons and selected
  navigation use the accent tint.
- Cards lift by 1–2 px on hover and grow a soft, short shadow; album/catalog cover art zooms 4%
  over ~600 ms.
- Inputs are filled with `--canvas`, have a hairline border and a clean accent focus border.

## Shell and navigation

- **Desktop (≥1024 px):** a fixed 240 px sidebar with the brand, two labelled groups
  («Escuchar»: Inicio, Descubrir, Buscar, Biblioteca, Colección; «Gestionar»: Descargas,
  Podcasts), a «Sistema» group with Ajustes and Herramientas and a compact server card. The active
  item uses a soft indigo background, indigo text/icon and a 3 px accent indicator on the left.
- **Topbar:** sticky within the content column; the current page title on the left, a compact
  global search pill (`⌘K`) in the centre, server version, a round Ajustes button and theme toggle
  on the right. On mobile the brand mark replaces the page title and search fills the row.
- **Mobile (<1024 px):** no sidebar; the same topbar, plus a bottom tab bar with Inicio, Descubrir,
  Buscar, Biblioteca, Colección and «Más». «Más» opens a small bottom sheet with Descargas,
  Podcasts, Ajustes and Herramientas.
- **Player dock:** fixed at the bottom, offset to the right of the sidebar on desktop; above the
  mobile tab bar on narrow screens. The main content has bottom padding so nothing is covered.

## Page hierarchy

Every page starts with one large title and, at the right edge, the actions of the page. Inicio,
Biblioteca, Mi cuenta and Administración del servidor are built from the `ui-*` classes of
`web/src/routes/ui.css`: a sheet, grids of panels, square tabs, buttons, figures, meters and empty
states. There are no round pills and no rows of buttons to swipe. The search page
still uses `PageHeader` (`web/src/lib/components/PageHeader.svelte`).

Order inside a page:

1. Identity and purpose — kicker, title, one-line description.
2. State and alerts — errors/notices directly after the header.
3. Snapshot — a compact stat strip or summary with real values only.
4. Controls — search, source tabs, filters or creation form grouped together.
5. Primary content — albums, tracks, queue or list.
6. Secondary details and help — onboarding steps, guides, folders, remote-access notes.

Page notes:

- **Inicio:** what you were playing, with what you left unfinished and what sounds on another device
  beside it; then songs heard lately, albums added lately, new episodes and your playlists. A server
  without music shows one sheet with the two ways to begin. A part that fails says so and never
  claims to be empty.
- **Mi cuenta / Administración del servidor:** `SettingsFrame` gives both the same title, tabs,
  errors and notices. A page with one thing to say opens with a `HeroCard`, and what it holds goes in a
  grid of cards of the same height, never in bare rows. The last card of a list you can add to is the
  one that adds. On a phone the tabs are a grid and the cards go one under another.
- **Descubrir:** section rails for top tracks, albums and artists.
- **Buscar:** header contains the search box and source pills; results group by artists, albums and
  tracks; the empty state is a dashed panel with three hints.
- **Biblioteca:** the title tells the last scan and has its button. One sheet fills the window with its
  own scroll: tabs (Artistas, Álbumes, Canciones), local filter, order and filters on top, then album
  covers, artist covers or a table of songs with their covers.
- **Colección:** tab pills with counts; the «Nueva playlist» header button opens a modal. The playlist
  list comes first, then the detail panel with its «Añadir pistas» modal; Favoritos and Historial follow.
- **Descargas:** the song under way (steps, speed, time left, source, format, match) takes two thirds of the width and its
  album the other third; without an album the song takes it all. Below, one panel with its own scroll
  lists the albums, with view tabs and a filter; each one opens to its songs, with cancel, retry,
  remove and the decision detail. The bin of an album removes its finished songs from the history, never the music. A figure the server does not know yet is a dash, never a guess. The line of an album has a piece for each song: accent when it is
  in the library, danger when it failed or was cancelled, outline while it waits. Above 40 songs it
  has one piece for each state. When the live connection is lost the header says «Sin conexión», keeps trying by itself and offers «Reconectar». It also has a «Nueva descarga» button that opens
  the shared new-request modal.
- **Podcasts:** two thirds of the width show one episode and the other third its show. The episode
  is the one picked in the list; before any pick it is the one sounding, else the unfinished one heard
  last, else the newest in the library. Below, one panel with its own scroll lists the shows, each one
  opening to its episodes, with view tabs and a filter. A click on an episode only shows it above; a
  double click or its play button plays it, and the other button of a row downloads or retries. The
  auto-download switch, refresh, website and bin live inside each open show. A show line follows the
  album line of Descargas. The «Añadir podcast» header button opens a modal with RSS URL and directory
  search.
- **Carpetas:** a card for each folder, under Música or Pódcasts, with its songs, its size and its share
  of the music, and whether downloads are saved there. The one that saves them is lit. «Escanear» is in
  the header.
- **OpenSubsonic:** a hero with the address for a client, to copy; then how to connect in three steps and
  the shared credentials, which open in a modal.
- **Mi perfil:** a hero with the photo over a wall of your covers and four figures that open their page,
  then your last favourites.
- **Seguridad:** a hero that says how well protected the account is, in three levels, and a card for the
  password, the two-step verification and the passkeys. Each one opens in a modal.
- **Sesiones, Tokens:** a card for each one with a bar of the time it has left, amber when it is about to
  expire. This browser goes first and is lit.
- **Apariencia:** a drawing of each theme, big colour swatches and the language.
- **Usuarios:** a card for each person with their photo, or their initial over their own colour.
- **Copias:** a hero with the last copy, the next one, the room for the 20 that are kept and how often
  they are made, saved when it changes; then what fills the disk, the copies and maintenance.
- **Herramientas:** a hero that says whether downloads can work and which tools fail; then the tools as
  the steps of a download, each with its version and the one action it needs. All the versions, the pin
  and installing another one open in a modal.
- **Servidor:** the update as a hero with a button for each kind of change, three live charts and what
  the server holds, folder by folder.
- **Descubrir:** songs and albums show two rows and artists one, each with how many are shown and a
  «Ver todos» that opens the rest in place. With a pointer, a song shows its download button and an album the small one in the
  corner of its cover only while the card is pointed at or focused; on touch both are always there.
  Downloading an album asks for the songs that are neither in the library nor already asked for.
- **Peticiones:** two thirds of the width show one request with approve and reject, and the other
  third who asked for it. Before any pick it is the pending request that has waited longest. Below,
  one panel lists them with view tabs and a filter; an approved one tells where its download stands
  and can be retried. Whoever asks without administering sees the same panel with only their own,
  no cards and no review buttons. A cover or a length the server does not have is an icon or a dash.
- **Detalle de álbum/artista:** breadcrumb, cover/meta hero with actions, then track list or
  discography. **Login:** centered brand + clean card with the access form.

## Creation flows

All creation actions use the shared `Modal` (`web/src/lib/components/Modal.svelte`): centered
dialog, title and one-line description, scrollable body, footer actions and a close button. It
portals to `<body>` so the backdrop covers the whole viewport, blocks background scroll, moves
focus to the first field, traps Tab inside the dialog, closes on Escape and restores focus to the
trigger. The page keeps only a clear trigger, never the creation form itself:

- **Administración → Carpetas:** «Añadir carpeta» opens path + Música/Podcasts chooser.
- **Colección → Playlists:** «Nueva playlist» opens name/description; «Añadir pistas» opens the
  library search and add list.
- **Podcasts:** «Añadir podcast» opens RSS URL + directory search.
- **Mi cuenta / Usuarios:** «Crear token» opens the name field and then reveals the one-time token in the same
  modal; «Añadir usuario» opens username, password and role.
- **Descargas / Mis peticiones:** «Nueva descarga» or «Solicitar música» opens the shared request
  modal with the «Por enlace» / «Por búsqueda» switch.

Inline forms remain only for filters and search. Errors belong
inside the modal; the surrounding page is dimmed behind it.

## Components

- **`SideNav`** — branded sidebar, grouped navigation, server card; active state with accent tint
  and left bar.
- **`MobileNav`** — bottom tab bar plus «Más» sheet.
- **`SettingsFrame`** — title, tabs, error and notice of Mi cuenta and Administración del servidor.
- **`HeroCard`** — the card that opens a page: a mark with its glow, a title, a state with its dot, one
  or two actions at the right edge, sound bars behind and an optional foot. Its tone is `ok`, `new`,
  `busy`, `warn` or `rest`.
- **`TrackCard`** — a cover that plays the song, with its name and its artist.
- **`PersonAvatar`** — the photo of a person, or their initial over a colour that comes from the name.
- **`AlbumCard`** — a card with a square cover, the title and the artist, each on one line. The play
  button is in the corner of the cover and the menu appears on hover; on touch, a queue button takes
  its place.
- **`CatalogAlbumCard` / `MBReleaseGroupCard` / `CatalogArtistCard`** — same calm grammar, no hard
  borders or black stamps.
- **`TrackList`** — roomy rows with mono ordinals, an accent equaliser on the current track, a 3 px
  hover/active left marker, subtle row hover wash and a per-row action menu.
- **`PlayerBar`** — floating rounded panel: 3 px progress track, cover with an accent outline while
  playing, title/artist, circular transport (play is a solid ink circle with accent on hover),
  shuffle/repeat, volume, lyrics/queue buttons. Queue and lyrics open as rounded panels above the
  bar and are mutually exclusive. Queue supports jump, reorder, remove and clear; lyrics keep
  synced + plain modes.
- **`ConfirmHost`**, dialogs and action menus use the same rounded, hairline-bordered, softly
  shadowed surfaces.

## Motion

- `.page-enter`: 350 ms fade + 8 px lift.
- Home sections stagger with `.reveal` (`--delay` 60–160 ms).
- Card hover: 1–2 px lift, soft shadow growth, cover zoom 4% (600 ms).
- Track rows, nav items, buttons: 150 ms color/background transitions.
- Player: progress width transitions; tiny equaliser loops while music is playing.
- `prefers-reduced-motion: reduce` collapses all transitions and stops the equaliser.

## Copy

- Twenty languages, short sentences that sound natural in each one. Spanish uses the informal second person («tu música», «pega un enlace»). Avoid wording that assumes the gender of the reader.
- Arabic, Persian and Urdu read from right to left. Use logical classes (`ms-`, `pe-`, `start-`, `text-start`), give names that come from the library `dir="auto"`, and leave player controls from left to right.
- Concrete nouns: pista, álbum, cola, biblioteca, herramienta.
- Empty states explain what will appear and how to start. Errors say what to do next.
- Never show pretend counts, fake status or invented history.

## Do not

- Use neon-on-black, glassmorphism, gradient blobs, oversized editorial posters, hard offset
  shadows, squared brutalist controls, album spines/shelves, tuner dials, vinyl art or marquee
  tickers.
- Add a colour per screen, gradient washes as primary surfaces or multiple competing accents.
- Hide loading or failure behind a spinner with no text.
- Add a navigation item before its page exists; placeholders are explicit about being milestones.
- Give a page more than one `h1`, hide the skip link, or remove visible focus.
