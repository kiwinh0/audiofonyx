<script lang="ts">
	import { Languages } from '@lucide/svelte';
	import SetupLanguageMenu from './SetupLanguageMenu.svelte';
	import { languages, locale, setLanguage, tr, type Language } from '#lib/i18n.svelte.js';

	const languageNames: Record<Language, string> = { en: 'English', es: 'Español' };
	let {
		compact = false,
		variant = 'default'
	}: { compact?: boolean; variant?: 'default' | 'setup' } = $props();
	const id = $props.id();

	function select(event: Event) {
		const next = (event.currentTarget as HTMLSelectElement).value;
		if (next === 'en' || next === 'es') setLanguage(next);
	}
</script>

{#if variant === 'setup'}
	<SetupLanguageMenu />
{:else}
	<section
		class={compact
			? 'mt-4 text-left'
			: 'mt-3 rounded-panel border border-line bg-surface p-3 sm:p-4'}
	>
		{#if !compact}<h2 class="flex items-center gap-2 font-display text-lg font-semibold text-ink">
				<Languages size={17} aria-hidden="true" />{tr('locale.title')}
			</h2>{/if}
		<label for={id} class="block text-xs font-medium text-muted" class:sr-only={!compact}>
			{tr('locale.title')}
		</label>
		<select
			{id}
			value={locale.language}
			onchange={select}
			class="mt-2 min-h-10 rounded-xl border border-line bg-canvas px-3 text-sm text-ink focus-visible:outline-2 focus-visible:outline-accent"
		>
			{#each languages as language (language)}
				<option value={language} lang={language}>{languageNames[language]}</option>
			{/each}
		</select>
		{#if !compact}<p class="mt-2 text-xs text-muted">{tr('locale.localPreference')}</p>{/if}
	</section>
{/if}
