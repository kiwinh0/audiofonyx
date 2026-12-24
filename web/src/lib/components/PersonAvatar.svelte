<script lang="ts">
	import { personHue } from '#lib/person-hue.js';

	/** The picture of a person, or their initial on a colour of their own. */
	let { name, src = '', size = 78 }: { name: string; src?: string; size?: number } = $props();
	const hue = $derived(personHue(name));
</script>

<span class="avatar" style:--hue={hue} style:--size={`${size}px`} aria-hidden="true">
	{#if src}<img {src} alt="" />{:else}{[...name][0] ?? ''}{/if}
</span>

<style>
	.avatar {
		position: relative;
		display: grid;
		flex: none;
		place-items: center;
		width: var(--size);
		height: var(--size);
		overflow: hidden;
		border-radius: calc(var(--size) * 0.27);
		background: linear-gradient(
			135deg,
			hsl(var(--hue) 44% 42%),
			hsl(calc(var(--hue) + 45) 48% 27%)
		);
		color: white;
		font-size: calc(var(--size) * 0.38);
		font-weight: 640;
		text-transform: uppercase;
	}
	img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
</style>
