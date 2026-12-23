<script lang="ts">
	import { resolve } from '$app/paths';
	import { ChevronRight, CircleArrowUp } from '@lucide/svelte';
	import { tr } from '#lib/i18n.svelte.js';
	import { useInboxSummary } from '#lib/notifications.js';

	const inbox = useInboxSummary();
</script>

{#if inbox.update}
	<a
		href={resolve('/settings?seccion=servidor#servidor')}
		class="block rounded-xl border border-accent/40 bg-accent/5 px-3 py-2.5 hover:border-accent focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
	>
		<span class="flex items-center gap-2 text-sm font-medium text-ink">
			<CircleArrowUp size={16} aria-hidden="true" class="shrink-0 text-accent" />
			<span class="min-w-0 flex-1">{tr('updates.available')}</span>
			<ChevronRight size={14} aria-hidden="true" class="shrink-0 text-muted" />
		</span>
		<bdi class="mt-1 block text-xs text-muted">Audiofonyx {inbox.update}</bdi>
	</a>
{/if}
