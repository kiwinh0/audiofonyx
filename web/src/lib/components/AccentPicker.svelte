<script lang="ts">
	import { onMount } from 'svelte';
	import {
		accentChoices,
		accentStorageKey,
		applyAccent,
		defaultAccent,
		normalizeAccent,
		setAccent,
		type Accent
	} from '#lib/accent.js';
	import { tr } from '#lib/i18n.svelte.js';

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
</script>

<div class="swatches" role="group" aria-label={tr('accent.title')}>
	{#each accentChoices as accent (accent)}
		<button
			type="button"
			data-accent-swatch={accent}
			aria-pressed={selected === accent}
			aria-label={tr(`accent.${accent}`)}
			title={tr(`accent.${accent}`)}
			onclick={() => (selected = setAccent(document.documentElement, accent))}
		></button>
	{/each}
</div>

<style>
	.swatches {
		display: flex;
		gap: 0.5rem;
	}
	button {
		width: 1.875rem;
		height: 1.875rem;
		border-radius: 0.5625rem;
		background: var(--palette-accent);
	}
	button:is([aria-pressed='true'], :focus-visible) {
		outline: 2px solid var(--ink);
		outline-offset: 2px;
	}
</style>
