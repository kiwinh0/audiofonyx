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
		</defs>

		<!-- Shared stage, stool, and speaker anchor the motion. -->
		<ellipse class="light floor-light" cx="180" cy="203" rx="150" ry="17" />
		<path class="ground" d="M36 202h288" />
		<path class="ground accent-ground" d="M95 202h78m66 0h42" />
		<g class="home">
			<g class="furniture">
				<ellipse class="contact" cx="133" cy="200" rx="42" ry="5" />
				<path
					class="chair-back"
					d="M108 151c-5-7-8-24-9-33-.5-4 3-7 6.5-6l4.8 1.3c2 1 3 2 3.5 5l5 23Z"
				/>
				<path d="m110 117 8 25m-13-24 8 23" />
				<path
					class="chair-seat"
					d="M110 146c6-3 31-4 48-3l11 1c2 1 3 4 1 6l-9 5-48 1c-4-1-6-6-3-10Z"
				/>
				<path d="m115 155-8 43m52-43 7 43m-54-16h49m-46 13-9 3m55-3 7 3m-54-46 14 1 35-2" />
			</g>

			<g class="speaker">
				<circle class="light speaker-glow" cx="271" cy="166" r="56" />
				<ellipse class="contact" cx="272" cy="200" rx="37" ry="5.5" />
				<path class="speaker-edge" d="M288 131l7 3q4 2 4 7v45q0 6-5 8l-5 1Z" />
				<rect x="248" y="130" width="46" height="65" rx="8" class="speaker-case" />
				<path class="speaker-line" d="M254 195v4m34-4v4m-32-53h30" />
				<circle cx="271" cy="168" r="13.8" class="speaker-driver" />
				<circle cx="271" cy="168" r="10.9" class="speaker-ring" />
				<circle cx="271" cy="168" r="4.8" class="speaker-center" />
				<path class="speaker-highlight" d="M263 164a9 9 0 0 1 4-4m-9 24h26m-26 3h26" />
				<circle cx="257.5" cy="137.5" r="2.1" class="speaker-ring" />
				<circle cx="285" cy="137.5" r="1.45" class="record-light" />
				<circle cx="271" cy="168" r="10" class="pulse driver-pulse" />
			</g>
			<g class="speaker-wave pulse">
				<path d="M241 156c-7 6-7 20 0 26" />
				<path d="M234 150c-12 9-12 29 0 38" />
			</g>
			<g class="note note-second">
				<path d="M267 110V98c1.5 2 4 2.5 6 4.5" />
				<ellipse cx="264" cy="110.4" rx="3.2" ry="2.3" transform="rotate(-16 264 110.4)" />
			</g>
		</g>

		<!-- Fixed baseline with a tree and lamp in different moving planes. -->
		<g class="outdoors">
			<path class="street" d="M36 202h288" />
			<g data-part="lamp">
				<circle class="light" cx="279" cy="104" r="36" />
				<ellipse class="light" cx="279" cy="201" rx="46" ry="9" />
				<ellipse class="contact" cx="305" cy="200" rx="18" ry="4" />
				<path class="street-detail" d="M305 194V106c0-9-7-15-16-15h-7" />
				<path class="lamp-shade" d="M281 90c-3 0-5 2-6 4l-3 4h15l-2-4c-1-2-2-3-4-4Z" />
				<path class="lamp-glass" d="m274 98 1.4 5h8l1.6-5Z" />
				<path class="lamp-base" d="M302 188h6l1 7 3 2h-14l3-2Z" />
				<path class="street-glow" d="m274 107-3 4m9-4v5m5-5 3 4" />
			</g>
			<g data-part="tree">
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
				{#if character === 'walk'}
					<path class="headband" d="M145 83v-8a17 17 0 0 1 32-8" />
					<rect x="142" y="78" width="8" height="12" rx="3" class="earcup" />
				{:else}
					<g class="home-ear">
						<path class="head-fill" d="M152.2 79.6c-2.6-1.6-4.3.2-3.7 2.8.4 2.3 1.8 4 3.8 3.5Z" />
						<path
							class="seam"
							d="M152.2 79.6c-2.6-1.6-4.3.2-3.7 2.8.4 2.3 1.8 4 3.8 3.5m-2.2-4.4 1.3.7"
						/>
					</g>
				{/if}
			</g>
		{/snippet}

		<!-- The hips stay over the stool and the two shins lead into
			     parallel, forward-facing shoes at the same floor height. -->
		<g class="seated pose">
			<ellipse class="contact" cx="180" cy="200" rx="48" ry="5.5" />
			<path
				class="pants-back"
				d="M140 138c6-3 15-2 23 1l14 7c5 3 6 7 3 13l-15 30-10-2 10-28-25-10Z"
			/>
			<path class="shoe" d="m154 187 11 2 4 3 10 2c3 1 4 3 2 5h-29c-2-1-2-3-1-5Z" />
			<path
				class="pants"
				d="M147 137c8-5 18-3 25 0l22 10c6 3 7 7 5 13l-9 29h-12l7-29-30-10c-9-2-12-6-8-13Z"
			/>
			<path class="seam" d="M162 144c10 3 27 9 29 13l-7 29" />
			<path class="shoe" d="M178 187h12l6 4 9 2c4 1 5 3 3 6h-31c-2 0-3-2-2-4Z" />
			<path class="sole" d="M153 197h27m-3 0h30" />
			<path
				class="jacket"
				data-part="seated-raised-sleeve"
				d="M145 103c6-4 12-5 15-4l9 2c5 2.5 8.3 7 9.5 13.5c2.4-2.2 4.2-5.8 5.5-9.5l6 1c-1.6 8.4-5.3 15.6-9.1 20.1c-2.3 2.6-5.1 4.1-7.9 4.9l-6-10 3 15c-10 7-25 10-38 7-1-15 4-31 13-40Z"
			/>
			<path class="shirt" d="m156 102 8 2 6 31-13 6-7-6 3-24Z" />
			<path class="seam" d="M145 111c-4 3-8 12-9 17-1 3 0 5 4 7l18 5m0-33 1 26" />
			<path class="skin" d="M184 105l-3-7c-1-2 1-3 2-1l4 6 1-5c0-2 2-1 2 1v7Z" />
			<path class="skin" d="M155 137c6-1 11 1 14 4 1 1 0 3-2 3h-11" />
			{@render headAndCollar('seated')}
		</g>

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

		<!-- Jointed shapes, with the hips shifting over the two
			     planted bearings as the shoulders counterturn. -->
		<g class="dance pose">
			<ellipse class="contact" data-part="dance-shadow" cx="177" cy="200" rx="50" ry="5.5" />
			{@render leg('dance-rear-leg', true)}
			{@render leg('dance-front-leg', false)}
			{@render arm('dance-rear-arm')}
			<g data-part="dance-torso">
				<path
					class="jacket-shell"
					d="M151 94q4-6 11-7l5-3q4-1 8 0l5 3q7 1 10 8l-4 16 .3 22q-9 10-29 6l-4-24Z"
				/>
				<path class="jacket-edge" d="M162 87q8-5 17 0m7 20 .3 26q-9 10-29 6l-4-24" />
				<path class="shirt" d="m168 82 8 2 4 27 3 25-16 4-5-16 1-28Z" />
				<path class="seam" d="m156 102-1 8m28-13-3-6m-15 27 6 11" />
			</g>
			{@render arm('dance-front-arm')}
			<path class="shoulder-contour" data-part="dance-rear-arm-shoulder" />
			<path class="shoulder-contour" data-part="dance-front-arm-shoulder" />
			{@render headAndCollar('dance')}
		</g>

		<g class="walk pose">
			<ellipse class="contact" data-part="walk-shadow" cx="175" cy="200" rx="46" ry="5.5" />
			<g class="walk-far-side">
				{@render arm('walk-rear-arm')}
				<path class="shoulder-contour" data-part="walk-rear-arm-shoulder" />
				{@render leg('walk-rear-leg', true)}
			</g>
			{@render leg('walk-front-leg', false)}
			<g data-part="walk-torso">
				<!-- The outer edge and its cloth are one contour, with the
					     ribcage falling smoothly from collar to hem. -->
				<path
					class="jacket walk-jacket"
					data-part="walk-chest-edge"
					d="M165 86.8C160.8 88.2 155 89.2 152.7 93.8C151.5 98.4 153.7 109 154.5 117.1L156.5 139C165 140.6 179.4 139.3 186.2 134.2L184.1 111.2C183.6 105.5 185.3 100.2 185.8 96.6C186.8 91.8 181 88.4 176.7 86.6Q171.5 84.9 165 86.8Z"
				/>
				<path
					class="shirt"
					data-part="walk-shirt-front"
					d="M169.5 86.1q3.5-.9 7.2.5c2.8 6.4 4.9 14.6 5.7 23.8l1.5 23.5q-5 2.5-10.9 3.3l-3.5-22.8q-1.8-12.4 0-28.3Z"
				/>
				<path class="seam" d="m173.8 115 2.7 12" />
			</g>
			{@render arm('walk-front-arm')}
			{@render headAndCollar('walk')}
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
		--pace: 10.4s;
		--story-ink: color-mix(in srgb, var(--ink) 82%, var(--surface));
		--story-soft: color-mix(in srgb, var(--ink) 48%, var(--surface));
		--story-mint: color-mix(in srgb, var(--accent) 84%, var(--ink));
		--story-wash: color-mix(in srgb, var(--accent) 16%, var(--surface));
		--story-skin: color-mix(in srgb, #bba899 17%, var(--surface));
		--story-shadow: color-mix(in srgb, var(--ink) 55%, transparent);
		--story-glow: 13%;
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
		--story-wash: color-mix(in srgb, var(--accent) 21%, var(--surface));
		--story-skin: color-mix(in srgb, #d8b9a4 30%, var(--surface));
	}
	.shadow-stop {
		stop-color: var(--story-shadow);
	}
	.light-stop {
		stop-color: var(--accent);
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
	.speaker-glow {
		opacity: 0.35;
		transform-origin: 271px 166px;
		animation: speaker-glow var(--pace) ease-in-out infinite;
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
	.pulse {
		animation: speaker-beats var(--pace) ease-in-out infinite;
	}
	.driver-pulse {
		stroke: var(--story-mint);
		stroke-width: 1.15;
		transform-origin: 271px 168px;
		opacity: 0;
	}
	.speaker-wave {
		stroke: var(--story-mint);
		stroke-width: 1.25;
		transform-origin: 248px 169px;
		opacity: 0;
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
	.pose .sleeve-fill,
	.pose .jacket-shell {
		fill: url(#welcome-cloth);
		stroke: none;
	}
	.pose .jacket-edge,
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
	.walk-far-side .pants-back {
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
	.seated {
		animation: leave-seat var(--pace) cubic-bezier(0.35, 0, 0.25, 1) infinite;
	}
	.dance {
		opacity: 0;
		transform-origin: 171px 151px;
		animation: dance-step var(--pace) cubic-bezier(0.35, 0, 0.25, 1) infinite;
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
	.home {
		animation: home-scene var(--pace) ease-in-out infinite;
	}
	.outdoors {
		opacity: 0;
		animation: street-scene var(--pace) ease-in-out infinite;
	}
	.street {
		stroke: url(#welcome-ground);
		stroke-width: 1.15;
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
	.street-glow {
		stroke: var(--story-mint);
		stroke-width: 1.05;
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
	.walk {
		opacity: 0;
		animation: walk-across var(--pace) cubic-bezier(0.35, 0, 0.25, 1) infinite;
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
	@keyframes leave-seat {
		0%,
		21%,
		100% {
			opacity: 1;
		}
		30%,
		90% {
			opacity: 0;
		}
	}
	@keyframes dance-step {
		0%,
		24%,
		100% {
			opacity: 0;
		}
		33%,
		54% {
			opacity: 1;
		}
		62% {
			opacity: 0;
		}
	}
	@keyframes home-scene {
		0%,
		51%,
		100% {
			opacity: 1;
		}
		64%,
		87% {
			opacity: 0;
		}
	}
	@keyframes street-scene {
		0%,
		52%,
		100% {
			opacity: 0;
		}
		65%,
		86% {
			opacity: 1;
		}
	}
	@keyframes walk-across {
		0%,
		53%,
		97%,
		100% {
			opacity: 0;
		}
		63%,
		87% {
			opacity: 1;
		}
	}
	@keyframes speaker-glow {
		0%,
		8%,
		25%,
		42%,
		60%,
		100% {
			opacity: 0.3;
			transform: scale(0.94);
		}
		13%,
		30%,
		47% {
			opacity: 0.72;
			transform: scale(1.06);
		}
	}
	@keyframes speaker-beats {
		0%,
		8%,
		25%,
		42%,
		60%,
		100% {
			opacity: 0;
			transform: scale(1.38);
		}
		11%,
		28%,
		45% {
			opacity: 0.6;
			transform: scale(0.74);
		}
		20%,
		37%,
		54% {
			opacity: 0.34;
			transform: scale(1.2);
		}
	}
	@media (min-width: 640px) {
		.vignette {
			width: min(100%, 20rem);
			margin: 0.35rem auto;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.scene * {
			animation: none;
		}
		.seated {
			opacity: 1;
			transform: none;
		}
		.dance,
		.walk,
		.outdoors,
		.driver-pulse {
			display: none;
		}
		.vignette-head,
		.note {
			transform: none;
		}
		.note {
			opacity: 0.72;
		}
		.speaker-wave {
			opacity: 0.48;
		}
	}
</style>
