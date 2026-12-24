<script lang="ts">
	import { Disc3, LoaderCircle, MonitorSmartphone } from '@lucide/svelte';
	import {
		ApiError,
		copyPlaybackDevice,
		getTrack,
		listPlaybackDevices,
		readPlaybackState,
		trackCoverUrl,
		type PlaybackDeviceSummary
	} from '#lib/api/client.js';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { tr, locale } from '#lib/i18n.svelte.js';
	import { sinceLabel } from '#lib/relative-time.js';
	import { playbackDeviceId } from '#lib/personal-playback.js';
	import { player } from '#lib/player.svelte.js';
	import { hydrateDeviceQueue, maxSnapshotTracks, selectedOccurrence } from '#lib/device-resume.js';

	/** One row for each other device with a queue: choosing it offers to continue here. */
	let { limit, count = $bindable(0) }: { limit: number; count?: number } = $props();
	let devices = $state.raw<PlaybackDeviceSummary[]>([]);
	const shown = $derived(devices.slice(0, limit));
	let brokenCovers = $state<Record<string, boolean>>({});
	let busyDevice = $state('');
	let destination = $state<string | null>(null);
	let accountController = $state.raw<AbortController>();
	let busy = $state(false);
	let problem = $state<'conflict' | 'failure' | 'pause' | null>(null);

	async function refresh(device: string, signal: AbortSignal) {
		const response = await listPlaybackDevices(signal);
		if (signal.aborted) return;
		devices = response.copy_supported
			? response.devices.filter(
					(entry) =>
						entry.device_id !== device &&
						entry.device_id !== 'default' &&
						!!entry.current_id &&
						entry.track_count > 0 &&
						entry.track_count <= maxSnapshotTracks
				)
			: [];
		count = devices.length;
	}

	$effect(() => {
		const account = player.accountId;
		devices = [];
		count = 0;
		busy = false;
		problem = null;
		const device = account ? playbackDeviceId() : null;
		destination = device;
		if (!device || !account) return;
		const controller = new AbortController();
		accountController = controller;
		const reload = () => void refresh(device, controller.signal).catch(() => {});
		window.addEventListener('focus', reload);
		reload();
		return () => {
			window.removeEventListener('focus', reload);
			controller.abort();
		};
	});

	async function copy(source: PlaybackDeviceSummary) {
		const account = player.accountId;
		const device = destination;
		const signal = accountController?.signal;
		if (!account || !device || !signal || signal.aborted || busy) return;
		if (player.playWhenReady || player.playing) {
			problem = 'pause';
			return;
		}
		const queue = player.queue;
		const position = player.currentTime;
		const request = player.playRequest;
		const index = player.index;
		const stillLocal = () =>
			!signal.aborted &&
			player.accountId === account &&
			player.queue === queue &&
			player.index === index &&
			player.playRequest === request &&
			player.currentTime === position &&
			!player.playWhenReady &&
			!player.playing;
		busy = true;
		busyDevice = source.device_id;
		problem = null;
		try {
			const [snapshot, destinationState] = await Promise.all([
				readPlaybackState(source.device_id, signal),
				readPlaybackState(device, signal)
			]);
			if (snapshot.revision !== source.revision) {
				problem = 'conflict';
				void refresh(device, signal).catch(() => {});
				return;
			}
			const { tracks, index } = await hydrateDeviceQueue(snapshot, (id) => getTrack(id, signal));
			if (!stillLocal()) {
				if (!signal.aborted) problem = 'conflict';
				return;
			}
			const confirmed = await askConfirm({
				title: tr('deviceResume.confirmTitle'),
				message: tr('deviceResume.confirmMessage', { title: tracks[index].title }),
				confirmLabel: tr('deviceResume.copy'),
				cancelLabel: tr('deviceResume.cancel')
			});
			if (!confirmed || signal.aborted) return;
			if (!stillLocal()) {
				problem = 'conflict';
				return;
			}
			const copied = await copyPlaybackDevice(
				{
					account_id: account,
					source_device_id: source.device_id,
					source_revision: source.revision,
					destination_device_id: device,
					destination_revision: destinationState.revision
				},
				signal
			);
			if (!stillLocal()) {
				if (!signal.aborted) problem = 'conflict';
				return;
			}
			if (selectedOccurrence(copied) !== index) {
				problem = 'conflict';
				return;
			}
			const duration = tracks[index].duration_ms;
			const position = Math.max(0, copied.position_ms);
			const seconds = (duration > 0 ? Math.min(duration, position) : position) / 1000;
			player.restoreDeviceQueue(copied, tracks, index, seconds);
		} catch (error) {
			if (!signal.aborted) {
				problem = error instanceof ApiError && error.status === 409 ? 'conflict' : 'failure';
				if (problem === 'conflict') void refresh(device, signal).catch(() => {});
			}
		} finally {
			if (!signal.aborted) busy = false;
		}
	}
</script>

{#each shown as source (source.device_id)}
	<button
		type="button"
		class="ui-line"
		disabled={busy}
		title={tr('deviceResume.open')}
		onclick={() => void copy(source)}
	>
		<span class="ui-line__cover">
			{#if source.current_id && !brokenCovers[source.current_id]}
				<img
					src={trackCoverUrl(source.current_id, 200)}
					alt=""
					loading="lazy"
					onerror={() => (brokenCovers[source.current_id] = true)}
				/>
			{:else}
				<Disc3 size={18} aria-hidden="true" />
			{/if}
		</span>
		<span class="ui-text">
			<b dir="auto">{source.current_title || tr('deviceResume.open')}</b>
			<small>
				{tr('home.otherDevice')} · {sinceLabel(source.updated_at, locale.language)}
			</small>
		</span>
		{#if busy && busyDevice === source.device_id}
			<LoaderCircle class="motion-safe:animate-spin" size={17} aria-hidden="true" />
		{:else}
			<MonitorSmartphone size={17} aria-hidden="true" />
		{/if}
	</button>
{/each}
{#if problem}
	<p class="problem" role="status">
		{tr(
			problem === 'pause'
				? 'deviceResume.pause'
				: problem === 'conflict'
					? 'deviceResume.conflict'
					: 'deviceResume.failure'
		)}
	</p>
{/if}

<style>
	.problem {
		padding: 0.4rem 0.625rem;
		color: var(--muted);
		font-size: 0.78rem;
	}
</style>
