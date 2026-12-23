<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import { ListMusic, LoaderCircle, Plus, X } from '@lucide/svelte';
	import {
		addPlaylistTracks,
		createPlaylist,
		getPlaylists,
		type Playlist
	} from '#lib/api/client.js';

	let { trackIds, onClose }: { trackIds: string[]; onClose: () => void } = $props();

	let playlists = $state<Playlist[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let busy = $state<string | null>(null);
	let newName = $state('');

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
			playlists = (await getPlaylists()).playlists;
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('playlistPickerDialog.loadError');
		} finally {
			loading = false;
		}
	}

	async function addTo(id: string) {
		busy = id;
		error = null;
		try {
			await addPlaylistTracks(id, trackIds);
			onClose();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('playlistPickerDialog.addError');
		} finally {
			busy = null;
		}
	}

	async function createAndAdd() {
		error = null;
		const name = newName.trim();
		if (!name) {
			error = tr('playlistPickerDialog.nameMissing');
			return;
		}
		busy = 'new';
		try {
			await createPlaylist(name, '', trackIds);
			onClose();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('playlistPickerDialog.createError');
		} finally {
			busy = null;
		}
	}
</script>

<svelte:window onkeydown={onWindowKeydown} />

<div
	class="fixed inset-0 z-50 grid place-items-center bg-ink/40 p-4"
	role="dialog"
	aria-modal="true"
	aria-label={tr('playlistPickerDialog.add')}
>
	<div
		class="w-full max-w-md rounded-2xl border border-line bg-surface p-5 shadow-[0_24px_60px_-24px_var(--shadow)]"
	>
		<div class="flex items-center justify-between gap-3">
			<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
				{tr('playlistPickerDialog.add')}
			</h2>
			<button
				type="button"
				onclick={onClose}
				aria-label={tr('playlistPickerDialog.close')}
				class="grid size-8 place-items-center rounded-full text-faint transition hover:bg-surface-raised hover:text-ink"
			>
				<X size={16} />
			</button>
		</div>

		{#if loading}
			<p class="mt-4 flex items-center gap-2 text-sm text-muted">
				<LoaderCircle class="animate-spin" size={14} />
				{tr('shared.loadingPlaylists')}
			</p>
		{:else if playlists.length === 0}
			<p class="mt-4 text-sm text-muted">
				{tr('playlistPickerDialog.empty')}
			</p>
		{:else}
			<ul class="mt-4 max-h-60 space-y-1 overflow-y-auto">
				{#each playlists as playlist (playlist.id)}
					<li>
						<button
							type="button"
							disabled={busy !== null}
							onclick={() => void addTo(playlist.id)}
							class="flex w-full items-center gap-3 rounded-xl border border-line px-3 py-2 text-left text-sm text-ink transition hover:border-accent/40 hover:bg-surface-raised disabled:opacity-40"
						>
							<ListMusic size={15} class="shrink-0 text-accent" />
							<span class="min-w-0 flex-1 truncate">{playlist.name}</span>
							<span class="shrink-0 text-xs text-faint">{playlist.track_count}</span>
						</button>
					</li>
				{/each}
			</ul>
		{/if}

		<form
			class="mt-4 flex gap-2 border-t border-line pt-4"
			onsubmit={(event) => {
				event.preventDefault();
				void createAndAdd();
			}}
		>
			<input
				bind:value={newName}
				placeholder={tr('playlistPickerDialog.new')}
				class="h-9 min-w-0 flex-1 rounded-full border border-line bg-canvas px-3 text-sm text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
			/>
			<button
				type="submit"
				disabled={busy !== null}
				class="inline-flex h-9 shrink-0 items-center gap-1.5 rounded-full border border-line px-3 text-xs text-ink transition hover:border-accent/40 disabled:opacity-40"
			>
				<Plus size={14} />
				{tr('shared.create')}
			</button>
		</form>

		{#if error}
			<p class="mt-3 text-sm text-danger">{error}</p>
		{/if}
	</div>
</div>
