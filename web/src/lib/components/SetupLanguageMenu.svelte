<script lang="ts">
	import { tick } from 'svelte';
	import { Check, ChevronDown } from '@lucide/svelte';
	import { languageNames as names, languages, locale, setLanguage, tr } from '#lib/i18n.svelte.js';
	let { align = 'end' }: { align?: 'start' | 'end' } = $props();
	const id = $props.id();
	let open = $state(false);
	let root: HTMLDivElement;
	let trigger: HTMLButtonElement;
	let menu = $state<HTMLDivElement>();
	const hasPopover = typeof HTMLElement !== 'undefined' && 'showPopover' in HTMLElement.prototype;
	const viewportPadding = 12;
	const anchorGap = 6;

	function positionMenu() {
		if (!menu || !trigger || !hasPopover || !menu.matches(':popover-open')) return;
		const anchor = trigger.getBoundingClientRect();
		const panel = menu.getBoundingClientRect();
		const below = anchor.bottom + anchorGap;
		const above = anchor.top - anchorGap - panel.height;
		const preferredTop =
			below + panel.height > window.innerHeight - viewportPadding && above >= viewportPadding
				? above
				: below;
		const preferredLeft = align === 'start' ? anchor.left : anchor.right - panel.width;
		const top = Math.max(
			viewportPadding,
			Math.min(preferredTop, window.innerHeight - panel.height - viewportPadding)
		);
		const left = Math.max(
			viewportPadding,
			Math.min(preferredLeft, window.innerWidth - panel.width - viewportPadding)
		);
		menu.style.top = `${top}px`;
		menu.style.left = `${left}px`;
	}

	$effect(() => {
		if (!open || !hasPopover) return;
		window.addEventListener('scroll', positionMenu, { capture: true, passive: true });
		window.addEventListener('resize', positionMenu, { passive: true });
		return () => {
			window.removeEventListener('scroll', positionMenu, true);
			window.removeEventListener('resize', positionMenu);
		};
	});
	function focusAt(index: number) {
		menu?.querySelectorAll<HTMLButtonElement>('[role="menuitemradio"]')[index]?.focus();
	}
	async function show(index = languages.indexOf(locale.language)) {
		open = true;
		await tick();
		if (!open || !menu) return;
		if (hasPopover && !menu.matches(':popover-open')) {
			menu.showPopover();
			positionMenu();
		}
		focusAt(index);
	}
	function close(restore = false) {
		open = false;
		if (hasPopover && menu?.matches(':popover-open')) menu.hidePopover();
		if (restore) trigger?.focus();
	}
	function outside(event: Event) {
		if (open && event.target instanceof Node && !root?.contains(event.target)) close();
	}
	function keys(event: KeyboardEvent) {
		if (!open || !menu) return;
		const items = Array.from(menu.querySelectorAll<HTMLButtonElement>('[role="menuitemradio"]'));
		const current = items.indexOf(document.activeElement as HTMLButtonElement);
		if (event.key === 'Escape') {
			event.preventDefault();
			event.stopPropagation();
			close(true);
		} else if (['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) {
			event.preventDefault();
			const length = items.length;
			focusAt(
				event.key === 'Home'
					? 0
					: event.key === 'End'
						? length - 1
						: (current + (event.key === 'ArrowDown' ? 1 : -1) + length) % length
			);
		} else if (event.key === 'Tab') {
			close(true);
		}
	}
</script>

<svelte:document onpointerdown={outside} onfocusin={outside} />

<div class="relative inline-flex" bind:this={root}>
	<button
		bind:this={trigger}
		type="button"
		aria-label={tr('locale.title') + ': ' + names[locale.language]}
		aria-haspopup="menu"
		aria-expanded={open}
		aria-controls={open ? id : undefined}
		class="inline-flex min-h-11 items-center gap-2.5 rounded-xl border border-line bg-surface px-3 text-sm font-medium text-ink hover:border-line-strong focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
		onclick={() => (open ? close(true) : void show())}
		onkeydown={(event) => {
			if (!open && (event.key === 'ArrowDown' || event.key === 'ArrowUp')) {
				event.preventDefault();
				void show();
			}
		}}
	>
		<span lang={locale.language}>{names[locale.language]}</span>
		<ChevronDown
			size={15}
			class={['ms-1 shrink-0 text-muted', open && 'rotate-180']}
			aria-hidden="true"
		/>
	</button>
	{#if open}
		<div
			bind:this={menu}
			{id}
			popover={hasPopover ? 'manual' : undefined}
			role="menu"
			aria-label={tr('locale.title')}
			tabindex="-1"
			onkeydown={keys}
			class={[
				'max-w-[calc(100vw-2rem)] min-w-40 space-y-0.5 rounded-xl border border-line bg-surface p-1.5 shadow-[0_12px_30px_-12px_var(--shadow)]',
				hasPopover
					? 'fixed inset-auto m-0 max-h-[calc(100dvh-1.5rem)] overflow-y-auto'
					: ['absolute top-[calc(100%+0.4rem)] z-30', align === 'start' ? 'start-0' : 'end-0']
			]}
		>
			{#each languages as language (language)}
				<button
					type="button"
					role="menuitemradio"
					aria-checked={locale.language === language}
					tabindex="-1"
					onclick={() => {
						void setLanguage(language).catch(() => {});
						close(true);
					}}
					class={[
						'flex min-h-11 w-full items-center gap-2.5 rounded-lg px-2.5 text-start text-sm text-ink hover:bg-surface-raised focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent',
						locale.language === language && 'bg-accent/10 font-semibold'
					]}
				>
					<span lang={language} class="flex-1">{names[language]}</span>
					{#if locale.language === language}<Check
							size={15}
							class="text-accent"
							aria-hidden="true"
						/>{/if}
				</button>
			{/each}
		</div>
	{/if}
</div>
