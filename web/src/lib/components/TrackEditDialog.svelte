<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { untrack } from 'svelte';
	import { LoaderCircle, X } from '@lucide/svelte';
	import { updateTrackMetadata, type Track } from '#lib/api/client.js';

	let {
		track,
		onClose,
		onSaved
	}: { track: Track; onClose: () => void; onSaved?: (track: Track) => void } = $props();

	let title = $state(untrack(() => track.title));
	let artist = $state(untrack(() => track.artist));
	let album = $state(untrack(() => track.album));
	let year = $state(untrack(() => track.year));
	let genre = $state(untrack(() => track.genre));
	let trackNumber = $state(untrack(() => track.track_number));
	let discNumber = $state(untrack(() => track.disc_number));
	let saving = $state(false);
	let error = $state<string | null>(null);

	function onWindowKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') onClose();
	}

	async function save() {
		error = null;
		if (!title.trim()) {
			error = tr('trackEditDialog.missing');
			return;
		}
		saving = true;
		try {
			const updated = await updateTrackMetadata(track.id, {
				title: title.trim(),
				artist: artist.trim(),
				album: album.trim(),
				year: year.trim(),
				genre: genre.trim(),
				track_number: Number(trackNumber) || 0,
				disc_number: Number(discNumber) || 0
			});
			onSaved?.(updated);
			onClose();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('trackEditDialog.saveError');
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
	aria-label={tr('trackEditDialog.edit')}
>
	<form
		class="w-full max-w-lg rounded-2xl border border-line bg-surface p-5 shadow-[0_24px_60px_-24px_var(--shadow)] sm:p-6"
		onsubmit={(event) => {
			event.preventDefault();
			void save();
		}}
	>
		<div class="flex items-center justify-between gap-3">
			<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
				{tr('trackEditDialog.edit')}
			</h2>
			<button
				type="button"
				onclick={onClose}
				aria-label={tr('trackEditDialog.close')}
				class="grid size-8 place-items-center rounded-full text-faint transition hover:bg-surface-raised hover:text-ink"
			>
				<X size={16} />
			</button>
		</div>

		<div class="mt-4 grid gap-3 sm:grid-cols-2">
			<label class="block text-xs text-muted sm:col-span-2">
				<span>{tr('trackEditDialog.title')}</span>
				<input
					bind:value={title}
					class="mt-1 h-10 w-full rounded-xl border border-line bg-canvas px-3 text-sm text-ink focus:border-accent/50 focus:outline-none"
				/>
			</label>
			<label class="block text-xs text-muted">
				<span>{tr('trackEditDialog.artist')}</span>
				<input
					bind:value={artist}
					class="mt-1 h-10 w-full rounded-xl border border-line bg-canvas px-3 text-sm text-ink focus:border-accent/50 focus:outline-none"
				/>
			</label>
			<label class="block text-xs text-muted">
				<span>{tr('trackEditDialog.album')}</span>
				<input
					bind:value={album}
					class="mt-1 h-10 w-full rounded-xl border border-line bg-canvas px-3 text-sm text-ink focus:border-accent/50 focus:outline-none"
				/>
			</label>
			<label class="block text-xs text-muted">
				<span>{tr('trackEditDialog.year')}</span>
				<input
					bind:value={year}
					class="mt-1 h-10 w-full rounded-xl border border-line bg-canvas px-3 text-sm text-ink focus:border-accent/50 focus:outline-none"
				/>
			</label>
			<label class="block text-xs text-muted">
				<span>{tr('trackEditDialog.genre')}</span>
				<input
					bind:value={genre}
					class="mt-1 h-10 w-full rounded-xl border border-line bg-canvas px-3 text-sm text-ink focus:border-accent/50 focus:outline-none"
				/>
			</label>
			<label class="block text-xs text-muted">
				<span>{tr('shared.trackNumber')}</span>
				<input
					type="number"
					min="0"
					bind:value={trackNumber}
					class="mt-1 h-10 w-full rounded-xl border border-line bg-canvas px-3 text-sm text-ink focus:border-accent/50 focus:outline-none"
				/>
			</label>
			<label class="block text-xs text-muted">
				<span>{tr('shared.discNumber')}</span>
				<input
					type="number"
					min="0"
					bind:value={discNumber}
					class="mt-1 h-10 w-full rounded-xl border border-line bg-canvas px-3 text-sm text-ink focus:border-accent/50 focus:outline-none"
				/>
			</label>
		</div>

		<p class="mt-3 text-xs text-faint">
			{tr('trackEditDialog.help')}
		</p>
		{#if error}
			<p class="mt-3 rounded-xl border border-danger/30 bg-danger/5 px-3 py-2 text-sm text-danger">
				{error}
			</p>
		{/if}

		<div class="mt-5 flex justify-end gap-2">
			<button
				type="button"
				onclick={onClose}
				class="rounded-full border border-line px-4 py-2 text-xs text-muted transition hover:text-ink"
			>
				{tr('trackEditDialog.cancel')}
			</button>
			<button
				type="submit"
				disabled={saving}
				class="inline-flex items-center gap-2 rounded-full bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong disabled:opacity-40"
			>
				{#if saving}
					<LoaderCircle class="animate-spin" size={13} />
				{/if}
				{tr('trackEditDialog.save')}
			</button>
		</div>
	</form>
</div>
