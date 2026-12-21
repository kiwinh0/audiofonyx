<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import type { Snippet } from 'svelte';
	import { X } from '@lucide/svelte';

	let {
		title,
		description = '',
		size = 'md',
		onclose,
		children,
		footer
	}: {
		title: string;
		description?: string;
		size?: 'sm' | 'md' | 'lg';
		onclose: () => void;
		children: Snippet;
		footer?: Snippet;
	} = $props();

	const titleId = `modal-title-${Math.random().toString(36).slice(2)}`;
	let panel: HTMLDivElement | undefined = $state();

	const widths = {
		sm: 'max-w-md',
		md: 'max-w-xl',
		lg: 'max-w-3xl'
	};

	// The page-enter wrapper animates a transform; portal the dialog to <body>
	// so it is always centered in the real viewport.
	function portal(node: HTMLElement) {
		document.body.appendChild(node);
		return {
			destroy() {
				node.remove();
			}
		};
	}

	onMount(() => {
		const previousFocus =
			document.activeElement instanceof HTMLElement ? document.activeElement : null;
		const previousOverflow = document.body.style.overflow;
		document.body.style.overflow = 'hidden';
		const focusTarget =
			panel?.querySelector<HTMLElement>('[data-autofocus]') ??
			panel?.querySelector<HTMLElement>(
				'[data-modal-body] input:not([disabled]), [data-modal-body] select:not([disabled]), [data-modal-body] textarea:not([disabled]), [data-modal-body] button:not([disabled])'
			) ??
			panel;
		requestAnimationFrame(() => focusTarget?.focus({ preventScroll: true }));

		return () => {
			document.body.style.overflow = previousOverflow;
			previousFocus?.focus({ preventScroll: true });
		};
	});

	function focusables(): HTMLElement[] {
		if (!panel) return [];
		return Array.from(
			panel.querySelectorAll<HTMLElement>(
				'a[href], button:not([disabled]), input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
			)
		).filter((element) => element.offsetParent !== null || element === panel);
	}

	function onWindowKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			event.preventDefault();
			onclose();
			return;
		}
		if (event.key !== 'Tab') return;
		const items = focusables();
		if (items.length === 0) {
			event.preventDefault();
			return;
		}
		const first = items[0];
		const last = items[items.length - 1];
		if (event.shiftKey && (document.activeElement === first || document.activeElement === panel)) {
			event.preventDefault();
			last.focus();
		} else if (!event.shiftKey && document.activeElement === last) {
			event.preventDefault();
			first.focus();
		}
	}
</script>

<svelte:window onkeydown={onWindowKeydown} />

<div class="fixed inset-0 z-[65] grid place-items-center overflow-y-auto p-3 sm:p-5" use:portal>
	<button
		type="button"
		aria-label={tr('shared.dialog')}
		class="fixed inset-0 bg-ink/45 backdrop-blur-sm"
		onclick={onclose}
	></button>

	<div
		bind:this={panel}
		role="dialog"
		aria-modal="true"
		aria-labelledby={titleId}
		tabindex="-1"
		class={[
			'rise-in relative my-auto w-full overflow-hidden rounded-3xl border border-line bg-surface shadow-[0_30px_80px_-40px_var(--shadow)] outline-none',
			widths[size]
		]}
	>
		<div
			class="flex items-start justify-between gap-4 border-b border-line px-5 py-4 sm:px-6 sm:py-5"
		>
			<div class="min-w-0">
				<h2 id={titleId} class="font-display text-xl font-semibold tracking-[-0.03em] text-ink">
					{title}
				</h2>
				{#if description}
					<p class="mt-1 text-sm leading-relaxed text-muted">{description}</p>
				{/if}
			</div>
			<button
				type="button"
				aria-label={tr('shared.close')}
				onclick={onclose}
				class="grid size-9 shrink-0 place-items-center rounded-full text-faint transition hover:bg-surface-raised hover:text-ink"
			>
				<X size={16} />
			</button>
		</div>

		<div data-modal-body class="max-h-[min(65vh,40rem)] overflow-y-auto px-5 py-5 sm:px-6">
			{@render children()}
		</div>

		{#if footer}
			<div
				class="flex flex-wrap items-center justify-end gap-2 border-t border-line bg-surface-raised/35 px-5 py-4 sm:px-6"
			>
				{@render footer()}
			</div>
		{/if}
	</div>
</div>
