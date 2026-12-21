<script lang="ts">
	import { tr, locale } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import { Cpu, HardDrive, MemoryStick } from '@lucide/svelte';
	import { getSystemMetrics, type SystemMetricBytes } from '#lib/api/client.js';
	import { nextMetricSampleTime } from '#lib/metric-sample.js';

	type Metric = 'cpu' | 'memory' | 'disk';
	type Reading = { at: number; percent: number | null; bytes?: SystemMetricBytes };
	let history = $state<Record<Metric, Array<Reading | null>>>({ cpu: [], memory: [], disk: [] });
	let latest = $state<Partial<Record<Metric, Reading>>>({});
	let availability = $state<Partial<Record<Metric, boolean>>>({});
	let loading = $state(true);
	let disconnected = $state(false);
	let platform = $state('');
	let uptime = $state<number | null>(null);
	const capacity = 24;
	const interval = 5000;
	const metricCards = $derived([
		{ id: 'cpu', title: 'CPU', description: tr('serverInfo.cpuScope'), icon: Cpu },
		{
			id: 'memory',
			title: tr('serverInfo.memory'),
			description: tr('serverInfo.memoryScope'),
			icon: MemoryStick
		},
		{
			id: 'disk',
			title: tr('serverInfo.disk'),
			description: tr('serverInfo.diskScope'),
			icon: HardDrive
		}
	] as const);
	const number = $derived(new Intl.NumberFormat(locale.language, { maximumFractionDigits: 1 }));
	const clock = $derived(
		new Intl.DateTimeFormat(locale.language, {
			hour: '2-digit',
			minute: '2-digit',
			second: '2-digit'
		})
	);

	function finite(value?: number | null): value is number {
		return typeof value === 'number' && Number.isFinite(value) && value >= 0;
	}

	function percentage(value?: number | null): number | null {
		return finite(value) && value <= 100 ? value : null;
	}

	function bytesReading(bytes: SystemMetricBytes, at: number): Reading | null {
		if (![bytes.usedBytes, bytes.freeBytes, bytes.totalBytes].some(finite)) return null;
		const percent =
			finite(bytes.usedBytes) && finite(bytes.totalBytes) && bytes.totalBytes > 0
				? percentage((bytes.usedBytes / bytes.totalBytes) * 100)
				: null;
		return { at, percent, bytes };
	}

	function register(metric: Metric, reading: Reading | null) {
		history[metric] = [...history[metric], reading].slice(-capacity);
		availability[metric] = reading !== null;
		if (reading) latest[metric] = reading;
	}

	onMount(() => {
		const reader = new AbortController();
		let timer: ReturnType<typeof setTimeout>;
		let lastSampledAt: string | null = null;
		async function sample() {
			try {
				const result = await getSystemMetrics(reader.signal);
				if (reader.signal.aborted) return;
				const next = nextMetricSampleTime(result.sampledAt, lastSampledAt);
				if (next) {
					lastSampledAt = next.id;
					const cpu = percentage(result.cpu.percent);
					register('cpu', cpu === null ? null : { at: next.at, percent: cpu });
					register('memory', bytesReading(result.memory, next.at));
					register('disk', bytesReading(result.disk, next.at));
				}
				platform = result.platform?.trim() || '';
				uptime = finite(result.uptimeSeconds) ? result.uptimeSeconds : null;
				disconnected = false;
			} catch {
				if (reader.signal.aborted) return;
				for (const { id } of metricCards) register(id, null);
				disconnected = true;
			} finally {
				if (!reader.signal.aborted) {
					loading = false;
					timer = setTimeout(() => void sample(), interval);
				}
			}
		}
		void sample();
		return () => {
			reader.abort();
			clearTimeout(timer);
		};
	});

	function formatBytes(value?: number | null): string {
		if (!finite(value)) return tr('serverInfo.unavailable');
		if (value === 0) return '0 B';
		const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB'];
		const index = Math.min(
			units.length - 1,
			Math.max(0, Math.floor(Math.log(value) / Math.log(1024)))
		);
		return `${number.format(value / 1024 ** index)} ${units[index]}`;
	}

	function formatUptime(seconds: number): string {
		const minutes = Math.floor(seconds / 60);
		if (minutes === 0) return tr('serverInfo.underMinute');
		if (minutes < 60) return `${minutes} min`;
		const hours = Math.floor(minutes / 60);
		return hours < 24
			? `${hours} h ${minutes % 60} min`
			: `${Math.floor(hours / 24)} d ${hours % 24} h`;
	}

	function coordinates(series: Array<Reading | null>) {
		return series.flatMap((reading, index) => {
			if (!reading || reading.percent === null) return [];
			const x = 4 + (series.length === 1 ? 0 : (index / (series.length - 1)) * 232);
			const y = 44 - (reading.percent / 100) * 40;
			return [{ x, y, start: index === 0 || series[index - 1]?.percent == null }];
		});
	}
</script>

