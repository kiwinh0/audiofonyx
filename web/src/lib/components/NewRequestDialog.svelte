<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { useAcquisitionAccess } from '#lib/acquisition-access.js';
	const access = useAcquisitionAccess();
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { LoaderCircle, Plus } from '@lucide/svelte';
	import Modal from '#lib/components/Modal.svelte';
	import { type WantedInput } from '#lib/api/client.js';

	let {
		onClose,
		onCreated,
		compact = false
	}: {
		onClose: () => void;
		onCreated?: () => void | Promise<void>;
		compact?: boolean;
	} = $props();

	let mode = $state<'url' | 'search'>('url');
	let url = $state('');
	let title = $state('');
	let artist = $state('');
	let album = $state('');
	let durationSeconds = $state('');
	let submitting = $state(false);
	let error = $state<string | null>(null);

	function close() {
		if (!submitting) onClose();
	}

	function switchMode(next: 'url' | 'search') {
		mode = next;
		error = null;
	}

	async function submit() {
		error = null;
		let input: WantedInput;
		if (mode === 'url') {
			const value = url.trim();
			if (!value) {
				error = tr('downloads.paste_a_youtube_or_youtube_music_link_to_continue');
				return;
			}
			input = { source_url: value };
		} else {
			if (!title.trim()) {
				error = tr('downloads.enter_at_least_the_track_title');
				return;
			}
			const seconds = Number(durationSeconds);
			input = {
				title: title.trim(),
				artist: artist.trim(),
				album: album.trim(),
				duration_ms: Number.isFinite(seconds) && seconds > 0 ? Math.round(seconds * 1000) : 0
			};
		}
		submitting = true;
		try {
			await access.submit(input);
			if (onCreated) await onCreated();
			else await goto(resolve('/downloads'));
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('downloads.could_not_create_the_request');
		} finally {
			submitting = false;
		}
	}
</script>

<Modal
	title={access.admin ? tr('downloads.new_download') : tr('downloads.request_music')}
	description={compact
		? tr('downloads.paste_a_link_or_tell_us_which_track_you_want')
		: tr('downloads.paste_a_link_or_describe_the_track_check_its_status_in_downloads')}
	size="lg"
	onclose={close}
>
	{#snippet footer()}
		<button
			type="button"
			onclick={close}
			disabled={submitting}
			class={[
				compact ? 'rounded-lg' : 'rounded-full',
				'border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink disabled:opacity-40'
			]}
		>
			{tr('downloads.cancel')}
		</button>
		<button
			type="submit"
			form="new-request-form"
			disabled={submitting}
			class={[
				compact ? 'rounded-lg' : 'rounded-full',
				'inline-flex items-center gap-2 bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong disabled:opacity-40'
			]}
		>
			{#if submitting}
				<LoaderCircle class="animate-spin" size={14} />
			{:else}
				<Plus size={14} strokeWidth={2.5} />
			{/if}
			{access.admin ? tr('downloads.queue_download') : tr('downloads.send_request')}
		</button>
	{/snippet}

	<div
		class={compact
			? 'inline-flex rounded-xl border border-line bg-canvas p-1'
			: 'inline-flex rounded-full border border-line bg-canvas p-1'}
		role="group"
		aria-label={tr('downloads.request_type')}
	>
		<button
			type="button"
			aria-pressed={mode === 'url'}
			onclick={() => switchMode('url')}
			class={[
				'min-h-9 px-4 py-2 text-xs font-medium transition focus-visible:outline-2 focus-visible:outline-accent',
				compact ? 'rounded-lg' : 'rounded-full',
				mode === 'url' ? 'bg-accent text-accent-ink' : 'text-muted hover:text-ink'
			]}
		>
			{tr('request.byLink')}
		</button>
		<button
			type="button"
			aria-pressed={mode === 'search'}
			onclick={() => switchMode('search')}
			class={[
				'min-h-9 px-4 py-2 text-xs font-medium transition focus-visible:outline-2 focus-visible:outline-accent',
				compact ? 'rounded-lg' : 'rounded-full',
				mode === 'search' ? 'bg-accent text-accent-ink' : 'text-muted hover:text-ink'
			]}
		>
			{tr('request.bySearch')}
		</button>
	</div>

	<form
		id="new-request-form"
		class="mt-5"
		onsubmit={(event) => {
			event.preventDefault();
			void submit();
		}}
	>
		{#if mode === 'url'}
			<div>
				<label for="wishlist-url" class="text-xs font-medium text-muted">
					{tr('downloads.track_link')}
				</label>
				<input
					id="wishlist-url"
					data-autofocus
					bind:value={url}
					type="url"
					placeholder="https://music.youtube.com/watch?v=…"
					autocomplete="off"
					class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink transition placeholder:text-faint focus:border-accent/50 focus:outline-none"
				/>
				<p class="mt-2 text-xs leading-relaxed text-muted">
					{tr('request.urlHelp')}
				</p>
			</div>
		{:else}
			<div class="grid gap-4 sm:grid-cols-2">
				<div class="sm:col-span-2">
					<label for="wishlist-title" class="text-xs font-medium text-muted">
						{tr('request.trackTitle')}
					</label>
					<input
						id="wishlist-title"
						bind:value={title}
						placeholder="Bohemian Rhapsody"
						autocomplete="off"
						class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink transition placeholder:text-faint focus:border-accent/50 focus:outline-none"
					/>
				</div>
				<div>
					<label for="wishlist-artist" class="text-xs font-medium text-muted">
						{tr('downloads.artist')}
					</label>
					<input
						id="wishlist-artist"
						bind:value={artist}
						placeholder="Queen"
						autocomplete="off"
						class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink transition placeholder:text-faint focus:border-accent/50 focus:outline-none"
					/>
				</div>
				<div>
					<label for="wishlist-album" class="text-xs font-medium text-muted">
						{tr('downloads.album')}
						<span class="font-normal text-faint">({tr('request.optional')})</span>
					</label>
					<input
						id="wishlist-album"
						bind:value={album}
						placeholder="A Night at the Opera"
						autocomplete="off"
						class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink transition placeholder:text-faint focus:border-accent/50 focus:outline-none"
					/>
				</div>
				<div>
					<label for="wishlist-duration" class="text-xs font-medium text-muted">
						{tr('request.durationSeconds')}
						<span class="font-normal text-faint">({tr('request.optional')})</span>
					</label>
					<input
						id="wishlist-duration"
						bind:value={durationSeconds}
						type="number"
						min="0"
						step="1"
						placeholder="354"
						class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 text-sm text-ink transition placeholder:text-faint focus:border-accent/50 focus:outline-none"
					/>
				</div>
			</div>
			<p class="mt-2 text-xs leading-relaxed text-muted">
				{tr('request.durationHelp')}
			</p>
		{/if}

		{#if error}
			<p
				class="mt-4 rounded-xl border border-danger/30 bg-danger/5 px-4 py-3 text-sm text-danger"
				role="alert"
			>
				{error}
			</p>
		{/if}
	</form>
</Modal>
