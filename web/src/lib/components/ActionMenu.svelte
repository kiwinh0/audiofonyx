<script lang="ts">
	import { EllipsisVertical } from '@lucide/svelte';
	import { tr } from '#lib/i18n.svelte.js';
	import { placeMenu } from '#lib/menu-position.js';

	let {
		label,
		actions
	}: {
		label: string;
		actions: { label: string; onSelect: () => void; danger?: boolean; disabled?: boolean }[];
	} = $props();

	let open = $state(false);
	let trigger: HTMLButtonElement;

	function onWindowKeydown(event: KeyboardEvent) {
		if (event.key !== 'Escape' || !open) return;
		open = false;
		trigger.focus({ preventScroll: true });
	}

	/** Shows the menu over everything else: a list or the player would cut it. */
	function float(layer: HTMLElement) {
		const menu = layer.querySelector<HTMLElement>('[role="menu"]')!;
		const place = () => placeMenu(menu, trigger, 'end');
		if ('showPopover' in layer) layer.showPopover();
		place();
		window.addEventListener('scroll', place, { capture: true, passive: true });
		window.addEventListener('resize', place, { passive: true });
		return {
			destroy() {
				window.removeEventListener('scroll', place, true);
				window.removeEventListener('resize', place);
			}
		};
	}
</script>

<svelte:window onkeydown={onWindowKeydown} />

<div class="relative">
	<button
		bind:this={trigger}
		type="button"
		aria-haspopup="menu"
		aria-expanded={open}
		aria-label={label}
		onclick={(event) => {
			event.stopPropagation();
			open = !open;
		}}
		class="grid size-8 place-items-center rounded-full text-faint transition hover:bg-surface-raised hover:text-ink"
	>
		<EllipsisVertical size={16} />
	</button>
	{#if open}
		<div
			use:float
			popover="manual"
			class="fixed inset-0 z-[60] m-0 size-full max-h-none max-w-none border-0 bg-transparent p-0"
		>
			<button
				type="button"
				aria-label={tr('nav.closeMenu')}
				tabindex="-1"
				class="absolute inset-0 size-full cursor-default"
				onclick={() => (open = false)}
			></button>
			<div
				role="menu"
				class="fixed max-h-[calc(100dvh-1.5rem)] w-56 overflow-y-auto rounded-xl border border-line bg-surface p-1 shadow-[0_12px_30px_-16px_var(--shadow)]"
			>
				{#each actions as action (action.label)}
					<button
						type="button"
						role="menuitem"
						disabled={action.disabled}
						onclick={() => {
							open = false;
							// A dialog opened from here gives the focus back to this button.
							trigger.focus({ preventScroll: true });
							action.onSelect();
						}}
						class={[
							'flex w-full items-center gap-2 rounded-lg px-3 py-2 text-start text-xs transition',
							action.danger ? 'text-danger hover:bg-danger/10' : 'text-ink hover:bg-surface-raised',
							action.disabled ? 'opacity-40' : ''
						]}
					>
						{action.label}
					</button>
				{/each}
			</div>
		</div>
	{/if}
</div>
