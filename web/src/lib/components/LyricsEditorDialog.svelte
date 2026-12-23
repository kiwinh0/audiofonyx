<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import { LoaderCircle, Search, X } from '@lucide/svelte';
	import {
		getTrackLyrics,
		resetTrackLyrics,
		saveTrackLyrics,
		searchTrackLyrics,
		type LyricsCandidate,
		type Track,
		type TrackLyrics
	} from '#lib/api/client.js';
	import { lyricsRevision } from '#lib/lyrics-revision.svelte.js';

	let { track, onClose }: { track: Track; onClose: () => void } = $props();

	let loading = $state(true);
	let lyrics = $state<TrackLyrics | null>(null);
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);
	let candidates = $state<LyricsCandidate[] | null>(null);
	let searching = $state(false);
	let editing = $state(false);
	let draft = $state('');
	let saving = $state(false);

	onMount(() => {
		void load();
	});

	function onWindowKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') onClose();
	}

	async function load() {
		loading = true;
		error = null;
		try {
			lyrics = await getTrackLyrics(track.id);
		} catch {
			error = tr('lyricsEditorDialog.load');
		} finally {
			loading = false;
		}
	}

	async function searchAlternatives() {
		searching = true;
		error = null;
		notice = null;
		editing = false;
		try {
			const result = await searchTrackLyrics(track.id);
			candidates = result.candidates;
			if (result.candidates.length === 0) {
				notice = tr('lyricsEditorDialog.noneFound');
			}
		} catch {
			error = tr('lyricsEditorDialog.searchError');
		} finally {
			searching = false;
		}
	}

	async function useCandidate(candidate: LyricsCandidate) {
		saving = true;
		error = null;
		notice = null;
		try {
			lyrics = await saveTrackLyrics(track.id, {
				plain_lyrics: candidate.plain_lyrics ?? '',
				synced_lyrics: candidate.synced_lyrics ?? '',
				source: `lrclib:${candidate.id}`
			});
			candidates = null;
			lyricsRevision.bump();
			notice = tr('lyricsEditorDialog.saved');
		} catch {
			error = tr('lyricsEditorDialog.saveChoiceError');
		} finally {
			saving = false;
		}
	}

	function startEditing() {
		editing = true;
		candidates = null;
		error = null;
		notice = null;
		draft = lyrics?.plain_lyrics ?? '';
	}

	async function saveOwn() {
		if (!draft.trim()) {
			error = tr('lyricsEditorDialog.missing');
			return;
		}
		saving = true;
		error = null;
		notice = null;
		try {
			lyrics = await saveTrackLyrics(track.id, {
				plain_lyrics: draft,
				synced_lyrics: '',
				source: 'manual'
			});
			editing = false;
			lyricsRevision.bump();
			notice = tr('lyricsEditorDialog.saved');
		} catch {
			error = tr('lyricsEditorDialog.saveError');
		} finally {
			saving = false;
		}
	}

	async function useAutomatic() {
		saving = true;
		error = null;
		notice = null;
		try {
			await resetTrackLyrics(track.id);
			lyrics = await getTrackLyrics(track.id);
			lyricsRevision.bump();
			notice = tr('lyricsEditorDialog.restored');
		} catch {
			error = tr('lyricsEditorDialog.restoreError');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:window onkeydown={onWindowKeydown} />

<div
	class="fixed inset-0 z-50 grid place-items-center bg-ink/40 p-4"
	role="dialog"
	aria-modal="true"
	aria-label={tr('lyricsEditorDialog.edit')}
>
	<div
		class="flex max-h-[86vh] w-full max-w-2xl flex-col rounded-2xl border border-line bg-surface shadow-[0_24px_60px_-24px_var(--shadow)]"
	>
		<div class="flex items-start justify-between gap-3 border-b border-line p-5">
			<div class="min-w-0">
				<p class="font-mono text-[10px] tracking-[0.18em] text-faint uppercase">
					{tr('shared.lyrics')}
				</p>
				<h2 class="mt-1 truncate font-display text-xl font-medium tracking-[-0.02em] text-ink">
					{track.title}
				</h2>
				<p class="mt-0.5 truncate text-xs text-muted">{track.artist}</p>
			</div>
			<button
				type="button"
				onclick={onClose}
				aria-label={tr('lyricsEditorDialog.close')}
				class="grid size-8 shrink-0 place-items-center rounded-full text-faint transition hover:bg-surface-raised hover:text-ink"
			>
				<X size={16} />
			</button>
		</div>

		<div class="min-h-0 flex-1 overflow-y-auto p-5">
			{#if loading}
				<p class="flex items-center gap-2 text-sm text-muted">
					<LoaderCircle class="animate-spin" size={14} />
					{tr('shared.loadingLyrics')}
				</p>
			{:else}
				<div class="flex flex-wrap items-center gap-2">
					<button
						type="button"
						disabled={searching || saving}
						onclick={() => void searchAlternatives()}
						class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:border-accent/40 hover:text-ink disabled:opacity-40"
					>
						{#if searching}
							<LoaderCircle class="animate-spin" size={12} />
						{:else}
							<Search size={12} />
						{/if}
						{tr('lyricsEditorDialog.find')}
					</button>
					<button
						type="button"
						disabled={saving}
						onclick={startEditing}
						class="rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:border-accent/40 hover:text-ink disabled:opacity-40"
					>
						{tr('lyricsEditorDialog.write')}
					</button>
					{#if lyrics?.custom}
						<span class="rounded-full border border-mint/30 px-2 py-0.5 text-[10px] text-mint">
							{tr('lyricsEditorDialog.custom')}
						</span>
						<button
							type="button"
							disabled={saving}
							onclick={() => void useAutomatic()}
							class="text-xs text-muted underline underline-offset-4 transition hover:text-ink disabled:opacity-40"
						>
							{tr('lyricsEditorDialog.automatic')}
						</button>
					{/if}
				</div>

				{#if error}
					<p class="mt-3 text-sm text-danger">{error}</p>
				{/if}
				{#if notice}
					<p class="mt-3 text-sm text-mint">{notice}</p>
				{/if}

				{#if editing}
					<textarea
						bind:value={draft}
						rows="10"
						placeholder={tr('lyricsEditorDialog.placeholder')}
						class="mt-3 w-full rounded-xl border border-line bg-canvas p-3 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
					></textarea>
					<div class="mt-2 flex gap-2">
						<button
							type="button"
							disabled={saving}
							onclick={() => void saveOwn()}
							class="rounded-full bg-accent px-4 py-2 text-xs font-semibold text-accent-ink disabled:opacity-40"
						>
							{tr('lyricsEditorDialog.save')}
						</button>
						<button
							type="button"
							onclick={() => (editing = false)}
							class="rounded-full border border-line px-4 py-2 text-xs text-muted"
						>
							{tr('lyricsEditorDialog.cancel')}
						</button>
					</div>
				{:else if candidates && candidates.length > 0}
					<ul class="mt-3 space-y-2">
						{#each candidates as candidate (candidate.id)}
							<li class="rounded-xl border border-line bg-canvas/40 p-3 text-xs">
								<div class="flex items-start justify-between gap-2">
									<div class="min-w-0">
										<p class="truncate font-medium text-ink">{candidate.track_name}</p>
										<p class="truncate text-faint">
											{candidate.artist_name}{candidate.album_name
												? ` · ${candidate.album_name}`
												: ''} · {Math.round(candidate.duration)}s
										</p>
									</div>
									<button
										type="button"
										disabled={saving}
										onclick={() => void useCandidate(candidate)}
										class="shrink-0 rounded-full border border-line px-3 py-1.5 text-xs text-ink transition hover:border-accent/40 disabled:opacity-40"
									>
										{tr('lyricsEditorDialog.choose')}
									</button>
								</div>
								<p class="mt-1 line-clamp-2 text-muted">
									{(candidate.plain_lyrics || '').slice(0, 140)}
								</p>
							</li>
						{/each}
					</ul>
				{:else if lyrics?.plain_lyrics}
					<p class="mt-3 text-sm leading-relaxed whitespace-pre-line text-ink">
						{lyrics.plain_lyrics}
					</p>
				{:else}
					<p class="mt-3 text-sm text-muted">
						{tr('shared.noLyrics')}
					</p>
				{/if}
			{/if}
		</div>
	</div>
</div>
