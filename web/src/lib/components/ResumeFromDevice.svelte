<script lang="ts">
	import { Smartphone } from '@lucide/svelte';
	import {
		ApiError,
		copyPlaybackDevice,
		getTrack,
		listPlaybackDevices,
		readPlaybackState,
		type PlaybackDeviceSummary
	} from '#lib/api/client.js';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { formatTime } from '#lib/format.js';
	import { tr, locale } from '#lib/i18n.svelte.js';
	import { playbackDeviceId } from '#lib/personal-playback.js';
	import { player } from '#lib/player.svelte.js';
	import { hydrateDeviceQueue, maxSnapshotTracks, selectedOccurrence } from '#lib/device-resume.js';

	let devices = $state.raw<PlaybackDeviceSummary[]>([]);
	let destination = $state<string | null>(null);
	let accountController = $state.raw<AbortController>();
	let open = $state(false);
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
	}

	$effect(() => {
		const account = player.accountId;
		devices = [];
		open = false;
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

	function dateLabel(value: string) {
		const date = new Date(value);
		return Number.isFinite(date.getTime())
			? new Intl.DateTimeFormat(locale.language, {
					dateStyle: 'medium',
					timeStyle: 'short'
				}).format(date)
			: '';
	}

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
			open = false;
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

{#if devices.length}
	<section
		class="mb-4 rounded-xl border border-line bg-surface p-4 text-sm"
		aria-label={tr('deviceResume.open')}
	>
		<button
			type="button"
			class="inline-flex items-center gap-2 font-medium text-ink hover:text-accent"
			aria-expanded={open}
			onclick={() => {
				open = !open;
				if (open && destination && accountController)
					void refresh(destination, accountController.signal).catch(() => {});
			}}
		>
			<Smartphone size={16} aria-hidden="true" />
			{tr('deviceResume.open')}
		</button>
		{#if open}
			<p class="mt-2 text-muted">{tr('deviceResume.explain')}</p>
			{#if problem}
				<p class="mt-2 text-muted" role="status">
					{tr(
						problem === 'pause'
							? 'deviceResume.pause'
							: problem === 'conflict'
								? 'deviceResume.conflict'
								: 'deviceResume.failure'
					)}
				</p>
			{/if}
			<ul class="mt-3 divide-y divide-line">
				{#each devices as source (source.device_id)}
					<li class="flex flex-wrap items-center justify-between gap-2 py-2">
						<div class="min-w-0">
							{#if source.current_title}
								<p class="truncate font-medium text-ink">
									{source.current_title}{#if source.current_artist}<span class="text-muted">
											· {source.current_artist}
										</span>{/if}
								</p>
							{/if}
							<p class="text-xs text-muted">
								{dateLabel(source.updated_at)} · {formatTime(source.position_ms / 1000)}
							</p>
						</div>
						<button
							type="button"
							disabled={busy}
							class="rounded-lg border border-line px-3 py-1.5 font-medium text-ink hover:border-accent disabled:opacity-50"
							onclick={() => void copy(source)}
						>
							{tr('deviceResume.review')}
						</button>
					</li>
				{/each}
			</ul>
		{/if}
	</section>
{/if}
