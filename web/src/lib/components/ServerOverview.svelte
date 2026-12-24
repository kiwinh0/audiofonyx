<script lang="ts">
	import { onMount } from 'svelte';
	import { getMusicLibrarySummary, type MusicLibrarySummary } from '#lib/api/client.js';
	import { locale, tr } from '#lib/i18n.svelte.js';

	/** What the server holds, in four figures. */
	let library = $state.raw<MusicLibrarySummary>();
	let failed = $state(false);
	const number = $derived(new Intl.NumberFormat(locale.language));
	const figures = $derived([
		{ label: tr('library.songs'), value: library?.tracks },
		{ label: tr('serverInfo.albums'), value: library?.albums },
		{ label: tr('serverInfo.artists'), value: library?.artists },
		{ label: tr('serverInfo.episodes'), value: library?.podcasts.downloaded }
	]);

	onMount(() => {
		const controller = new AbortController();
		getMusicLibrarySummary(controller.signal)
			.then((result) => (library = result))
			.catch(() => {
				if (!controller.signal.aborted) failed = true;
			});
		return () => controller.abort();
	});
</script>

<section class="ui-sheet" aria-label={tr('serverInfo.content')}>
	<dl class="ui-figures">
		{#each figures as figure (figure.label)}
			<div>
				<dt>{figure.label}</dt>
				<dd>
					{figure.value === undefined
						? failed
							? tr('serverInfo.unavailable')
							: '—'
						: number.format(figure.value)}
				</dd>
			</div>
		{/each}
	</dl>
</section>
