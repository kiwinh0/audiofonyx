// A tiny shared revision counter: the lyrics editor bumps it after saving so
// the PlayerBar reloads the lyric of the current track if the panel is open.

class LyricsRevision {
	value = $state(0);

	bump() {
		this.value += 1;
	}
}

export const lyricsRevision = new LyricsRevision();
