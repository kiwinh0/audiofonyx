<script lang="ts">
	import { onMount } from 'svelte';
	import { renderWelcomeVignette } from '#lib/welcome-vignette-render.js';

	let scene = $state<SVGSVGElement>();
	onMount(() => (scene ? renderWelcomeVignette(scene) : undefined));
</script>

<div class="vignette">
	<svg
		bind:this={scene}
		class="scene"
		viewBox="0 0 360 236"
		fill="none"
		xmlns="http://www.w3.org/2000/svg"
		aria-hidden="true"
		focusable="false"
	>
		<defs>
			<radialGradient id="welcome-shadow">
				<stop class="shadow-stop" stop-opacity=".6" />
				<stop class="shadow-stop" offset=".3" stop-opacity=".44" />
				<stop class="shadow-stop" offset=".6" stop-opacity=".17" />
				<stop class="shadow-stop" offset=".82" stop-opacity=".045" />
				<stop class="shadow-stop" offset="1" stop-opacity="0" />
			</radialGradient>
			<radialGradient id="welcome-light">
				<stop class="light-stop" stop-opacity=".5" />
				<stop class="light-stop" offset=".25" stop-opacity=".34" />
				<stop class="light-stop" offset=".55" stop-opacity=".13" />
				<stop class="light-stop" offset=".8" stop-opacity=".03" />
				<stop class="light-stop" offset="1" stop-opacity="0" />
			</radialGradient>
			<!-- In drawing units, so a sleeve and the torso beside it share the same shading. -->
			<linearGradient
				id="welcome-cloth"
				gradientUnits="userSpaceOnUse"
				x1="158"
				y1="84"
				x2="172"
				y2="146"
			>
				<stop class="cloth-light" />
				<stop offset="1" class="cloth-shade" />
			</linearGradient>
			<linearGradient
				id="welcome-pants"
				gradientUnits="userSpaceOnUse"
				x1="160"
				y1="134"
				x2="172"
				y2="196"
			>
				<stop class="pants-light" />
				<stop offset="1" class="pants-shade" />
			</linearGradient>
			<linearGradient
				id="welcome-ground"
				gradientUnits="userSpaceOnUse"
				x1="36"
				y1="0"
				x2="324"
				y2="0"
			>
				<stop class="ground-stop" stop-opacity="0" />
				<stop class="ground-stop" offset=".2" />
				<stop class="ground-stop" offset=".8" />
				<stop class="ground-stop" offset="1" stop-opacity="0" />
			</linearGradient>
			<linearGradient id="welcome-edge-fade" gradientUnits="userSpaceOnUse" x1="8" x2="352">
				<stop stop-color="#fff" stop-opacity="0" />
				<stop offset=".24" stop-color="#fff" />
				<stop offset=".76" stop-color="#fff" />
				<stop offset="1" stop-color="#fff" stop-opacity="0" />
			</linearGradient>
			<mask id="welcome-edges" maskUnits="userSpaceOnUse" x="0" y="30" width="360" height="190">
				<path d="M0 30h360v190H0Z" fill="url(#welcome-edge-fade)" />
			</mask>
		</defs>

		<!-- Shared stage, stool, and speaker anchor the motion. -->
		<ellipse class="light floor-light" cx="180" cy="203" rx="150" ry="17" />
		<path class="ground" d="M36 202h288" />
		<path class="ground accent-ground" d="M95 202h78m66 0h42" />
		<g data-part="home">
			<g class="furniture">
				<ellipse class="contact" cx="140" cy="200" rx="40" ry="5" />
				<path
					class="chair-back"
					d="M116 159c-4-8-7-24-8-34-.4-4 3-6.500 6.500-5.500l4 1.100c2.300.8 3.200 2 3.700 4.700l5 29.700Z"
				/>
				<path d="m122 163-5 36m42-36 5 36m-44-13h41" />
				<path
					class="chair-seat"
					d="M117 158c6-2.500 26-3 40-2.300l8 .8c2.600.6 3.300 3.400 1.400 5l-6 3.500-42 .8c-4-.8-5.600-5-1.400-7.800Z"
				/>
			</g>

			<g class="speaker">
				<circle class="light" data-part="speaker-glow" opacity=".35" cx="271" cy="166" r="56" />
				<ellipse class="contact" cx="272" cy="200" rx="37" ry="5.5" />
				<path class="speaker-edge" d="M288 131l7 3q4 2 4 7v45q0 6-5 8l-5 1Z" />
				<rect x="248" y="130" width="46" height="65" rx="8" class="speaker-case" />
				<path class="speaker-line" d="M254 195v4m34-4v4m-32-53h30" />
				<circle cx="271" cy="168" r="13.8" class="speaker-driver" />
				<g data-part="speaker-cone">
					<circle cx="271" cy="168" r="10.9" class="speaker-ring" />
					<circle cx="271" cy="168" r="4.8" class="speaker-center" />
				</g>
				<path class="speaker-highlight" d="M263 164a9 9 0 0 1 4-4m-9 24h26m-26 3h26" />
				<circle cx="257.5" cy="137.5" r="2.1" class="speaker-ring" />
				<circle cx="285" cy="137.5" r="1.45" class="record-light" />
			</g>
			<path class="speaker-wave" data-part="wave-near" opacity="0" d="M241 156c-7 6-7 20 0 26" />
			<path class="speaker-wave" data-part="wave-far" opacity="0" d="M234 150c-12 9-12 29 0 38" />
			<g class="note note-second">
				<path d="M267 110V98c1.5 2 4 2.5 6 4.5" />
				<ellipse cx="264" cy="110.4" rx="3.2" ry="2.3" transform="rotate(-16 264 110.4)" />
			</g>
		</g>

		{#snippet lamp(x: number)}
			<g transform="translate({x - 279} 0)">
				<circle class="light" cx="279" cy="104" r="36" />
				<ellipse class="light" cx="279" cy="201" rx="46" ry="9" />
				<ellipse class="contact" cx="305" cy="200" rx="18" ry="4" />
				<path class="street-detail" d="M305 194V106c0-9-7-15-16-15h-7" />
				<path class="lamp-shade" d="M281 90c-3 0-5 2-6 4l-3 4h15l-2-4c-1-2-2-3-4-4Z" />
				<path class="lamp-glass" d="m274 98 1.4 5h8l1.6-5Z" />
				<path class="lamp-base" d="M302 188h6l1 7 3 2h-14l3-2Z" />
			</g>
		{/snippet}
		{#snippet tree(x: number, scale: number)}
			<g transform="translate({x} 199) scale({scale}) translate(-106 -199)">
				<ellipse class="contact" cx="106" cy="199.5" rx="30" ry="4.5" />
				<path
					class="street-detail"
					d="M104.5 196c1-11 0-22 1-41m0 22-9-13m9 8 10-12m-10 5 1-12m-9 43h16"
				/>
				<path
					class="tree"
					d="M88 166c-6-2-9-7-6-12-4-7 0-13 6-15 0-7 6-11 13-9 3-7 11-7 15-2 7 0 12 4 12 11 7 3 10 10 6 16 1 7-5 12-11 11-6 4-11 4-16 .2-6 3.8-13 4-19-.2Z"
				/>
				<path class="tree-branch" d="M106 173v-26m0 19-9-11m9 7 9-11m-9 6 1-8" />
				<path class="tree-detail" d="M90 148c1-3 3-4 5-4m17-10c2 0 3 1 4 3m5 21c3-1 5-3 6-6" />
			</g>
		{/snippet}

		<!-- The street goes by behind the walk and fades at both ends. -->
		<g mask="url(#welcome-edges)">
			<g data-part="street" opacity="0">
				<g class="skyline" data-part="far-plane">
					<path
						d="M20 201v-44h26v-13h22v57m0-34h30v34m0-52 16-11 16 11v52m0-29h34v29m0-62h24v62m0-40h30v40m0-56 14-9 14 9v56m0-31h36v31m0-59h22v59m0-38h34v38m0-50h28v50"
					/>
					<path
						class="windows"
						d="M54 153h3m5 0h3m-11 10h3m17 12h3m9 0h3m16-19h3m-3 12h3m30 9h3m9 0h3m19-34h3m6 0h3m-12 11h3m6 11h3m16 10h3m8 0h3m22-22h3m-3 12h3m22 13h3m12 0h3m23-34h3m-3 12h3m19 15h3m10 0h3m22-18h3m6 0h3"
					/>
				</g>
				<g data-part="near-plane">
					{@render tree(96, 1)}
					{@render lamp(262)}
					{@render tree(366, 0.86)}
					{@render tree(438, 1.08)}
					{@render lamp(536)}
					{@render tree(610, 0.94)}
					<path class="pavement" d="M0 207h660" />
				</g>
			</g>
		</g>

		{#snippet headAndCollar(character: string)}
			<path
				class="neck-fill"
				data-part={character + '-neck-fill'}
				d="M155 92 166 94Q165 99 166 104Q161 107 156 104Q157 98 155 92Z"
			/>
			<path
				class="neck-outline"
				data-part={character + '-neck-outline'}
				d="M155 92Q157 98 156 104M166 94Q165 99 166 104"
			/>
			<g class="vignette-head" data-part={character + '-head'}>
				<path
					class="head-fill"
					d="M155 92c-5-4-8-10-8-16 .2-8 6-14 14-14 8 0 13 5 14 12l1 4 3 4c.5 1-.3 2-1.6 2H175l-.4 3c-.5 4-3 6-8.6 7l-4 1Z"
				/>
				<path
					class="head-outline"
					d="M155 92c-5-4-8-10-8-16 .2-8 6-14 14-14 8 0 13 5 14 12l1 4 3 4c.5 1-.3 2-1.6 2H175l-.4 3c-.5 4-3 6-8.6 7"
				/>
				<path
					class="hair"
					d="M143 79c-1-7 0-13 5-17 4-4 11-6 18-3 6 2 10 6 10 10-4 0-8-2-10-3-2 6-7 8-11 9v8l-9 2-3-6Z"
				/>
				<path class="seam" d="M169.5 76.8h1.7m-.3 11.6h2.5" />
				<g class="home-ear">
					<path class="head-fill" d="M152.2 79.6c-2.6-1.6-4.3.2-3.7 2.8.4 2.3 1.8 4 3.8 3.5Z" />
					<path
						class="seam"
						d="M152.2 79.6c-2.6-1.6-4.3.2-3.7 2.8.4 2.3 1.8 4 3.8 3.5m-2.2-4.4 1.3.7"
					/>
				</g>
				<g data-part="headphones" opacity="0">
					<path class="headband" d="M145 83v-8a17 17 0 0 1 32-8" />
					<rect x="142" y="78" width="8" height="12" rx="3" class="earcup" />
				</g>
			</g>
		{/snippet}

		{#snippet leg(name: string, rear: boolean)}
			<path class={rear ? 'pants-back' : 'pants'} data-part={name + '-limb'} />
			<path class="seam" data-part={name + '-seam'} />
			<g data-part={name + '-shoe'}>
				<path class="shoe" d="M-5-3h10l4 4 6 1c3 0 5 2 4 4H-5c-2-1-2-3-1-5Z" />
				<path class="sole" d="M-5 4h23" />
			</g>
		{/snippet}
		{#snippet arm(name: string)}
			<path class="sleeve-fill" data-part={name + '-limb'} />
			<path class="sleeve-outline" data-part={name + '-contour'} />
			<path
				class="skin"
				data-part={name + '-hand'}
				d="M-2.6-1.6h5l.8 3 .1 4c0 1.5-2 2.4-3 1.4l-.6-1.3c-.9 1.2-2.7.7-2.8-.9l.1-3.8Z"
			/>
		{/snippet}

		<!-- One jointed character: every pose moves these same parts. -->
		<g class="pose">
			<ellipse class="contact" data-part="hero-shadow" cx="174" cy="200" rx="44" ry="5.5" />
			{@render arm('far-arm')}
			<path class="shoulder-contour" data-part="far-arm-shoulder" />
			<g class="far-side">
				{@render leg('far-leg', true)}
			</g>
			{@render leg('near-leg', false)}
			<g data-part="hero-torso">
				<!-- The outer edge and its cloth are one contour, with the
				     ribcage falling smoothly from collar to hem. -->
				<path
					class="jacket walk-jacket"
					d="M165 86.8C160.8 88.2 155 89.2 152.7 93.8C151.5 98.4 153.7 109 154.5 117.1L156.5 139C165 140.6 179.4 139.3 186.2 134.2L184.1 111.2C183.6 105.5 185.3 100.2 185.8 96.6C186.8 91.8 181 88.4 176.7 86.6Q171.5 84.9 165 86.8Z"
				/>
				<path
					class="shirt"
					d="M169.5 86.1q3.5-.9 7.2.5c2.8 6.4 4.9 14.6 5.7 23.8l1.5 23.5q-5 2.5-10.9 3.3l-3.5-22.8q-1.8-12.4 0-28.3Z"
				/>
				<path class="seam" d="m173.8 115 2.7 12" />
			</g>
			{@render arm('near-arm')}
			{@render headAndCollar('hero')}
		</g>

		<g class="note note-first">
			<path d="M232 66V52l10-3v14m-10-8 10-3" />
			<ellipse cx="229" cy="66.7" rx="3.3" ry="2.35" transform="rotate(-16 229 66.7)" />
			<ellipse cx="239" cy="64.1" rx="3.3" ry="2.35" transform="rotate(-16 239 64.1)" />
		</g>
		<g class="note note-third">
			<path d="M110 80V70c1.2 1.8 3.3 2 5 3.5" />
			<ellipse cx="107.4" cy="80.3" rx="2.8" ry="2" transform="rotate(-16 107.4 80.3)" />
		</g>
	</svg>
</div>

<style>
	.vignette {
		--pace: 9.6s;
		--story-ink: color-mix(in srgb, var(--ink) 82%, var(--surface));
		--story-soft: color-mix(in srgb, var(--ink) 48%, var(--surface));
		--story-mint: color-mix(in srgb, var(--accent) 84%, var(--ink));
		--story-wash: color-mix(in srgb, var(--accent) 16%, var(--surface));
		--story-skin: color-mix(in srgb, #bba899 17%, var(--surface));
		--story-shadow: color-mix(in srgb, var(--ink) 55%, transparent);
		--story-glow: 13%;
		--story-light: color-mix(in srgb, var(--accent) 48%, transparent);
		--story-fabric-back: color-mix(in srgb, var(--ink) 19%, var(--surface));
		position: relative;
		isolation: isolate;
		display: grid;
		width: min(calc(100% - 2.5rem), 17rem);
		margin: 0.6rem auto 1.15rem;
		place-items: center;
	}
	.vignette::before {
		content: '';
		position: absolute;
		z-index: -1;
		inset: -12% -9% -10%;
		background: color-mix(in srgb, var(--accent) var(--story-glow), transparent);
		/* The light dies out well inside its box, and a fine grain hides the
		   steps that a faint gradient shows on a dark card. */
		mask-image:
			radial-gradient(
				closest-side at 50% 54%,
				#000,
				rgb(0 0 0 / 0.82) 20%,
				rgb(0 0 0 / 0.5) 42%,
				rgb(0 0 0 / 0.2) 64%,
				rgb(0 0 0 / 0.05) 83%,
				transparent
			),
			url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='160' height='160'%3E%3Cfilter id='g'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='.9' numOctaves='1' stitchTiles='stitch'/%3E%3CfeColorMatrix values='0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 .45 0 0 0 .68'/%3E%3C/filter%3E%3Crect width='160' height='160' filter='url(%23g)'/%3E%3C/svg%3E");
		mask-composite: intersect;
	}
	/* Shadows are darker than the card, and the light carries the depth. */
	:global(html[data-theme='dark']) .vignette {
		--story-shadow: #000;
		--story-glow: 19%;
		--story-light: var(--accent);
		--story-wash: color-mix(in srgb, var(--accent) 21%, var(--surface));
		--story-skin: color-mix(in srgb, #d8b9a4 30%, var(--surface));
	}
	.shadow-stop {
		stop-color: var(--story-shadow);
	}
	.light-stop {
		stop-color: var(--story-light);
	}
	.cloth-light {
		stop-color: color-mix(in srgb, var(--accent) 36%, var(--surface));
	}
	.cloth-shade {
		stop-color: color-mix(in srgb, var(--accent) 13%, var(--surface));
	}
	.pants-light {
		stop-color: color-mix(in srgb, var(--ink) 21%, var(--surface));
	}
	.pants-shade {
		stop-color: color-mix(in srgb, var(--ink) 9%, var(--surface));
	}
	.ground-stop {
		stop-color: color-mix(in srgb, var(--accent) 30%, var(--line-strong, var(--line)));
	}
	.light {
		fill: url(#welcome-light);
	}
	.floor-light {
		opacity: 0.42;
	}
	.scene {
		display: block;
		width: 100%;
		height: auto;
		overflow: visible;
	}
	.scene path,
	.scene rect,
	.scene circle,
	.scene ellipse {
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.ground {
		stroke: url(#welcome-ground);
		stroke-width: 1.2;
	}
	.accent-ground {
		stroke: color-mix(in srgb, var(--accent) 43%, var(--line));
	}
	.furniture {
		stroke: var(--story-soft);
		stroke-width: 1.55;
	}
	.furniture path:nth-child(2) {
		fill: var(--story-wash);
	}
	.speaker-case {
		fill: var(--surface);
		stroke: var(--story-ink);
		stroke-width: 1.7;
	}
	.speaker-line {
		stroke: var(--story-soft);
		stroke-width: 1.2;
	}
	.speaker-edge {
		fill: var(--story-wash);
		stroke: var(--story-soft);
		stroke-width: 1.1;
	}
	.speaker-ring {
		stroke: var(--story-soft);
		stroke-width: 1;
	}
	.speaker-highlight {
		stroke: var(--story-soft);
		stroke-width: 0.85;
	}
	.speaker-driver {
		fill: var(--story-wash);
		stroke: var(--story-soft);
		stroke-width: 1.5;
	}
	.speaker-center {
		fill: var(--surface);
		stroke: var(--story-mint);
		stroke-width: 1.4;
	}
	.record-light {
		fill: var(--story-mint);
	}
	.speaker-wave {
		stroke: var(--story-mint);
		stroke-width: 1.25;
	}
	.skyline {
		stroke: color-mix(in srgb, var(--ink) 15%, var(--surface));
		stroke-width: 1.1;
	}
	.skyline .windows {
		stroke: color-mix(in srgb, var(--accent) 38%, var(--surface));
		stroke-width: 1.8;
	}
	.pavement {
		stroke: color-mix(in srgb, var(--ink) 26%, var(--surface));
		stroke-width: 1.2;
		stroke-dasharray: 13 27;
	}
	.pose path,
	.skin,
	.hair {
		stroke: var(--story-ink);
		stroke-width: 1.55;
	}
	.pose .walk-jacket {
		stroke-width: 1.38;
	}
	.jacket {
		fill: url(#welcome-cloth);
	}
	.shirt {
		fill: var(--surface);
	}
	.skin {
		fill: var(--story-skin);
	}
	.pose .sleeve-fill {
		fill: url(#welcome-cloth);
		stroke: none;
	}
	.pose .shoulder-contour {
		fill: none;
		stroke: var(--story-ink);
		stroke-width: 1.38;
	}
	.pose .sleeve-outline {
		fill: none;
		stroke: var(--story-ink);
		stroke-width: 1.38;
	}
	.neck-fill,
	.head-fill {
		fill: var(--story-skin);
	}
	.neck-outline,
	.head-outline {
		stroke: var(--story-ink);
		stroke-width: 1.42;
	}

	.pants {
		fill: url(#welcome-pants);
	}
	.pants-back {
		fill: var(--story-fabric-back);
	}
	.far-side .pants-back {
		stroke: var(--story-soft);
	}
	.shoe,
	.hair {
		fill: color-mix(in srgb, var(--ink) 25%, var(--surface));
	}
	.seam,
	.pose .seam {
		stroke: var(--story-soft);
		stroke-width: 0.95;
	}
	.pose .sole {
		stroke: var(--story-soft);
		stroke-width: 0.75;
	}
	.contact {
		fill: url(#welcome-shadow);
		stroke: none;
	}
	.headband {
		stroke: var(--story-mint);
		stroke-width: 2.3;
	}
	.earcup {
		stroke: var(--story-ink);
		fill: var(--story-wash);
		stroke-width: 1.45;
	}

	.note {
		stroke: var(--story-mint);
		stroke-width: 1.35;
		transform-box: fill-box;
		transform-origin: center;
	}
	.note ellipse {
		fill: var(--story-mint);
		stroke: none;
	}
	.note-first {
		animation: rise-note calc(var(--pace) / 2) ease-in-out infinite;
	}
	.note-second {
		--note: 0.72;
		animation: rise-note calc(var(--pace) / 2) -1.7s ease-in-out infinite;
	}
	.note-third {
		--note: 0.52;
		--from: 5px;
		animation: rise-note calc(var(--pace) / 2) -3.4s ease-in-out infinite;
	}

	.chair-back {
		fill: color-mix(in srgb, var(--accent) 10%, var(--surface));
	}
	.chair-seat {
		fill: var(--story-wash);
	}
	.lamp-shade,
	.lamp-base {
		fill: var(--surface);
		stroke: var(--story-soft);
		stroke-width: 1.25;
	}
	.lamp-glass {
		fill: var(--story-wash);
		stroke: var(--story-soft);
		stroke-width: 1;
	}
	.street-detail {
		stroke: var(--story-soft);
		stroke-width: 1.35;
	}
	.tree {
		fill: var(--story-wash);
		stroke: var(--story-soft);
		stroke-width: 1.15;
	}
	.tree-branch {
		stroke: var(--story-soft);
		stroke-width: 1.05;
	}
	.tree-detail {
		stroke: color-mix(in srgb, var(--accent) 45%, var(--line));
		stroke-width: 0.95;
	}

	/* A note is invisible when it goes back to the start, so it never jumps. */
	@keyframes rise-note {
		0% {
			opacity: 0;
			transform: translate(var(--from, -5px), 15px) rotate(-5deg) scale(0.86);
		}
		24% {
			opacity: var(--note, 0.85);
		}
		50% {
			transform: translate(4px, -1px) rotate(3deg);
		}
		72% {
			opacity: var(--note, 0.85);
		}
		100% {
			opacity: 0;
			transform: translate(-3px, -17px) rotate(-3deg);
		}
	}
	@media (min-width: 640px) {
		.vignette {
			width: min(100%, 20rem);
			margin: 0.35rem auto;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.note {
			animation: none;
			opacity: 0.72;
		}
	}
</style>
