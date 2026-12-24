<script lang="ts">
	import type { Component, Snippet } from 'svelte';
	import { resolve } from '$app/paths';

	let {
		href,
		icon: Icon,
		title,
		highlight = false,
		children
	}: {
		href: '/notifications' | '/settings?seccion=servidor#servidor';
		icon: Component<{ size?: number; 'aria-hidden'?: 'true' }>;
		title: string;
		highlight?: boolean;
		children: Snippet;
	} = $props();
</script>

<!-- The icon has a column of its own, so the title and the lines below share one edge. -->
<a
	href={resolve(href)}
	class={[
		'grid grid-cols-[2.25rem_minmax(0,1fr)] items-center gap-x-3 rounded-xl border px-3 py-3 hover:border-accent focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent',
		highlight ? 'border-accent/40 bg-accent/5' : 'border-line bg-surface'
	]}
>
	<span class="grid size-9 place-items-center rounded-lg bg-accent/12 text-accent">
		<Icon size={18} aria-hidden="true" />
	</span>
	<span class="min-w-0">
		<span class="block text-sm leading-5 font-semibold text-ink">{title}</span>
		<span class="mt-0.5 block text-xs leading-4 text-muted">{@render children()}</span>
	</span>
</a>
