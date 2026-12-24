<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { confirmDialog } from '#lib/confirm.svelte.js';
	import { trapTab } from '#lib/keyboard.js';

	let panel: HTMLDivElement | undefined = $state();

	// This host is mounted before any page, so it sees a key before the dialog underneath.
	function onWindowKeydown(event: KeyboardEvent) {
		if (!confirmDialog.current) return;
		if (event.key === 'Escape') {
			event.preventDefault();
			confirmDialog.answer(false);
			return;
		}
		trapTab(event, panel);
	}

	function holdFocus(node: HTMLElement) {
		const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
		node.focus({ preventScroll: true });
		return {
			destroy() {
				previous?.focus({ preventScroll: true });
			}
		};
	}
</script>

<svelte:window onkeydown={onWindowKeydown} />

{#if confirmDialog.current}
	{@const dialog = confirmDialog.current}
	<div
		bind:this={panel}
		class="fixed inset-0 z-[70] grid place-items-center bg-[var(--dialog-scrim)] p-4 backdrop-blur-sm"
		role="dialog"
		aria-modal="true"
		aria-labelledby="confirm-title"
	>
		<div
			class="w-full max-w-md rounded-2xl border border-line bg-surface p-5 shadow-[0_24px_60px_-24px_var(--shadow)] sm:p-6"
		>
			<p class="font-mono text-[10px] tracking-[0.18em] text-faint uppercase">
				{tr('confirmHost.confirm')}
			</p>
			<h2
				id="confirm-title"
				class="mt-2 font-display text-xl font-medium tracking-[-0.02em] break-words text-ink"
			>
				{dialog.title}
			</h2>
			{#if dialog.message}
				<p class="mt-2 text-sm leading-relaxed text-muted">{dialog.message}</p>
			{/if}
			<div class="mt-5 flex flex-wrap justify-end gap-2">
				<button
					use:holdFocus
					type="button"
					onclick={() => confirmDialog.answer(false)}
					class="rounded-full border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink"
				>
					{dialog.cancelLabel ?? tr('confirmHost.cancel')}
				</button>
				<button
					type="button"
					onclick={() => confirmDialog.answer(true)}
					class={[
						'rounded-full px-4 py-2 text-xs font-semibold transition',
						dialog.danger
							? 'bg-danger text-accent-ink hover:bg-danger/90'
							: 'bg-accent text-accent-ink hover:bg-accent-strong'
					]}
				>
					{dialog.confirmLabel ?? tr('confirmHost.confirm')}
				</button>
			</div>
		</div>
	</div>
{/if}
