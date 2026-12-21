<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		kicker,
		title,
		accent = '',
		description = '',
		actions,
		children
	}: {
		kicker: string;
		title: string;
		accent?: string;
		description?: string;
		actions?: Snippet;
		children?: Snippet;
	} = $props();
</script>

<header class="page-head">
	<div class="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
		<div class="min-w-0">
			<p class="page-head__kicker">{kicker}</p>
			<h1 class="page-head__title mt-2 text-ink">
				{title}{#if accent}&nbsp;<span class="text-accent">{accent}</span>{/if}
			</h1>
			{#if description}
				<p class="page-head__description">{description}</p>
			{/if}
		</div>

		{#if actions}
			<div class="flex shrink-0 flex-wrap items-center gap-2">
				{@render actions()}
			</div>
		{/if}
	</div>

	{#if children}
		<div class="mt-5">
			{@render children()}
		</div>
	{/if}
</header>
