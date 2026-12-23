<script lang="ts">
	import { LoaderCircle } from '@lucide/svelte';
	import { acquisitionEventLabel } from '#lib/acquisition-ui.js';
	import type { WantedDetail } from '#lib/api/client.js';
	import { candidateReason } from '#lib/candidate-reason.js';
	import { locale, tr } from '#lib/i18n.svelte.js';

	let { detail, loading }: { detail: WantedDetail | undefined; loading: boolean } = $props();

	function clock(value: string): string {
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '';
		return date.toLocaleTimeString(locale.language, { hour: '2-digit', minute: '2-digit' });
	}
</script>

{#if loading}
	<p class="flex items-center gap-2 text-sm text-muted">
		<LoaderCircle class="motion-safe:animate-spin" size={15} aria-hidden="true" />
		{tr('downloads.loading_details')}
	</p>
{:else if detail}
	{#if detail.candidates.length > 0}
		<p class="downloads-detail-title">
			{tr('downloads.candidates')}
		</p>
		<ul class="mt-3 space-y-2">
			{#each detail.candidates as candidate (candidate.id ?? candidate.url)}
				<li class="rounded-xl border border-line bg-canvas/40 p-3">
					<div class="flex flex-wrap items-start justify-between gap-2">
						<div class="min-w-0">
							<p dir="auto" class="truncate text-sm text-ink">{candidate.title}</p>
							<p dir="auto" class="truncate text-xs text-muted">
								{candidate.artist}{candidate.album ? ` · ${candidate.album}` : ''}
							</p>
						</div>
						<div class="flex shrink-0 items-center gap-2 text-xs">
							<span class="text-faint">
								{candidate.provider} · {candidate.score.toFixed(0)}
							</span>
							<span
								class={['text-[10px] font-medium', candidate.accepted ? 'text-mint' : 'text-faint']}
							>
								{candidate.accepted ? tr('downloads.accepted') : tr('downloads.rejected')}
							</span>
						</div>
					</div>
					<ul class="mt-2 space-y-1 text-xs leading-relaxed text-muted">
						{#each candidate.reasons as reason (reason)}
							<li>· {candidateReason(reason)}</li>
						{/each}
					</ul>
				</li>
			{/each}
		</ul>
	{:else}
		<p class="text-sm text-muted">
			{tr('downloads.there_are_no_candidates_for_this_request_yet')}
		</p>
	{/if}

	{#if detail.tool_versions}
		<p class="downloads-detail-title mt-5">
			{tr('downloads.tools_used')}
		</p>
		<p class="mt-2 text-xs leading-relaxed break-words text-muted">
			{detail.tool_versions}
		</p>
	{/if}

	{#if detail.events.length > 0}
		<p class="downloads-detail-title mt-5">
			{tr('downloads.history')}
		</p>
		<ul class="mt-2 space-y-1.5">
			{#each detail.events as event (event.id)}
				<li class="flex gap-3 text-xs leading-relaxed text-muted">
					<span class="w-10 shrink-0 text-faint tabular-nums">
						{clock(event.created_at)}
					</span>
					<span class="min-w-0">
						{acquisitionEventLabel(event, locale.language)}
					</span>
				</li>
			{/each}
		</ul>
	{/if}
{/if}

<style>
	.downloads-detail-title {
		font-size: 0.73rem;
		font-weight: 660;
		color: var(--ink);
	}
</style>
