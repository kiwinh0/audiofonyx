<div class="ready-art" aria-hidden="true">
	<svg
		viewBox="0 0 416 192"
		focusable="false"
		fill="none"
		stroke-linecap="round"
		stroke-linejoin="round"
	>
		<defs>
			<linearGradient id="playdeck-topcoat" x2=".95" y2="1">
				<stop class="coat-light" />
				<stop offset="1" class="coat-shade" />
			</linearGradient>
			<linearGradient id="playdeck-metal" x2="0" y2="1">
				<stop class="metal-light" />
				<stop offset="1" class="metal-shade" />
			</linearGradient>
			<linearGradient id="playdeck-record" x1="0" y1=".15" x2="1" y2=".88">
				<stop class="record-light" />
				<stop offset=".50" class="record-shadow" />
				<stop offset=".81" class="record-light" />
				<stop offset="1" class="record-shadow" />
			</linearGradient>
			<radialGradient id="playdeck-shadow">
				<stop class="ambient-stop" stop-opacity=".42" />
				<stop class="ambient-stop" offset=".45" stop-opacity=".24" />
				<stop class="ambient-stop" offset=".78" stop-opacity=".05" />
				<stop class="ambient-stop" offset="1" stop-opacity="0" />
			</radialGradient>
			<linearGradient id="front-key-cap" x2="0" y2="1">
				<stop class="key-cap-light" />
				<stop offset="1" class="key-cap-dark" />
			</linearGradient>
		</defs>

		<g class="hero-deck" transform="translate(-159 -30) scale(1.34)">
			<ellipse class="ambient" cx="271" cy="161" rx="132" ry="13" />
			<path class="baseline" d="M162 158h218" />

			<!-- Brushed, recessed deck. The concentric spindle and platter
		     sit well within the top face, with a quiet right-side arm bay. -->
			<path
				class="deck-rim"
				d="M187 56h166q10 0 13 10l21 78q3 12-8.5 13.5h-210q-10 0-7.5-11.2l18-80q1.6-8.8 8-10.3Z"
			/>
			<path class="topcoat" d="M188 58h164q9 0 11 8l21 77H164l18-77q1.3-7.4 6-8Z" />
			<path class="deck-inlay" d="M190 61h163q5 0 7 6l20 72H168l16-71q1.2-6.1 6-7Z" />
			<path class="metal-face" d="M163.8 142h220.5l2 5.2q1.8 8.7-7.6 9.5H169q-8.8 0-7-8.9Z" />
			<path class="metal-sheen" d="M168.5 146h209m-202 4.4h199m-186-89h162" />
			<path class="metal-detail" d="M172 156.5v5h17v-5m170 0v5h17v-5" />
			<g transform="translate(12 -7)">
				<ellipse class="platter-rim" cx="251" cy="106" rx="53" ry="34.5" />
				<ellipse class="platter-drums" cx="251" cy="106" rx="49.5" ry="32" />
				<ellipse class="disc-lip" cx="251" cy="106" rx="46" ry="29" />
				<ellipse class="disc" cx="251" cy="104" rx="46" ry="29" />
				<ellipse class="groove" cx="251" cy="104" rx="42.7" ry="26.4" />
				<ellipse class="groove" cx="251" cy="104" rx="39.1" ry="24.2" />
				<ellipse class="groove" cx="251" cy="104" rx="35.5" ry="22" />
				<ellipse class="groove" cx="251" cy="104" rx="32" ry="19.9" />
				<ellipse class="groove" cx="251" cy="104" rx="28.4" ry="17.7" />
				<ellipse class="groove" cx="251" cy="104" rx="25" ry="15.7" />
				<ellipse class="label" cx="251" cy="104" rx="14" ry="9" />
				<g transform="translate(251 104) scale(1 .64)">
					<g class="spin">
						<path class="label-type" d="M-9-5h7m-6 2h3m12 6h2" />
						<circle cx="8" cy="-6" r="1.25" class="label-marker" />
					</g>
				</g>
				<path class="record-sheen" d="M214 94q11-13 34-15m14 47q17-2 26-11" />
				<circle class="hub" cx="251" cy="104" r="2" />
			</g>
			<g transform="translate(12 0)">
				<!-- Parked rest and a fixed pivot. Horizontal swing and vertical
		     cue have independent, successive animations about that pivot. -->
				<ellipse class="pivot-base" cx="328" cy="73" rx="9" ry="7" />
				<path class="rest" d="m330 124 1.8 7 11 .8 2.4-7.3m-10.9 3.3 6 .3" />
				<g class="swing">
					<g class="cue">
						<path
							class="shaft"
							d="M328 73q-4 0-6 7.2l-5.1 17.1q-1.8 6.7-7 9l-20.4 0.6.1 5 21.8-1.1q6.7-1.2 10-10.3l6.5-17q1.5-4.7 3.1-5.1Z"
						/>
						<path class="shaft-light" d="M327 76q-3 .8-4.7 6.5l-4.8 15.3m-6.9 11.3-16 1" />
						<path
							transform="translate(0 -7)"
							class="headshell"
							d="m292.8 113.1-13.8 1.8-1.1 5.4 14.8-1.1Z"
						/>
						<path class="shaft-light" d="m280 109.9 8.2-1" />
						<path class="stylus" d="m280 113.5-1.4 2" />
						<circle cx="278.6" cy="115.6" r=".65" class="stylus-tip" />
					</g>
				</g>
				<circle class="pivot-ring" cx="328" cy="73" r="3" />
			</g>

			<!-- The small cue lever sits beside the pivot, not on the platter. -->
			<path class="cue-lever" d="m348 86 5 6q.9 1.1 2.4.4l2.2-1.6" />
			<circle cx="358" cy="91" r="1.7" class="lever-cap" />

			<!-- The only start control is recessed into the front face. -->
			<g class="front-key">
				<rect x="190" y="144.65" width="38" height="8.3" rx="2.4" class="key-pocket" />
				<g class="key-press">
					<rect x="191.8" y="145.55" width="34.4" height="6.1" rx="1.8" class="key-cap" />
					<path class="key-highlight" d="M194 146.35h29.5" />
					<path class="key-glow" d="M194.5 146.7h28.5" />
				</g>
				<circle cx="233.7" cy="148.8" r="1.65" class="start-led" />
				<path d="M232 151.7h17q5.2 0 10.1-.6" class="panel-flare" />
			</g>

			<g class="note note-first">
				<path d="M243 48V32l11-3v15m-11-8 11-3" />
				<ellipse cx="239.6" cy="48.7" rx="3.8" ry="2.5" transform="rotate(-16 239.6 48.7)" />
				<ellipse cx="250.7" cy="44.7" rx="3.8" ry="2.5" transform="rotate(-16 250.7 44.7)" />
			</g>
			<g class="note note-second">
				<path d="M294 52V39q3.4 2.7 7 3.5" />
				<ellipse cx="290.8" cy="52.5" rx="3.5" ry="2.3" transform="rotate(-16 290.8 52.5)" />
			</g>
			<g class="note note-third">
				<path d="M211 62V50q3 1.5 6 2.8" />
				<ellipse cx="208.2" cy="62.6" rx="3.2" ry="2" transform="rotate(-16 208.2 62.6)" />
			</g>
			<!-- Coordinates map the outlined index tip to the recessed key.
			     The rotation keeps the wrist above the plinth and away from copy. -->
			<g
				class="pointer-anchor"
				transform="translate(209 148.8) rotate(151) scale(.66) translate(-95.5 -90.5)"
			>
				<g class="cursor-travel">
					<path
						class="cursor-shadow"
						d="M95.5 90.5c2-1.3 4.5-.5 5.7 1.4l9.1 13.9c.4-2.1 2.3-3.1 4.2-2.4l4 4.1c1.7-1.2 3.5-.7 5 .6l4.8 5.1c1.6-.7 3.3-.1 4.6 1.4l5.2 6.7q3.7 5.1 1.6 12.2l-2.8 9-16.7 8-9.2-5.8-12-10.2c-2.4-2-2.3-4.1-.1-5.3 1.7-1 3.2-.5 4.7.7l5.6 4.2-14.4-37.1c-1.2-2.4-1.1-5.1.7-6.5Z"
						transform="translate(1.7 2.2)"
					/>
					<path
						class="cursor-hand"
						d="M95.5 90.5c2-1.3 4.5-.5 5.7 1.4l9.1 13.9c.4-2.1 2.3-3.1 4.2-2.4l4 4.1c1.7-1.2 3.5-.7 5 .6l4.8 5.1c1.6-.7 3.3-.1 4.6 1.4l5.2 6.7q3.7 5.1 1.6 12.2l-2.8 9-16.7 8-9.2-5.8-12-10.2c-2.4-2-2.3-4.1-.1-5.3 1.7-1 3.2-.5 4.7.7l5.6 4.2-14.4-37.1c-1.2-2.4-1.1-5.1.7-6.5Z"
					/>
					<path
						class="cursor-cuff"
						d="m115.9 146.4 20.3-10.2q2.1-.7 3.3 1.7l3 5.7q.8 2.3-1.2 3.5l-20.3 9.6q-2 .9-3.2-1.2l-3.6-5.9q-.8-2.2 1.7-3.2Z"
					/>
					<path class="cursor-cuff-line" d="m118.8 149.7 18.1-9m-17.5 10 1.6 2.7" />
					<path
						class="cursor-fold"
						d="M110.4 106.3q3.4 5 5.4 10.2m2.8-8.8 4 6.3m5.7-.8 4.5 5.8m-23.6 14.8q4 2.3 5.5 5"
					/>
				</g>
			</g>
		</g>
	</svg>
