<script lang="ts">
	import type { Snippet } from 'svelte';
	import { administrationLinks, personalLinks } from '#lib/admin-navigation.js';
	import { tr } from '#lib/i18n.svelte.js';

	/** The frame of the account and the server pages: title, tabs, and what went well or wrong. */
	let {
		area,
		current,
		error = null,
		notice = null,
		onretry,
		action,
		children
	}: {
		area: 'account' | 'admin';
		current: string;
		error?: string | null;
		notice?: string | null;
		onretry?: () => void;
		action?: Snippet;
		children: Snippet;
	} = $props();

	const links = $derived(area === 'admin' ? administrationLinks() : personalLinks());
	const label = $derived(links.find((link) => link.id === current)?.label);
	const title = $derived(tr(area === 'admin' ? 'settings.admin' : 'account.heading'));
</script>

<svelte:head>
	<title>{label ? `${tr(label)} · ` : ''}{title} · Audiofonyx</title>
</svelte:head>

<div class="ui-page">
	<header class="ui-heading">
		<h1>{title}</h1>
		{#if action}<div class="ui-heading__actions">{@render action()}</div>{/if}
	</header>
	{#if error}
		<div class="ui-alert" role="alert">
			<p>{error}</p>
			{#if onretry}
				<button type="button" class="ui-button ui-button--small" onclick={onretry}>
					{tr('library.retry')}
				</button>
			{/if}
		</div>
	{/if}
	<nav aria-label={title}>
		<div class="ui-tabs ui-tabs--menu">
			{#each links as link (link.id)}
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- resolved in admin-navigation -->
				<a href={link.href} aria-current={link.id === current ? 'page' : undefined}>
					{tr(link.label)}
				</a>
			{/each}
		</div>
	</nav>
	<p class="ui-notice" role="status" class:sr-only={!notice}>{notice ?? ''}</p>
	{@render children()}
</div>
