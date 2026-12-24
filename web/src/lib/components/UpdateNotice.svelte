<script lang="ts">
	import { CircleArrowUp } from '@lucide/svelte';
	import NoticeCard from '#lib/components/NoticeCard.svelte';
	import { tr } from '#lib/i18n.svelte.js';
	import { useInboxSummary } from '#lib/notifications.js';

	const inbox = useInboxSummary();
</script>

{#if inbox.update}
	<NoticeCard
		href="/settings?seccion=servidor#servidor"
		icon={CircleArrowUp}
		title={tr('updates.noticeTitle')}
		highlight
	>
		<bdi class="block truncate font-medium text-accent">{inbox.update}</bdi>
		<span class="mt-0.5 block">{tr('updates.noticeText')}</span>
	</NoticeCard>
{/if}
