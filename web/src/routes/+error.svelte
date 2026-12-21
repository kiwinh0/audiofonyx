<script lang="ts">
	import { tr } from "#lib/i18n.svelte.js";
	import { ArrowLeft, CircleX } from '@lucide/svelte';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
</script>

<svelte:head><title>Error {page.status} · Audiofonyx</title></svelte:head>

<div class="grid min-h-[64vh] place-items-center py-6">
	<section
		class="w-full max-w-lg rounded-3xl border border-line bg-surface px-6 py-10 text-center shadow-[0_20px_60px_-40px_var(--shadow)] sm:px-10 sm:py-12"
	>
		<span class="mx-auto grid size-14 place-items-center rounded-full bg-danger/10 text-danger">
			<CircleX size={24} />
		</span>
		<p class="mt-5 text-xs font-medium tracking-[0.12em] text-faint uppercase">
			Error {page.status}
		</p>
		<h1 class="mt-2 font-display text-3xl font-semibold tracking-[-0.035em] text-ink">
			{tr('detail.badPage')}
		</h1>
		<p class="mx-auto mt-3 max-w-sm text-sm leading-relaxed text-muted">
			{tr('detail.pageHelp')}
		</p>
		<a
			href={resolve('/')}
			class="mt-6 inline-flex items-center gap-2 rounded-full bg-accent px-5 py-2.5 text-sm font-semibold text-accent-ink"
		>
			<ArrowLeft size={15} />
			{tr('detail.backHome')}
		</a>
	</section>
</div>
