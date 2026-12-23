<script lang="ts">
	import { resolve } from '$app/paths';
	import { tr } from '#lib/i18n.svelte.js';
	import type { MBReleaseGroup } from '#lib/api/client.js';

	let {
		group,
		showArtist = true,
		inLibrary = false
	}: { group: MBReleaseGroup; showArtist?: boolean; inLibrary?: boolean } = $props();
	let failed = $state(false);

	function initial(value: string): string {
		return value.trim().charAt(0).toLocaleUpperCase() || '?';
	}

	function notableSecondary(): string {
		const types = group.secondary_types ?? [];
		if (types.includes('Compilation')) return tr('shared.compilation');
		if (types.includes('Live')) return tr('shared.live');
		if (types.includes('Soundtrack')) return tr('shared.soundtrack');
		if (types.includes('Remix')) return 'Remix';
		return '';
	}
</script>

<a href={resolve('/catalog/albums/[id]', { id: group.id })} class="catalog-card group p-3">
	<div class="catalog-card__media">
		{#if group.cover_url && !failed}
			<img
				src={group.cover_url}
				alt=""
				loading="lazy"
				onerror={() => (failed = true)}
				class="size-full object-cover"
			/>
		{:else}
			<div class="grid size-full place-items-center bg-accent/10">
				<span class="font-display text-6xl font-semibold text-accent/50">
					{initial(group.title)}
				</span>
			</div>
		{/if}
		{#if group.year}
			<span
				class="absolute end-2.5 bottom-2.5 rounded-full bg-surface/85 px-2 py-0.5 font-mono text-[10px] text-muted backdrop-blur-sm"
			>
				{group.year}
			</span>
		{/if}
	</div>
	<div class="mt-3 px-0.5">
		<p
			dir="auto"
			class="truncate text-sm font-semibold tracking-[-0.01em] text-ink transition-colors group-hover:text-accent"
		>
			{group.title}
		</p>
		{#if showArtist}
			<p class="mt-1 truncate text-xs text-muted">{group.artist_credit || '—'}</p>
		{/if}
		{#if notableSecondary()}
			<p class="mt-1.5 font-mono text-[10px] text-faint">{notableSecondary()}</p>
		{/if}
		{#if inLibrary}
			<span
				class="mt-2 inline-flex items-center gap-1 rounded-full bg-success/10 px-2 py-0.5 text-[10px] font-medium text-success"
			>
				{tr('shared.inLibrary')}
			</span>
		{/if}
	</div>
</a>
