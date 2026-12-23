<script lang="ts">
	import logo from '#lib/assets/favicon.svg';

	// The sound bars open from the logo to both sides, and light up in that order.
	let { lit = 0, playing = false }: { lit?: number; playing?: boolean } = $props();

	const count = 18;
	const bars = Array.from({ length: count }, (_, i) => ({
		offset: 60 + i * 9,
		height: 8 + 46 * Math.abs(Math.sin(i * 0.92 + 0.7) * Math.cos(i * 0.31)) * (1 - i / 26),
		fade: 1 - i / count
	}));
</script>

<div class={['update-mark', playing && 'playing']} aria-hidden="true">
	<svg viewBox="-220 -60 440 120" width="440" height="120">
		{#each bars as bar, i (i)}
			{#each [-1, 1] as side (side)}
				<line
					x1={side * bar.offset}
					x2={side * bar.offset}
					y1={-bar.height / 2}
					y2={bar.height / 2}
					class={{ lit: i < lit * count }}
					style:--fade={bar.fade}
					style:--delay={`${i * 70}ms`}
				/>
			{/each}
		{/each}
	</svg>
	<img src={logo} alt="" width="96" height="96" />
</div>

<style>
	.update-mark {
		position: relative;
		display: grid;
		width: 96px;
		height: 96px;
		place-items: center;
	}
	svg {
		position: absolute;
		top: 50%;
		left: 50%;
		max-width: none;
		overflow: visible;
		translate: -50% -50%;
	}
	img {
		position: relative;
		filter: drop-shadow(0 8px 20px color-mix(in srgb, var(--accent) 26%, transparent));
	}
	line {
		stroke: var(--mark-tone, var(--accent));
		stroke-linecap: round;
		stroke-width: 3;
		opacity: calc(var(--fade) * 0.24);
		transition:
			opacity 0.5s var(--delay),
			stroke 0.5s;
	}
	.lit {
		opacity: calc(0.25 + var(--fade) * 0.75);
	}
	.playing line {
		animation: sound 1.1s var(--delay) ease-in-out infinite alternate;
	}
	@keyframes sound {
		from {
			transform: scaleY(0.55);
		}
		to {
			transform: scaleY(1.2);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.playing line {
			animation: none;
		}
		line {
			transition: none;
		}
	}
</style>
