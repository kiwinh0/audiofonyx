<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { untrack } from 'svelte';
	import { LoaderCircle } from '@lucide/svelte';
	import Modal from '#lib/components/Modal.svelte';
	import { updateTrackMetadata, type Track } from '#lib/api/client.js';

	let {
		track,
		onClose,
		onSaved
	}: { track: Track; onClose: () => void; onSaved?: (track: Track) => void } = $props();

	const formId = $props.id();
	let title = $state(untrack(() => track.title));
	let artist = $state(untrack(() => track.artist));
	let album = $state(untrack(() => track.album));
	let year = $state(untrack(() => track.year));
	let genre = $state(untrack(() => track.genre));
	let trackNumber = $state(untrack(() => track.track_number));
	let discNumber = $state(untrack(() => track.disc_number));
	let saving = $state(false);
	let error = $state<string | null>(null);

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

<Modal title={tr('trackEditDialog.edit')} onclose={onClose}>
	{#snippet footer()}
		<button
			type="button"
			onclick={onClose}
			class="rounded-full border border-line px-4 py-2 text-xs text-muted transition hover:text-ink"
		>
			{tr('trackEditDialog.cancel')}
		</button>
		<button
			type="submit"
			form={formId}
			disabled={saving}
			class="inline-flex items-center gap-2 rounded-full bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong disabled:opacity-40"
		>
			{#if saving}
				<LoaderCircle class="animate-spin" size={13} />
			{/if}
			{tr('trackEditDialog.save')}
		</button>
	{/snippet}
	<form
		id={formId}
		onsubmit={(event) => {
			event.preventDefault();
			void save();
		}}
	>
		<div class="grid gap-3 sm:grid-cols-2">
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
			<p
				class="mt-3 rounded-xl border border-danger/30 bg-danger/5 px-3 py-2 text-sm text-danger"
				role="alert"
			>
				{error}
			</p>
		{/if}
	</form>
</Modal>
