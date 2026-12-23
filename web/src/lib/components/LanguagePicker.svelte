<script lang="ts">
	import { Languages } from '@lucide/svelte';
	import SetupLanguageMenu from './SetupLanguageMenu.svelte';
	import { tr } from '#lib/i18n.svelte.js';

	let {
		compact = false,
		variant = 'default'
	}: { compact?: boolean; variant?: 'default' | 'setup' } = $props();
</script>

{#if variant === 'setup'}
	<SetupLanguageMenu />
{:else}
	<section
		class={compact
			? 'mt-4 text-start'
			: 'mt-3 rounded-panel border border-line bg-surface p-3 sm:p-4'}
	>
		{#if !compact}<h2 class="flex items-center gap-2 font-display text-lg font-semibold text-ink">
				<Languages size={17} aria-hidden="true" />{tr('locale.title')}
			</h2>{/if}
		<div class="mt-2">
			<SetupLanguageMenu align="start" />
		</div>
		{#if !compact}<p class="mt-2 text-xs text-muted">{tr('locale.localPreference')}</p>{/if}
	</section>
{/if}
