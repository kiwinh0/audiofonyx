<script lang="ts">
	import { tick } from 'svelte';
	import { Check, ChevronDown } from '@lucide/svelte';
	import { pickerKeyAction } from '#lib/library-presentation.js';

	let {
		label,
		value,
		options,
		onChange,
		disabled = false
	}: {
		label: string;
		value: string;
		options: { value: string; label: string }[];
		onChange: (value: string) => void;
		disabled?: boolean;
	} = $props();

	const uid = $props.id();
	let root: HTMLDivElement;
	let trigger: HTMLButtonElement;
	let list = $state<HTMLDivElement>();
	let open = $state(false);
	let active = $state(0);
	let selected = $derived(options.findIndex((option) => option.value === value));
	let selectedLabel = $derived(options[selected]?.label ?? label);

	function close(returnFocus = false) {
		open = false;
		if (returnFocus) trigger?.focus();
	}

	async function show(preferEnd = false) {
		if (disabled || options.length === 0) return;
		active = selected < 0 ? (preferEnd ? options.length - 1 : 0) : selected;
		open = true;
		await tick();
		if (open && list) {
			list.focus();
			scrollActive();
		}
	}

	function scrollActive() {
		document.getElementById(`${uid}-option-${active}`)?.scrollIntoView({ block: 'nearest' });
	}

	function choose(index: number) {
		const option = options[index];
		if (!option) return;
		close(true);
		onChange(option.value);
	}

	function onTriggerKeydown(event: KeyboardEvent) {
		if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
			event.preventDefault();
			void show(event.key === 'ArrowUp');
		} else if (event.key === 'Escape' && open) {
			event.preventDefault();
			close(true);
		}
	}

	function onListKeydown(event: KeyboardEvent) {
		const action = pickerKeyAction(active, options.length, event.key);
		if (!action) return;
		if (action.type === 'move') {
			event.preventDefault();
			active = action.index;
			scrollActive();
		} else if (action.type === 'select') {
			event.preventDefault();
			choose(action.index);
		} else if (action.type === 'return-focus') {
			event.preventDefault();
			event.stopPropagation();
			close(true);
		} else {
			// Leave Tab navigation to the browser before removing the focused listbox.
			setTimeout(() => close(), 0);
		}
	}

	function onOutsidePointer(event: PointerEvent) {
		if (open && event.target instanceof Node && !root?.contains(event.target)) {
			if (document.activeElement === list) trigger?.focus({ preventScroll: true });
			close();
		}
	}

	function onFocusOut(event: FocusEvent) {
		if (open && event.relatedTarget instanceof Node && !root?.contains(event.relatedTarget))
			close();
	}
</script>

<svelte:window onpointerdown={onOutsidePointer} />

<div class="relative min-w-0" bind:this={root} onfocusout={onFocusOut}>
	<button
		bind:this={trigger}
		id={`${uid}-trigger`}
		type="button"
		aria-haspopup="listbox"
		aria-expanded={open}
		aria-controls={open ? `${uid}-options` : undefined}
		aria-label={`${label}: ${selectedLabel}`}
		aria-disabled={disabled}
		onclick={() => (open ? close(true) : void show())}
		onkeydown={onTriggerKeydown}
		class={[
			'inline-flex min-h-10 max-w-full items-center gap-2 rounded-xl border bg-surface px-3 text-start text-xs font-medium text-ink transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent aria-disabled:opacity-50',
			open
				? 'border-accent/65 bg-surface-raised'
				: 'border-line hover:border-line-strong hover:bg-surface-raised'
		]}
	>
		<span class="text-muted">{label}</span>
		<span class="min-w-0 truncate">{selectedLabel}</span>
		<ChevronDown size={14} class="shrink-0 text-muted" aria-hidden="true" />
	</button>
	{#if open}
		<div
			bind:this={list}
			id={`${uid}-options`}
			role="listbox"
			aria-label={label}
			aria-activedescendant={options[active] ? `${uid}-option-${active}` : undefined}
			tabindex="-1"
			onkeydown={onListKeydown}
			class="absolute start-0 z-30 mt-1.5 max-h-64 w-max max-w-[min(18rem,calc(100vw-2rem))] min-w-full overflow-auto rounded-xl border border-line-strong bg-surface p-1.5 shadow-lg focus:outline-none"
		>
			{#each options as option, index (option.value)}
				<button
					type="button"
					role="option"
					id={`${uid}-option-${index}`}
					aria-selected={index === selected}
					tabindex="-1"
					onclick={() => choose(index)}
					class={[
						'flex min-h-10 w-full items-center gap-2 rounded-lg px-2.5 text-start text-xs text-ink transition-colors',
						active === index
							? 'bg-accent/10 outline-1 -outline-offset-1 outline-accent/50'
							: 'hover:bg-surface-raised'
					]}
				>
					<span class="size-4 shrink-0 text-accent">
						{#if index === selected}<Check size={15} aria-hidden="true" />{/if}
					</span>
					<span class="min-w-0 break-words">{option.label}</span>
				</button>
			{/each}
		</div>
	{/if}
</div>
