<script lang="ts">
	import { onMount } from 'svelte';
	import { Cpu, HardDrive, MemoryStick } from '@lucide/svelte';
	import { getSystemMetrics, type SystemMetricBytes, type SystemMetrics } from '#lib/api/client.js';
	import { formatBytes } from '#lib/format.js';
	import { locale, tr } from '#lib/i18n.svelte.js';
	import { elapsedLabel } from '#lib/relative-time.js';

	/** How long the server has been running and on what, for the card that ends the page. */
	let { host = $bindable('') }: { host?: string } = $props();

	const interval = 5000;
	/** Three minutes of readings. */
	const capacity = 36;
	let metrics = $state.raw<SystemMetrics>();
	let history = $state.raw<Record<Metric, number[]>>({ cpu: [], memory: [], disk: [] });
	let loading = $state(true);
	/** The last reading failed: the figures on screen are older. */
	let stale = $state(false);

	type Metric = 'cpu' | 'memory' | 'disk';

	const finite = (value?: number | null): value is number =>
		typeof value === 'number' && Number.isFinite(value) && value >= 0;

	/** How full it is, or nothing when the server does not know. */
	function share(bytes?: SystemMetricBytes): number | undefined {
		if (!finite(bytes?.usedBytes) || !finite(bytes.totalBytes) || bytes.totalBytes === 0) return;
		return Math.min(100, (bytes.usedBytes / bytes.totalBytes) * 100);
	}
	const load = (percent?: number | null) =>
		finite(percent) && percent <= 100 ? percent : undefined;

	const percentage = $derived(
		new Intl.NumberFormat(locale.language, { style: 'percent', maximumFractionDigits: 0 })
	);
	const cards = $derived([
		{
			id: 'cpu' as const,
			label: tr('serverInfo.processor'),
			scope: tr('serverInfo.cpuScope'),
			icon: Cpu,
			percent: load(metrics?.cpu.percent),
			bytes: undefined
		},
		{
			id: 'memory' as const,
			label: tr('serverInfo.memory'),
			scope: tr('serverInfo.memoryScope'),
			icon: MemoryStick,
			percent: share(metrics?.memory),
			bytes: metrics?.memory
		},
		{
			id: 'disk' as const,
			label: tr('serverInfo.disk'),
			scope: tr('serverInfo.diskScope'),
			icon: HardDrive,
			percent: share(metrics?.disk),
			bytes: metrics?.disk
		}
	]);

	function remember(result: SystemMetrics) {
		const add = (metric: Metric, percent?: number) =>
			percent === undefined ? history[metric] : [...history[metric], percent].slice(-capacity);
		history = {
			cpu: add('cpu', load(result.cpu.percent)),
			memory: add('memory', share(result.memory)),
			disk: add('disk', share(result.disk))
		};
	}

	/** The line of the readings, in a box of 300 by 74. A single reading is a flat line. */
	function line(readings: number[]): string {
		const points = readings.length === 1 ? [readings[0], readings[0]] : readings;
		return points
			.map((percent, i) => {
				const x = (i / (points.length - 1)) * 300;
				return `${x.toFixed(1)},${(70 - percent * 0.66).toFixed(1)}`;
			})
			.join(' ');
	}

	$effect(() => {
		const uptime = metrics?.uptimeSeconds;
		const running = !finite(uptime)
			? ''
			: uptime < 60
				? tr('serverInfo.underMinute')
				: elapsedLabel(uptime * 1000, locale.language);
		host = [running && `${tr('serverInfo.uptime')}: ${running}`, metrics?.platform]
			.filter(Boolean)
			.join(' · ');
	});

	onMount(() => {
		const reader = new AbortController();
		let timer: ReturnType<typeof setTimeout>;
		async function sample() {
			try {
				const result = await getSystemMetrics(reader.signal);
				if (reader.signal.aborted) return;
				metrics = result;
				stale = false;
				// The first answer comes before the server has measured anything.
				loading = !result.sampledAt;
				if (!loading) remember(result);
			} catch {
				if (reader.signal.aborted) return;
				stale = true;
				loading = false;
			}
			timer = setTimeout(() => void sample(), loading ? 1000 : interval);
		}
		void sample();
		return () => {
			reader.abort();
			clearTimeout(timer);
		};
	});
</script>

<section class="ui-grid ui-grid--three" class:stale aria-label={tr('serverInfo.usage')}>
	{#each cards as { id, label, scope, icon: Icon, percent, bytes } (id)}
		<article class="ui-panel" data-metric={id} title={scope}>
			<h2 class="ui-panel__title">
				<Icon size={17} aria-hidden="true" />{label}
				{#if percent !== undefined && !stale}
					<small>{bytes ? percentage.format(percent / 100) : tr('serverInfo.live')}</small>
				{/if}
			</h2>
			<p class="ui-big">
				{#if percent === undefined}
					{loading ? '—' : tr('serverInfo.unavailable')}
				{:else if bytes}
					{formatBytes(bytes.usedBytes ?? 0, locale.language)}
					<small>/ {formatBytes(bytes.totalBytes ?? 0, locale.language)}</small>
				{:else}
					{percentage.format(percent / 100)}
				{/if}
			</p>
			<svg viewBox="0 0 300 74" preserveAspectRatio="none" aria-hidden="true">
				{#if history[id].length > 0}
					<polygon points={`0,74 ${line(history[id])} 300,74`} />
					<polyline points={line(history[id])} />
				{/if}
			</svg>
		</article>
	{/each}
</section>
{#if stale}
	<p class="ui-help" role="status">
		{tr('serverInfo.noRefresh')}{metrics ? tr('serverInfo.staleAvailable') : ''}
	</p>
{/if}

<style>
	article {
		--line-tone: var(--native-mint);
		overflow: hidden;
	}
	[data-metric='memory'] {
		--line-tone: var(--storage-music);
	}
	[data-metric='disk'] {
		--line-tone: var(--storage-podcasts);
	}
	.stale article {
		--line-tone: var(--muted);
	}
	.stale .ui-big {
		color: var(--muted);
	}
	svg {
		display: block;
		width: calc(100% + 2.25rem);
		height: 4.625rem;
		margin: 0.875rem -1.125rem -1.125rem;
	}
	.ui-panel__title > :global(svg) {
		width: 17px;
		height: 17px;
		margin: 0;
	}
	polygon {
		fill: color-mix(in srgb, var(--line-tone) 16%, transparent);
	}
	polyline {
		fill: none;
		stroke: var(--line-tone);
		stroke-linejoin: round;
		stroke-width: 2;
		vector-effect: non-scaling-stroke;
	}
</style>
