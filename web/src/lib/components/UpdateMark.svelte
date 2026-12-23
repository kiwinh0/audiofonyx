<script lang="ts">
	// The mark of Audiofonyx in pieces that move: the pulse beats, and the sound
	// bars open to both sides and light up in that order.
	let { lit = 0, playing = false }: { lit?: number; playing?: boolean } = $props();

	const id = $props.id();
	const count = 18;
	const bars = Array.from({ length: count }, (_, i) => ({
		offset: 64 + i * 9,
		height: 10 + 58 * Math.abs(Math.sin(i * 0.92 + 0.7) * Math.cos(i * 0.31)) * (1 - i / 26),
		fade: 1 - i / count
	}));
</script>

<div class={['update-mark', playing && 'playing']} aria-hidden="true">
	<svg class="bars" viewBox="-220 -60 440 120" width="440" height="120">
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
	<span class="ring"></span>
	<span class="ring--late ring"></span>
	<svg class="logo" viewBox="0 0 128 128" width="96" height="96">
		<defs>
			<linearGradient {id} x1="0" y1="0" x2="1" y2="1">
				<stop class="from" />
				<stop class="to" offset="1" />
			</linearGradient>
		</defs>
		<rect x="8" y="8" width="112" height="112" rx="30" fill="url(#{id})" />
		<path class="rest" d="M25 64H38L48 42L61 88L74 40L84 64H103" />
		<path class="pulse" pathLength="100" d="M25 64H38L48 42L61 88L74 40L84 64H103" />
	</svg>
</div>

<style>
	.update-mark {
		--tone: var(--mark-tone, var(--accent));
		position: relative;
		display: grid;
		width: 96px;
		height: 96px;
		place-items: center;
	}
	.bars {
		position: absolute;
		top: 50%;
		left: 50%;
		max-width: none;
		overflow: visible;
		translate: -50% -50%;
	}
	.logo {
		position: relative;
		filter: drop-shadow(0 8px 22px color-mix(in srgb, var(--tone) 34%, transparent));
	}
	.from {
		stop-color: var(--logo-from);
	}
	.to {
		stop-color: var(--logo-to);
	}
	path {
		fill: none;
		stroke: var(--logo-tone, var(--logo-pulse));
		stroke-linecap: round;
		stroke-linejoin: round;
		stroke-width: 8;
		transition: stroke 0.5s;
	}
	.rest {
		opacity: 0;
		transition: opacity 0.4s;
	}
	.pulse {
		stroke-dasharray: 100;
		animation: draw 0.9s 0.1s cubic-bezier(0.16, 1, 0.3, 1) backwards;
	}
	@keyframes draw {
		from {
			stroke-dashoffset: 100;
		}
	}
	.playing .rest {
		opacity: 0.25;
	}
	.playing .pulse {
		stroke-dasharray: 34 100;
		animation: beat 1.5s linear infinite;
	}
	@keyframes beat {
		from {
			stroke-dashoffset: 34;
		}
		to {
			stroke-dashoffset: -100;
		}
	}
	.ring {
		position: absolute;
		inset: 6px;
		border: 2px solid var(--tone);
		border-radius: 24px;
		opacity: 0;
	}
	.playing .ring {
		animation: ring 2.4s ease-out infinite;
	}
	.playing .ring--late {
		animation-delay: 1.2s;
	}
	@keyframes ring {
		from {
			opacity: 0.55;
		}
		to {
			opacity: 0;
			transform: scale(1.75);
		}
	}
	line {
		stroke: var(--tone);
		stroke-linecap: round;
		stroke-width: 3.5;
		opacity: calc(var(--fade) * 0.24);
		transition:
			opacity 0.5s var(--delay),
			stroke 0.5s;
	}
	.lit {
		opacity: calc(0.3 + var(--fade) * 0.7);
	}
	.playing line {
		animation: sound 0.9s var(--delay) ease-in-out infinite alternate;
	}
	@keyframes sound {
		from {
			transform: scaleY(0.4);
		}
		to {
			transform: scaleY(1.25);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.pulse,
		.playing .pulse,
		.playing .ring,
		.playing line {
			animation: none;
		}
		.playing .pulse {
			stroke-dasharray: 100;
		}
		line {
			transition: none;
		}
	}
</style>
