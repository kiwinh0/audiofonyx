<script lang="ts">
	import type { Component } from 'svelte';

	interface Props {
		label: string;
		value: string;
		detail?: string;
		icon: Component;
	}

	let { label, value, detail, icon: Icon }: Props = $props();
</script>

<div class="stat-card">
	<div class="flex items-start justify-between gap-3">
		<p class="stat-card__label">{label}</p>
		<Icon size={16} class="text-faint" />
	</div>
	<p class="stat-card__value">{value}</p>
	{#if detail}
		<p class="stat-card__detail">{detail}</p>
	{/if}
</div>
