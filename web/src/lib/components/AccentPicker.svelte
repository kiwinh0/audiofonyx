<script lang="ts">
	import { onMount } from 'svelte';
	import { Check } from '@lucide/svelte';
	import {
		accentChoices,
		accentStorageKey,
		applyAccent,
		defaultAccent,
		normalizeAccent,
		setAccent,
		type Accent
	} from '#lib/accent.js';

	type Labels = {
		title: string;
		description: string;
		reset: string;
		colors: Record<Accent, string>;
	};
	const spanish: Labels = {
		title: 'Color de acento',
		description: 'Personaliza el color de los controles y la navegación en este navegador.',
		reset: 'Restaurar color predeterminado',
		colors: { green: 'Verde (predeterminado)', blue: 'Azul', violet: 'Violeta', amber: 'Ámbar' }
	};
	let { labels = spanish }: { labels?: Labels } = $props();
	let selected = $state<Accent>(defaultAccent);

	onMount(() => {
		selected = normalizeAccent(document.documentElement.dataset.accent);
		const synchronize = (event: StorageEvent) => {
			if (event.key === accentStorageKey || event.key === null) {
				selected = applyAccent(document.documentElement, event.newValue);
			}
		};
		window.addEventListener('storage', synchronize);
		return () => window.removeEventListener('storage', synchronize);
	});

	function select(accent: Accent) {
		selected = setAccent(document.documentElement, accent);
	}
</script>

<section
	class="accent-panel rounded-panel border border-line bg-surface p-3 sm:p-4"
	aria-labelledby="accent-heading"
>
	<h2 id="accent-heading" class="font-display text-lg font-semibold text-ink">{labels.title}</h2>
	<p class="mt-1 text-sm text-muted">{labels.description}</p>
	<div class="accent-options" role="group" aria-labelledby="accent-heading">
		{#each accentChoices as accent (accent)}
			<button
				type="button"
				data-accent-swatch={accent}
				aria-pressed={selected === accent}
				onclick={() => select(accent)}
			>
				<span class="accent-swatch" aria-hidden="true"></span>
				<span>{labels.colors[accent]}</span>
				{#if selected === accent}<Check size={16} aria-hidden="true" />{/if}
			</button>
		{/each}
	</div>
	<button
		type="button"
		class="accent-reset"
		disabled={selected === defaultAccent}
		onclick={() => select(defaultAccent)}
	>
		{labels.reset}
	</button>
</section>

<style>
	.accent-panel {
		margin-top: 0.75rem;
	}
	.accent-options {
		display: flex;
		flex-wrap: wrap;
		gap: 0.45rem;
		margin-block: 0.72rem;
	}
	.accent-options button {
		display: inline-flex;
		align-items: center;
		gap: 0.48rem;
		min-height: 44px;
		padding: 0.42rem 0.65rem;
		border: 1px solid var(--line);
		border-radius: 0.65rem;
		text-align: start;
		font-size: 0.82rem;
		font-weight: 580;
	}
	.accent-options button:hover {
		border-color: var(--accent);
	}
	.accent-options button[aria-pressed='true'] {
		color: var(--native-on-mint);
		background: var(--native-mint-low);
		border-color: var(--accent);
	}
	.accent-swatch {
		width: 1.04rem;
		height: 1.04rem;
		border-radius: 100%;
		flex: 0 0 1.04rem;
		background: var(--palette-accent);
		border: 1px solid var(--ink);
	}
	.accent-reset {
		min-height: 34px;
		color: var(--accent);
		text-decoration: underline;
		font-size: 0.8rem;
	}
	.accent-reset:disabled {
		display: none;
	}
</style>
