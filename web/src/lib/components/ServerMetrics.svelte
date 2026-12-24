<script lang="ts">
	import { onMount } from 'svelte';
	import { getSystemMetrics, type SystemMetricBytes, type SystemMetrics } from '#lib/api/client.js';
	import { formatBytes } from '#lib/format.js';
	import { locale, tr } from '#lib/i18n.svelte.js';
	import { lengthLabel } from '#lib/relative-time.js';

	const interval = 5000;
	let metrics = $state.raw<SystemMetrics>();
	let loading = $state(true);
	/** The last reading failed: the figures on screen are older. */
	let stale = $state(false);

	const finite = (value?: number | null): value is number =>
		typeof value === 'number' && Number.isFinite(value) && value >= 0;

	/** Used and total, with how full it is. */
	function amount(bytes?: SystemMetricBytes) {
		if (!finite(bytes?.usedBytes) || !finite(bytes.totalBytes) || bytes.totalBytes === 0) return;
		return {
			text: tr('serverInfo.usedOf', {
				used: formatBytes(bytes.usedBytes, locale.language),
				total: formatBytes(bytes.totalBytes, locale.language)
			}),
			percent: Math.min(100, (bytes.usedBytes / bytes.totalBytes) * 100)
		};
	}

	const processor = $derived.by(() => {
		const percent = metrics?.cpu.percent;
		if (!finite(percent) || percent > 100) return;
		const text = new Intl.NumberFormat(locale.language, {
			style: 'percent',
			maximumFractionDigits: 0
		}).format(percent / 100);
		return { text, percent };
	});
	const uptime = $derived(
		finite(metrics?.uptimeSeconds)
			? metrics.uptimeSeconds < 60
				? tr('serverInfo.underMinute')
				: lengthLabel(metrics.uptimeSeconds * 1000, locale.language)
			: ''
	);
	const figures = $derived([
		{ label: tr('serverInfo.processor'), scope: tr('serverInfo.cpuScope'), reading: processor },
		{
			label: tr('serverInfo.memory'),
			scope: tr('serverInfo.memoryScope'),
			reading: amount(metrics?.memory)
		},
		{
			label: tr('serverInfo.disk'),
			scope: tr('serverInfo.diskScope'),
			reading: amount(metrics?.disk)
		}
	]);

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

<section class="ui-sheet" aria-label={tr('serverInfo.usage')}>
	<dl class="ui-figures" class:stale>
		{#each figures as { label, scope, reading } (label)}
			<div title={scope}>
				<dt>{label}</dt>
				<dd>{reading?.text ?? (loading ? '—' : tr('serverInfo.unavailable'))}</dd>
				{#if reading}
					<div class="meter" aria-hidden="true"><i style:width={`${reading.percent}%`}></i></div>
				{/if}
			</div>
		{/each}
		<div>
			<dt>{tr('serverInfo.uptime')}</dt>
			<dd>{uptime || (loading ? '—' : tr('serverInfo.unavailable'))}</dd>
			{#if metrics?.platform}<small><bdi>{metrics.platform}</bdi></small>{/if}
		</div>
	</dl>
	{#if stale}
		<p role="status">
			{tr('serverInfo.noRefresh')}{metrics ? tr('serverInfo.staleAvailable') : ''}
		</p>
	{/if}
</section>

<style>
	.stale dd {
		color: var(--muted);
	}
	.meter {
		height: 4px;
		margin-top: 0.6rem;
		overflow: hidden;
		border-radius: 2px;
		background: var(--line-strong);
	}
	.meter i {
		display: block;
		height: 100%;
		background: var(--accent);
		transition: width 0.4s;
	}
	.stale .meter i {
		background: var(--muted);
	}
	small,
	p {
		color: var(--muted);
		font-size: 0.78rem;
	}
	p {
		padding: 0 1.125rem 0.9rem;
	}
</style>