</div>

<style>
	.ready-art {
		margin-inline: auto;
		width: min(100%, 25.5rem);
	}
	svg {
		display: block;
		width: 100%;
		overflow: visible;
	}
	.ambient {
		fill: url(#playdeck-shadow);
	}
	.ambient-stop {
		stop-color: var(--accent);
	}
	.baseline {
		stroke: var(--line);
		stroke-width: 1;
	}
	.key-pocket {
		fill: color-mix(in srgb, var(--ink) 83%, var(--muted));
		stroke: var(--ink);
		stroke-width: 1;
	}
	.key-cap {
		fill: url(#front-key-cap);
		stroke: var(--ink);
		stroke-width: 0.7;
	}
	.key-cap-light {
		stop-color: color-mix(in srgb, var(--muted) 24%, var(--surface));
	}
	.key-cap-dark {
		stop-color: color-mix(in srgb, var(--ink) 39%, var(--surface));
	}
	.key-highlight {
		stroke: var(--surface);
		stroke-width: 0.65;
		opacity: 0.73;
	}
	.key-glow,
	.panel-flare {
		stroke: var(--accent);
		stroke-width: 0.8;
	}
	.start-led {
		fill: var(--accent);
		stroke: color-mix(in srgb, var(--accent) 64%, var(--surface));
		stroke-width: 0.45;
	}

	.cursor-shadow {
		fill: var(--ink);
		opacity: 0.16;
	}
	.cursor-hand {
		fill: var(--surface);
		stroke: color-mix(in srgb, var(--ink) 87%, var(--muted));
		stroke-width: 1.7;
	}
	.cursor-cuff {
		fill: color-mix(in srgb, var(--accent) 24%, var(--surface));
		stroke: var(--ink);
		stroke-width: 1.55;
	}
	.cursor-cuff-line,
	.cursor-fold {
		stroke: var(--muted);
		stroke-width: 0.78;
	}

	.deck-rim,
	.metal-face,
	.pivot-base,
	.headshell {
		stroke: var(--ink);
		stroke-width: 1.4;
	}
	.deck-rim,
	.pivot-base,
	.headshell {
		fill: var(--surface);
	}
	.topcoat {
		fill: url(#playdeck-topcoat);
	}
	.coat-light {
		stop-color: var(--surface);
	}
	.coat-shade {
		stop-color: color-mix(in srgb, var(--muted) 14%, var(--surface));
	}
	.metal-face {
		fill: url(#playdeck-metal);
	}
	.metal-light {
		stop-color: color-mix(in srgb, var(--muted) 29%, var(--surface));
	}
	.metal-shade {
		stop-color: color-mix(in srgb, var(--ink) 65%, var(--surface));
	}
	.metal-sheen,
	.shaft-light {
		stroke: var(--surface);
		stroke-width: 0.9;
		opacity: 0.72;
	}
	.metal-detail,
	.stylus {
		fill: var(--ink);
		stroke: var(--ink);
		stroke-width: 1;
	}
	.deck-inlay {
		stroke: color-mix(in srgb, var(--muted) 32%, var(--surface));
		stroke-width: 0.7;
	}
	.cue-lever {
		stroke: var(--ink);
		stroke-width: 1.15;
	}
	.lever-cap {
		fill: color-mix(in srgb, var(--muted) 23%, var(--surface));
		stroke: var(--muted);
		stroke-width: 0.75;
	}
	.platter-rim {
		fill: color-mix(in srgb, var(--muted) 27%, var(--surface));
		stroke: var(--muted);
		stroke-width: 1;
	}
	.platter-drums {
		stroke: var(--surface);
		stroke-width: 1.6;
		stroke-dasharray: 1.2 2.1;
		opacity: 0.8;
	}
	.disc-lip {
		fill: var(--ink);
	}
	.disc {
		fill: url(#playdeck-record);
		stroke: var(--ink);
		stroke-width: 1.15;
	}
	.record-light {
		stop-color: color-mix(in srgb, var(--ink) 78%, var(--muted));
	}
	.record-shadow {
		stop-color: var(--ink);
	}
	.groove,
	.record-sheen {
		stroke: var(--surface);
		stroke-width: 0.75;
		opacity: 0.26;
	}
	.record-sheen {
		opacity: 0.63;
	}
	.label {
		fill: color-mix(in srgb, var(--accent) 24%, var(--surface));
	}
	.label-type,
	.rest {
		stroke: var(--muted);
		stroke-width: 1.05;
	}
	.label-marker,
	.stylus-tip {
		fill: var(--accent);
	}
	.hub,
	.pivot-ring {
		fill: var(--surface);
		stroke: var(--ink);
		stroke-width: 1.2;
	}
	.shaft {
		fill: color-mix(in srgb, var(--muted) 46%, var(--surface));
		stroke: var(--ink);
		stroke-width: 1.35;
	}
	.note {
		stroke: var(--accent);
		stroke-width: 1.65;
	}
	.note ellipse {
		fill: var(--accent);
		stroke: none;
	}

	/* The record stays black and the metal stays quiet on a dark card. */
	:global(html[data-theme='dark']) .ready-art {
		--deck-edge: color-mix(in srgb, var(--ink) 72%, var(--surface));
		.record-light {
			stop-color: #43474d;
		}
		.record-shadow {
			stop-color: #0c0d0f;
		}
		.disc-lip {
			fill: #050607;
		}
		.disc {
			stroke: color-mix(in srgb, var(--ink) 45%, var(--surface));
		}
		.groove {
			stroke: var(--ink);
			opacity: 0.15;
		}
		.record-sheen {
			stroke: var(--ink);
			opacity: 0.42;
		}
		.deck-rim,
		.metal-face,
		.pivot-base,
		.headshell,
		.hub,
		.pivot-ring,
		.shaft {
			stroke: var(--deck-edge);
		}
		.metal-light {
			stop-color: color-mix(in srgb, var(--ink) 34%, var(--surface));
		}
		.metal-shade {
			stop-color: color-mix(in srgb, var(--ink) 13%, var(--surface));
		}
		.metal-detail {
			fill: color-mix(in srgb, var(--ink) 30%, var(--surface));
			stroke: var(--deck-edge);
		}
		.key-pocket {
			fill: #0c0d0f;
			stroke: var(--deck-edge);
		}
		.cursor-shadow {
			fill: #000;
			opacity: 0.45;
		}
	}

	.key-press {
		transform-origin: 209px 148.8px;
		animation: press-key 2.7s 1 both;
	}
	.key-glow,
	.start-led {
		animation: light-key 2.7s 1 both;
	}
	.panel-flare {
		animation: reflect-key 2.7s 1 both;
	}

	.cursor-travel {
		transform-origin: 95.5px 90.5px;
		animation: point-and-click 2.7s 1 both;
	}
	.swing,
	.cue {
		transform-origin: 328px 73px;
	}
	.swing {
		animation: swing-over 4.54s 1 both;
	}
	.cue {
		animation: cue-drop 4.54s 1 both;
	}
	.spin {
		transform-origin: 0 0;
		animation: turn-label 1.85s 4.54s infinite linear;
	}
	.note {
		opacity: 0;
		animation: rise-note 4.7s 4.68s infinite both ease-in-out;
	}
	.note-second {
		--rise: -11px;
		--note-opacity: 0.71;
		animation-delay: 5.37s;
	}
	.note-third {
		--rise: -8px;
		--note-opacity: 0.57;
		animation-delay: 6s;
	}
	@keyframes point-and-click {
		0%,
		5% {
			opacity: 0;
			transform: translate(31px, 36px) rotate(14deg);
			animation-timing-function: cubic-bezier(0.27, 0.45, 0.25, 1);
		}
		23% {
			opacity: 1;
			transform: translate(18px, 18px) rotate(8deg);
			animation-timing-function: cubic-bezier(0.3, 0.15, 0.29, 1);
		}
		39% {
			opacity: 1;
			transform: translate(5px, -2px) rotate(-5deg);
			animation-timing-function: cubic-bezier(0.28, 0.11, 0.44, 1);
		}
		54%,
		57% {
			opacity: 1;
			transform: scale(0.94);
		}
		68% {
			opacity: 1;
			transform: translate(6px, 3px) rotate(-1deg);
			animation-timing-function: cubic-bezier(0.32, 0.08, 0.42, 1);
		}
		100% {
			opacity: 0;
			transform: translate(29px, 13px) rotate(11deg) scale(0.97);
		}
	}
	@keyframes press-key {
		0%,
		50%,
		68%,
		100% {
			transform: none;
		}
		55%,
		59% {
			transform: translateY(0.85px) scale(0.98, 0.86);
		}
	}
	@keyframes light-key {
		0%,
		54% {
			opacity: 0.16;
		}
		67%,
		100% {
			opacity: 1;
		}
	}
	@keyframes reflect-key {
		0%,
		54% {
			opacity: 0;
		}
		65% {
			opacity: 0.73;
		}
		84%,
		100% {
			opacity: 0.15;
		}
	}

	@keyframes swing-over {
		0%,
		43% {
			transform: rotate(-52deg);
			animation-timing-function: cubic-bezier(0.39, 0.03, 0.24, 1);
		}
		83%,
		100% {
			transform: none;
		}
	}
	@keyframes cue-drop {
		0%,
		83% {
			transform: scaleY(0.88);
			animation-timing-function: cubic-bezier(0.38, 0.09, 0.28, 1);
		}
		100% {
			transform: none;
		}
	}
	@keyframes turn-label {
		to {
			transform: rotate(360deg);
		}
	}
	@keyframes rise-note {
		0% {
			opacity: 0;
			transform: translate(-3px, 25px);
		}
		35%,
		68% {
			opacity: var(--note-opacity, 0.92);
		}
		100% {
			opacity: 0;
			transform: translate(5px, var(--rise, -14px));
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.key-press,
		.key-glow,
		.start-led,
		.panel-flare,
		.cursor-travel,
		.swing,
		.cue,
		.spin,
		.note {
			animation: none;
		}
		.cursor-travel {
			opacity: 0;
		}
		.panel-flare {
			opacity: 0.15;
		}
		.note {
			opacity: var(--note-opacity, 0.92);
		}
	}
</style>
