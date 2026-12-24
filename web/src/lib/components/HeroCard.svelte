<script lang="ts">
	import type { Component, Snippet } from 'svelte';

	/** The piece that leads an account or server page: a mark, how things stand and what to do. */
	let {
		tone = 'ok',
		icon: Icon,
		title,
		said = '',
		mark,
		backdrop,
		children,
		actions,
		foot
	}: {
		tone?: 'ok' | 'new' | 'busy' | 'warn' | 'rest';
		icon?: Component<{ size?: number; strokeWidth?: number }>;
		title: string;
		/** The state in one line, with a dot of the tone. */
		said?: string;
		/** Instead of the icon. */
		mark?: Snippet;
		/** Behind the card, instead of the sound. */
		backdrop?: Snippet;
		children?: Snippet;
		actions?: Snippet;
		foot?: Snippet;
	} = $props();

	const id = $props.id();
	/** The sound at the foot of the card. */
	const bars = Array.from({ length: 84 }, (_, i) => ({
		height: 14 + 86 * Math.abs(Math.sin(i * 0.55 + 0.4) * Math.cos(i * 0.17 + 0.2)),
		delay: (i * 137) % 1400
	}));
</script>

<section class="hero" data-tone={tone} aria-labelledby={id}>
	<div class={['body', backdrop && 'body--backdrop']}>
		{#if backdrop}
			<div class="backdrop" aria-hidden="true">{@render backdrop()}</div>
		{:else}
			<div class="sound" aria-hidden="true">
				{#each bars as bar, i (i)}
					<i style:height={`${bar.height}%`} style:animation-delay={`-${bar.delay}ms`}></i>
				{/each}
			</div>
		{/if}
		{#if mark}
			{@render mark()}
		{:else if Icon}
			<span class="mark" aria-hidden="true"><Icon size={44} strokeWidth={1.7} /></span>
		{/if}
		<div class="text" aria-live="polite">
			<h2 {id} dir="auto">{title}</h2>
			{#if said}<p class="said">{said}</p>{/if}
			{@render children?.()}
		</div>
		{#if actions}<div class="actions">{@render actions()}</div>{/if}
	</div>
	{#if foot}<div class="foot">{@render foot()}</div>{/if}
</section>

<style>
	.hero {
		--tone: var(--native-mint);
		--glow: 15%;
		--glow-x: 5.25rem;
		position: relative;
		overflow: hidden;
		border: 1px solid var(--line);
		border-radius: 1.125rem;
		background: var(--surface);
		transition: border-color 0.4s;
	}
	:global([dir='rtl']) .hero {
		--glow-x: calc(100% - 5.25rem);
	}
	[data-tone='new'] {
		--glow: 27%;
		border-color: color-mix(in srgb, var(--tone) 55%, var(--line));
		box-shadow: 0 16px 46px -26px var(--tone);
	}
	[data-tone='busy'] {
		--glow: 22%;
	}
	[data-tone='warn'] {
		--tone: var(--warning);
	}
	[data-tone='rest'] {
		--tone: var(--muted);
	}
	.body {
		position: relative;
		isolation: isolate;
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 0.875rem 2.125rem;
		min-height: 12.25rem;
		padding: 1.75rem 2.125rem;
		overflow: hidden;
	}
	.body::before {
		position: absolute;
		inset: 0;
		z-index: -2;
		background: radial-gradient(
			35rem 20.5rem at var(--glow-x) 45%,
			color-mix(in srgb, var(--tone) var(--glow), transparent),
			transparent
		);
		content: '';
	}
	.body--backdrop {
		--to: 90deg;
		min-height: 14.75rem;
	}
	:global([dir='rtl']) .body--backdrop {
		--to: -90deg;
	}
	.body--backdrop::before {
		background: linear-gradient(
			var(--to),
			var(--surface) 12%,
			color-mix(in srgb, var(--surface) 82%, transparent) 55%,
			color-mix(in srgb, var(--surface) 30%, transparent)
		);
	}
	.backdrop {
		position: absolute;
		inset: 0;
		z-index: -3;
		overflow: hidden;
	}
	.sound {
		position: absolute;
		inset: auto 0 0;
		z-index: -1;
		display: flex;
		align-items: flex-end;
		justify-content: space-between;
		height: 4.875rem;
		mask: linear-gradient(transparent, #000);
		opacity: 0.12;
		transition: opacity 0.6s;
	}
	.sound i {
		width: 3px;
		border-radius: 3px 3px 0 0;
		background: var(--tone);
		transform-origin: bottom;
	}
	:is([data-tone='new'], [data-tone='busy']) .sound {
		opacity: 0.4;
	}
	[data-tone='new'] .sound i {
		animation: sound 1.9s ease-in-out infinite alternate;
	}
	[data-tone='busy'] .sound i {
		animation: sound 0.6s ease-in-out infinite alternate;
	}
	@keyframes sound {
		from {
			transform: scaleY(0.35);
		}
	}
	.mark {
		display: grid;
		flex: none;
		place-items: center;
		width: 6rem;
		height: 6rem;
		border-radius: 1.6875rem;
		background: linear-gradient(135deg, var(--logo-from), var(--logo-to));
		box-shadow: 0 10px 28px -8px color-mix(in srgb, var(--tone) 45%, transparent);
		color: var(--logo-pulse);
	}
	.text {
		min-width: 0;
	}
	h2 {
		color: var(--ink);
		font-size: 1.5625rem;
		font-weight: 680;
		letter-spacing: -0.03em;
		line-height: 1.2;
		overflow-wrap: anywhere;
	}
	.body--backdrop h2 {
		font-size: 2.125rem;
	}
	.text :global(p) {
		margin-top: 0.375rem;
		color: var(--muted);
		font-size: 0.875rem;
		line-height: 1.5;
	}
	.said {
		display: flex;
		align-items: baseline;
		gap: 0.65rem;
	}
	.said::before {
		flex: none;
		width: 0.45rem;
		height: 0.45rem;
		border-radius: 50%;
		background: var(--tone);
		box-shadow: 0 0 0 3px color-mix(in srgb, var(--tone) 22%, transparent);
		content: '';
		translate: 0 -1px;
	}
	.actions {
		display: grid;
		gap: 0.5625rem;
		min-width: 12.125rem;
	}
	.actions :global(.ui-button) {
		min-height: 2.75rem;
		font-size: 0.875rem;
	}
	.actions :global(.ui-button:not(.ui-button--main)) {
		background-color: var(--surface);
	}
	.actions :global(.ui-button:not(.ui-button--main):hover:not(:disabled)) {
		background-color: var(--surface-raised);
	}
	.actions :global(.ui-button--main) {
		box-shadow: 0 10px 26px -12px var(--accent);
	}
	.foot {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem 1.5rem;
		min-height: 3.875rem;
		padding: 0.875rem 2.125rem;
		border-top: 1px solid var(--line);
		font-size: 0.875rem;
	}
	.foot :global(label) {
		display: flex;
		align-items: center;
		gap: 0.8125rem;
		min-width: 0;
	}
	.foot :global(b) {
		display: block;
		color: var(--ink);
		font-weight: 600;
	}
	.foot :global(small) {
		color: var(--muted);
		font-size: 0.78rem;
	}
	@container (max-width: 760px) {
		.hero {
			--glow-x: 50% !important;
		}
		.body {
			grid-template-columns: minmax(0, 1fr);
			justify-items: center;
			padding: 1.625rem 1.25rem 1.375rem;
			text-align: center;
		}
		.body--backdrop::before {
			background: linear-gradient(
				color-mix(in srgb, var(--surface) 45%, transparent),
				var(--surface) 82%
			);
		}
		:is(.text, .actions) {
			width: 100%;
		}
		.said {
			justify-content: center;
		}
		.foot {
			flex-wrap: wrap;
			padding: 0.875rem 1.25rem;
		}
	}
	@container (max-width: 600px) {
		.sound {
			height: 3.25rem;
		}
		.sound i:nth-child(n + 43) {
			display: none;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.hero .sound i {
			animation: none;
		}
	}
</style>
