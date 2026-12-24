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

<div class="colours" role="group" aria-label={tr('accent.title')}>
	{#each accentChoices as accent (accent)}
		<button
			type="button"
			data-accent-swatch={accent}
			aria-pressed={selected === accent}
			onclick={() => (selected = setAccent(document.documentElement, accent))}
		>
			<i aria-hidden="true">
				{#if selected === accent}<Check size={20} strokeWidth={2.6} />{/if}
			</i>
			{tr(`accent.${accent}`)}
		</button>
	{/each}
</div>

<style>
	.colours {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 0.625rem;
		margin-top: 0.875rem;
	}
	button {
		display: grid;
		grid-template-rows: auto 1fr;
		gap: 0.5625rem;
		min-width: 0;
		padding: 0.625rem;
		border: 1px solid var(--line);
		border-radius: 0.75rem;
		color: var(--muted);
		font-size: 0.8125rem;
		font-weight: 550;
		overflow-wrap: anywhere;
	}
	button:hover {
		border-color: var(--line-strong);
	}
	button[aria-pressed='true'] {
		border-color: var(--palette-accent);
		color: var(--ink);
	}
	button:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	i {
		display: grid;
		place-items: center;
		height: 3.25rem;
		border-radius: 0.5rem;
		background: linear-gradient(
			135deg,
			var(--palette-accent),
			color-mix(in srgb, var(--palette-accent) 45%, black)
		);
		color: white;
	}
	@container (max-width: 760px) {
		.colours {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