<section class="metrics" aria-labelledby="usage-heading">
	<header class="metrics-heading">
		<h2 id="usage-heading">{tr('serverInfo.usage')}</h2>
		{#if loading}<p role="status">{tr('serverInfo.loading')}</p>
		{:else if disconnected}<p role="status">
				{tr('serverInfo.noRefresh')}{Object.keys(latest).length > 0
					? tr('serverInfo.staleAvailable')
					: ''}
			</p>
		{:else}<p>{tr('serverInfo.refreshing')}</p>{/if}
	</header>

	<div class="metric-grid">
		{#each metricCards as metric (metric.id)}
			{@const Icon = metric.icon}
			{@const reading = latest[metric.id]}
			{@const points = coordinates(history[metric.id])}
			<article class="metric-card" aria-label={metric.title}>
				<header>
					<Icon size={16} aria-hidden="true" />
					<h3>{metric.title}</h3>
				</header>
				<p class="scope">{metric.description}</p>
				<p class="metric-number">
					{#if reading?.percent != null}{number.format(reading.percent)} %
					{:else if reading && metric.id !== 'cpu'}{tr('serverInfo.partial')}
					{:else if loading}—
					{:else}{tr('serverInfo.unavailable')}{/if}
				</p>
				{#if reading && !availability[metric.id]}
					<p class="last-reading">
						{tr('serverInfo.lastReading', { time: clock.format(reading.at) })}
					</p>
				{/if}
				{#if metric.id !== 'cpu'}
					<dl>
						<div>
							<dt>{tr('serverInfo.used')}</dt>
							<dd>{loading ? '—' : formatBytes(reading?.bytes?.usedBytes)}</dd>
						</div>
						<div>
							<dt>{metric.id === 'memory' ? tr('serverInfo.available') : tr('serverInfo.free')}</dt>
							<dd>{loading ? '—' : formatBytes(reading?.bytes?.freeBytes)}</dd>
						</div>
						<div>
							<dt>{tr('serverInfo.total')}</dt>
							<dd>{loading ? '—' : formatBytes(reading?.bytes?.totalBytes)}</dd>
						</div>
					</dl>
				{/if}
				{#if points.length > 0}
					<div class="metric-chart" aria-hidden="true" class:stale={!availability[metric.id]}>
						<svg viewBox="0 0 240 48" preserveAspectRatio="none">
							<path class="metric-guides" d="M4 4H236M4 24H236M4 44H236" />
							<path
								class="metric-trace"
								d={points
									.map(({ x, y, start }) => `${start ? 'M' : 'L'}${x.toFixed(2)} ${y.toFixed(2)}`)
									.join(' ')}
							/>
							{#each points.filter((point, index) => index === points.length - 1 || (point.start && points[index + 1]?.start)) as point (point)}
								<circle cx={point.x} cy={point.y} r="2" />
							{/each}
						</svg>
						<div class="chart-caption">
							<span>
								{points.length === 1 ? tr('serverInfo.firstReading') : tr('serverInfo.recent')}
							</span><span>0–100 %</span>
						</div>
					</div>
				{/if}
			</article>
		{/each}
	</div>
	{#if platform || uptime !== null}
		<dl class="metrics-meta">
			{#if platform}<div>
					<dt>{tr('serverInfo.platform')}</dt>
					<dd>{platform}</dd>
				</div>{/if}
			{#if uptime !== null}<div>
					<dt>{tr('serverInfo.uptime')}</dt>
					<dd>{formatUptime(uptime)}{disconnected ? tr('serverInfo.latest') : ''}</dd>
				</div>{/if}
		</dl>
	{/if}
</section>

<style>
	.metrics {
		min-width: 0;
		margin: 0.6rem 0;
	}
	.metrics-heading {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.45rem;
		margin: 0 0 0.45rem;
	}
	.metrics-meta,
	.metrics-meta div {
		display: flex;
		flex-wrap: wrap;
		gap: 0.22rem 0.5rem;
		font-size: 0.73rem;
	}
	.metrics-meta {
		margin-top: 0.55rem;
		gap: 0.28rem 0.9rem;
	}
	.metrics-meta dt {
		color: var(--muted);
	}
	.metrics-meta dd {
		color: var(--ink);
	}
	.metrics-heading h2 {
		color: var(--ink);
		font: 650 1rem var(--font-display);
	}
	.metrics-heading p,
	.scope,
	.last-reading,
	.chart-caption {
		color: var(--muted);
		font-size: 0.72rem;
	}
	.metric-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 13rem), 1fr));
		gap: 0.5rem;
	}
	.metric-card {
		min-width: 0;
		display: flex;
		flex-direction: column;
		align-items: stretch;
		gap: 0.28rem;
		padding: 0.7rem;
		border: 1px solid var(--line);
		border-radius: 0.65rem;
		background: var(--surface);
	}
	.metric-card header {
		display: flex;
		align-items: center;
		gap: 0.4rem;
		color: var(--native-mint);
	}
	.metric-card h3 {
		color: var(--ink);
		font-size: 0.85rem;
		font-weight: 650;
	}
	.metric-number {
		color: var(--ink);
		font: 650 clamp(1.13rem, 2.4vw, 1.58rem) var(--font-display);
		font-variant-numeric: tabular-nums;
	}
	.metric-card dl {
		display: grid;
		gap: 0.28rem;
		font-size: 0.73rem;
	}
	.metric-card dl div,
	.chart-caption {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: 0.15rem 0.4rem;
	}
	.metric-card dt {
		color: var(--muted);
	}
	.metric-card dd {
		color: var(--ink);
		font-variant-numeric: tabular-nums;
	}
	.metric-chart {
		margin-top: auto;
		padding-top: 0.45rem;
		color: var(--native-mint);
	}
	.metric-chart.stale {
		color: var(--muted);
	}
	.metric-chart svg {
		display: block;
		width: 100%;
		height: 44px;
		overflow: visible;
	}
	.metric-chart circle {
		fill: currentColor;
	}
	.metric-guides,
	.metric-trace {
		fill: none;
		stroke-width: 1;
		vector-effect: non-scaling-stroke;
	}
	.metric-guides {
		stroke: var(--line);
	}
	.metric-trace {
		stroke: currentColor;
		stroke-width: 1.55;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
</style>
