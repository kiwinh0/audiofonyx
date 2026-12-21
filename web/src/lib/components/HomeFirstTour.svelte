<script lang="ts">
	import { onDestroy, tick } from 'svelte';
	import { ArrowLeft, ArrowRight, BookOpen, X } from '@lucide/svelte';
	import { afterNavigate, goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import {
		homePopoverTip,
		homeTourKey,
		homeTourOpening,
		homeTourSteps,
		placeHomePopover,
		placeSongsPopover,
		rememberHomeTour,
		type HomeTourKind,
		type TourRect
	} from '#lib/home-tour.js';
	import { tr } from '#lib/i18n.svelte.js';

	let {
		kind,
		accountId,
		home,
		autoStart,
		trackCount
	}: {
		kind: HomeTourKind;
		accountId: string;
		home: boolean;
		autoStart: boolean | null;
		trackCount: number | null | undefined;
	} = $props();
	const title = $props.id();
	let index = $state(0);
	let moving = $state(false);
	let atDestination = $state(false);
	let opened = $state(false);
	let panel = $state<HTMLElement>();
	let heading = $state<HTMLElement>();
	let trigger = $state<HTMLButtonElement>();
	let anchor = $state<TourRect | null>(null);
	let tip = $state<ReturnType<typeof homePopoverTip>>(null);
	let position = $state<{ left: number; top: number | null; maxHeight?: number }>({
		left: 14,
		top: null
	});
	const steps = $derived(homeTourSteps(kind));
	const step = $derived(steps[index]);
	const storageKey = $derived(homeTourKey(accountId, kind));
	let openingHandled = false;
	const links = {
		folders: resolve('/settings?seccion=biblioteca#biblioteca'),
		library: resolve('/library'),
		songs: resolve('/library?vista=tracks'),
		downloads: resolve('/downloads'),
		collection: resolve('/collection'),
		profile: resolve('/access?vista=cuenta')
	};

	// Anchor to the actual desktop control or the corresponding mobile route.
	// More is the real entry for secondary sections in the mobile bar.
	function targets(): string {
		if (atDestination) {
			switch (step.target) {
				case 'folders':
					return '[data-tour-folder]';
				case 'library':
					return '.library-scan-button';
				case 'songs':
					return '.library-tour-tracks[aria-pressed=true]';
				case 'downloads':
					return '[data-tour-queue]';
				case 'collection':
					return '.collection-heading h1';
				case 'profile':
					return '#cuenta h2';
			}
		}
		const more = '.mobile-nav button[aria-expanded]';
		switch (step.anchor) {
			case 'admin':
				return '.account-topbar .account-trigger:not(.profile-button)';
			case 'profile':
				return '.account-topbar .profile-button';
			case 'library':
				return '.side-nav a[href$="/library"], .mobile-nav a[href$="/library"]';
			case 'downloads':
				return '.side-nav a[href$="/downloads"], .mobile-nav a[href$="/downloads"], ' + more;
			case 'collection':
				return '.side-nav a[href$="/collection"], .mobile-nav a[href$="/collection"], ' + more;
		}
	}

	let target: HTMLElement | null = null;
	let frame: number | undefined;
	let measured = '';

	function selectTarget(next: HTMLElement | null) {
		if (next === target) return;
		target?.removeAttribute('data-home-tour-highlight');
		target = next;
		target?.setAttribute('data-home-tour-highlight', '');
	}

	function stopPlacement() {
		if (frame !== undefined) cancelAnimationFrame(frame);
		frame = undefined;
		measured = '';
		selectTarget(null);
	}

	// Follow the real control through navigation, layout shifts and transitions.
	// Keep writes out of frames where its box and the panel are unchanged.
	function followPlacement() {
		if (!opened) return;
		updatePlacement();
		frame = requestAnimationFrame(followPlacement);
	}

	function updatePlacement() {
		if (!opened || !panel) return;
		const width = document.documentElement.clientWidth;
		const height = window.innerHeight;
		const candidates = Array.from(document.querySelectorAll<HTMLElement>(targets()));
		let rect: TourRect | null = null;
		let visible: HTMLElement | null = null;
		for (const el of candidates) {
			const box = el.getBoundingClientRect();
			if (
				box.width <= 0 ||
				box.height <= 0 ||
				box.left < 0 ||
				box.top < 0 ||
				box.right > width ||
				box.bottom > height
			)
				continue;
			if (getComputedStyle(el).visibility !== 'visible') continue;
			visible = el;
			rect = box;
			break;
		}
		const panelWidth = panel.offsetWidth;
		const row =
			atDestination && step.target === 'songs'
				? document
						.querySelector('[data-tour-song-list] ul > li:first-child')
						?.getBoundingClientRect()
				: undefined;
		const protectedRow =
			row && row.width > 0 && row.height > 0 && row.bottom > 0 && row.top < height ? row : null;
		// Scroll height stays stable when the step needs to fit above/below a row.
		const panelHeight = Math.min(panel.scrollHeight + 2, Math.max(1, height - 96));
		selectTarget(visible);
		const signature = [
			width,
			height,
			panelWidth,
			panelHeight,
			rect?.left,
			rect?.top,
			rect?.right,
			rect?.bottom,
			protectedRow?.left,
			protectedRow?.top,
			protectedRow?.right,
			protectedRow?.bottom
		].join(':');
		if (measured === signature) return;
		measured = signature;
		anchor = rect;
		position = protectedRow
			? placeSongsPopover(rect, protectedRow, width, height, panelWidth, panelHeight)
			: placeHomePopover(rect, width, height, panelWidth, panelHeight);
		tip = homePopoverTip(
			rect,
			position,
			panelWidth,
			Math.min(panelHeight, position.maxHeight ?? panelHeight)
		);
	}

	async function openAt(next: number, arrived = false) {
		stopPlacement();
		tip = null;
		index = next;
		atDestination = arrived;
		opened = true;
		await tick();
		if (!opened || !panel) return;
		if (frame === undefined) followPlacement();
		heading?.focus({ preventScroll: true });
	}

	function browserStorage(): Storage | null {
		try {
			return window.localStorage;
		} catch {
			return null;
		}
	}
	function close(restore = true) {
		opened = false;
		stopPlacement();
		anchor = null;
		tip = null;
		if (restore) {
			rememberHomeTour(browserStorage(), storageKey, null);
			trigger?.focus({ preventScroll: true });
		}
	}
	async function visit(next: number) {
		if (moving) return;
		moving = true;
		try {
			const destination = links[steps[next].target];
			if (page.url.pathname + page.url.search + page.url.hash !== destination)
				await goto(destination);
			if (opened) await openAt(next, true);
		} finally {
			moving = false;
		}
	}
	async function nextStep() {
		if (!atDestination) await visit(index);
		else if (index + 1 < steps.length) await visit(index + 1);
		else close();
	}
	async function previousStep() {
		if (index > 0) await visit(index - 1);
		else if (atDestination && !moving) {
			await goto(resolve('/'));
			if (opened) await openAt(0);
		}
	}
	async function updateAfterNavigate() {
		if (!opened || moving) return;
		await tick();
		if (opened && !moving) {
			const destination = new URL(links[step.target], page.url.href);
			atDestination =
				destination.pathname === page.url.pathname &&
				(!destination.search || destination.search === page.url.search);
			updatePlacement();
		}
	}
	afterNavigate(() => {
		void updateAfterNavigate();
	});
	function replay() {
		openingHandled = true;
		rememberHomeTour(browserStorage(), storageKey, null);
		void openAt(0);
	}

	function keydown(event: KeyboardEvent) {
		if (!opened || event.key !== 'Escape' || !panel?.contains(event.target as Node)) return;
		event.preventDefault();
		event.stopPropagation();
		close();
	}

	function portal(node: HTMLElement) {
		document.body.appendChild(node);
		return { destroy: () => node.remove() };
	}

	$effect(() => {
		const start = autoStart;
		if (openingHandled || !home) return;
		const opening = homeTourOpening(browserStorage(), storageKey, start, steps.length, {
			kind,
			trackCount
		});
		if (opening === undefined) return;
		openingHandled = true;
		if (opening !== null) void openAt(opening);
	});
	onDestroy(stopPlacement);
</script>

<svelte:window onkeydown={keydown} />

{#if home}
	<button
		bind:this={trigger}
		type="button"
		class="guide-launch"
		aria-haspopup="dialog"
		onclick={() => (opened ? close() : replay())}
	>
		<BookOpen size={16} aria-hidden="true" />{tr('home.tourReplay')}
	</button>
{/if}

{#if opened}
	<div class="tour-layer" use:portal>
		<div
			bind:this={panel}
			role="dialog"
			tabindex="-1"
			aria-modal="false"
			aria-labelledby={title}
			aria-describedby={title + '-step'}
			class="tour-panel"
			style:max-height={position.maxHeight
				? `min(calc(100svh - 6rem), ${position.maxHeight}px)`
				: undefined}
			style:left={`${position.left}px`}
			style:top={position.top === null ? undefined : `${position.top}px`}
			style:bottom={position.top === null
				? 'calc(4.5rem + env(safe-area-inset-bottom))'
				: undefined}
		>
			<div class="tour-top">
				<p id={title + '-step'}>
					{tr('home.tourStep', { current: index + 1, total: steps.length })}
				</p>
				<button
					type="button"
					class="tour-close"
					aria-label={tr('shared.close')}
					onclick={() => close()}
				>
					<X size={17} aria-hidden="true" />
				</button>
			</div>
			<h2 id={title} bind:this={heading} tabindex="-1">{tr(step.title)}</h2>
			<p class="tour-detail">{tr(step.detail)}</p>
			{#if atDestination && step.target === 'library' && !anchor}<p class="tour-detail">
					{tr('home.firstFolderHelp')}
				</p>
				<button
					class="tour-direct"
					type="button"
					disabled={moving}
					onclick={() => void previousStep()}
				>
					{tr('home.firstOpenFolders')}
				</button>{/if}
			{#if !atDestination}<button
					type="button"
					class="tour-direct"
					disabled={moving}
					onclick={() => void visit(index)}
				>
					{tr(step.action)}
					<ArrowRight size={14} aria-hidden="true" />
				</button>{/if}
			<div class="tour-footer">
				<button type="button" class="tour-subtle" onclick={() => close()}>
					{tr('home.tourSkip')}
				</button>
				<div class="tour-steppers">
					{#if index > 0 || atDestination}<button
							type="button"
							class="tour-subtle"
							disabled={moving}
							onclick={() => void previousStep()}
						>
							<ArrowLeft size={15} aria-hidden="true" />{tr('setup.back')}
						</button>{/if}
					<button type="button" class="tour-next" disabled={moving} onclick={() => void nextStep()}>
						{tr(!atDestination || index + 1 < steps.length ? 'home.tourNext' : 'home.tourDone')}
						{#if !atDestination || index + 1 < steps.length}<ArrowRight
								size={15}
								aria-hidden="true"
							/>{/if}
					</button>
				</div>
			</div>
		</div>
		{#if tip}
			<span
				class="tour-tip"
				aria-hidden="true"
				data-side={tip.side}
				style:left={`${tip.x}px`}
				style:top={`${tip.y}px`}
			></span>
		{/if}
	</div>
{/if}

<style>
	.guide-launch,
	.tour-subtle,
	.tour-next,
	.tour-close,
	.tour-direct {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 0.35rem;
		font-size: 0.8rem;
		font-weight: 650;
		min-height: 2.55rem;
		border-radius: 0.65rem;
	}
	.guide-launch {
		padding: 0 0.7rem;
		border: 1px solid var(--line);
		background: var(--surface);
		color: var(--ink);
	}
	.guide-launch :global(svg),
	.tour-direct {
		color: var(--accent);
	}
	.tour-layer {
		position: fixed;
		inset: 0;
		pointer-events: none;
		z-index: 90;
	}
	:global([data-home-tour-highlight]:not(:focus-visible)) {
		outline: 2px solid var(--accent);
		outline-offset: 2px;
	}
	.tour-panel {
		position: fixed;
		pointer-events: auto;
		width: min(22rem, calc(100vw - 28px));
		max-height: calc(100svh - 6rem);
		overflow: auto;
		border: 1px solid color-mix(in srgb, var(--accent) 37%, var(--line));
		border-radius: 1rem;
		padding: 1rem;
		background: var(--surface);
		color: var(--ink);
		box-shadow: 0 16px 35px -10px var(--shadow);
	}
	.tour-tip {
		position: fixed;
		pointer-events: none;
		width: 10px;
		height: 10px;
		transform: translate(-50%, -50%) rotate(45deg);
		background: var(--surface);
		border: solid color-mix(in srgb, var(--accent) 37%, var(--line));
		border-width: 0;
	}
	.tour-tip[data-side='left'] {
		border-left-width: 1px;
		border-bottom-width: 1px;
	}
	.tour-tip[data-side='right'] {
		border-right-width: 1px;
		border-top-width: 1px;
	}
	.tour-tip[data-side='top'] {
		border-left-width: 1px;
		border-top-width: 1px;
	}
	.tour-tip[data-side='bottom'] {
		border-right-width: 1px;
		border-bottom-width: 1px;
	}

	.tour-top,
	.tour-footer,
	.tour-steppers {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.35rem;
	}
	.tour-top {
		margin-top: -0.28rem;
	}
	.tour-top p {
		color: var(--accent);
		font-size: 0.77rem;
		font-weight: 650;
	}
	.tour-close {
		width: 2.45rem;
		color: var(--muted);
	}
	.tour-panel h2 {
		font-size: 1.15rem;
		font-weight: 680;
		line-height: 1.2;
	}
	.tour-detail {
		margin-top: 0.45rem;
		color: var(--muted);
		font-size: 0.85rem;
		line-height: 1.5;
	}
	.tour-direct {
		justify-content: flex-start;
		text-decoration: underline;
		text-underline-offset: 0.18em;
	}
	.tour-footer {
		flex-wrap: wrap;
		border-top: 1px solid var(--line);
		padding-top: 0.55rem;
	}
	.tour-steppers {
		margin-inline-start: auto;
	}
	.tour-subtle {
		padding: 0 0.32rem;
		color: var(--muted);
	}
	.tour-next {
		padding: 0 0.58rem;
		background: var(--accent);
		color: var(--accent-ink);
	}
	.guide-launch:hover,
	.tour-subtle:hover,
	.tour-close:hover {
		background: var(--surface-raised);
		color: var(--ink);
	}
	:where(button, a, h2):focus-visible {
		outline: 2px solid var(--accent);
		outline-offset: 2px;
	}
</style>
