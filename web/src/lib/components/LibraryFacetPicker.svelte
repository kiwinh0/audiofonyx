<script lang="ts">
	import { locale, tr } from '#lib/i18n.svelte.js';
	import { facetName, facetSearchText } from '#lib/facet-text.js';
	import { isComposing } from '#lib/keyboard.js';
	import { tick } from 'svelte';
	import { Check, ChevronDown, Search, X } from '@lucide/svelte';
	type Option = { value: string; label: string };
	let {
		label,
		value,
		options,
		onChange
	}: { label: string; value: string; options: Option[]; onChange: (value: string) => void } =
		$props();
	const uid = $props.id();
	const normalize = (text: string) => facetSearchText(text, locale.language);
	let open = $state(false);
	let query = $state('');
	let active = $state(0);
	let root: HTMLDivElement;
	let input: HTMLInputElement | undefined = $state();
	let trigger: HTMLButtonElement;
	let picked = $derived(options.find((item) => item.value === value));
	let visible = $derived.by(() => {
		const q = normalize(query);
		return q ? options.filter((item) => item.value && normalize(item.label).includes(q)) : options;
	});
	let activeId = $derived(visible[active] ? `${uid}-facet-${active}` : undefined);

	function close(returnFocus = false) {
		open = false;
		if (returnFocus) trigger?.focus();
	}
	async function show() {
		query = '';
		active = Math.max(
			0,
			options.findIndex((item) => item.value === value)
		);
		open = true;
		await tick();
		if (open) {
			input?.focus({ preventScroll: true });
			scrollActive();
		}
	}
	function scrollActive() {
		if (!activeId) return;
		const option = document.getElementById(activeId);
		const list = document.getElementById(`${uid}-list`);
		if (!list || !option) return;
		const bounds = list.getBoundingClientRect();
		const item = option.getBoundingClientRect();
		if (item.bottom > bounds.bottom) list.scrollTop += item.bottom - bounds.bottom;
		else if (item.top < bounds.top) list.scrollTop -= bounds.top - item.top;
	}
	function choose(item: Option) {
		close(true);
		onChange(item.value);
	}
	function keyboard(event: KeyboardEvent) {
		if (isComposing(event)) return;
		if (event.key === 'Escape') {
			event.preventDefault();
			event.stopPropagation();
			close(true);
			return;
		}
		if (event.key === 'Enter') {
			event.preventDefault();
			const item = visible[active];
			if (item) choose(item);
			return;
		}
		if (!['ArrowDown', 'ArrowUp'].includes(event.key)) return;
		event.preventDefault();
		if (!visible.length) return;
		const direction = event.key === 'ArrowDown' ? 1 : -1;
		active = (active + direction + visible.length) % visible.length;
		void tick().then(scrollActive);
	}
	function outside(event: PointerEvent) {
		if (open && event.target instanceof Node && !root?.contains(event.target)) close();
	}
	function leaving(event: FocusEvent) {
		if (open && event.relatedTarget instanceof Node && !root?.contains(event.relatedTarget))
			close();
	}
</script>

<svelte:window onpointerdown={outside} />

<div class="facet-picker" bind:this={root} onfocusout={leaving}>
	<button
		type="button"
		class="facet-trigger"
		aria-label={`${label}: ${picked?.label ?? label}`}
		aria-expanded={open}
		aria-haspopup="listbox"
		aria-controls={open ? `${uid}-list` : undefined}
		bind:this={trigger}
		onclick={() => (open ? close(true) : void show())}
		onkeydown={(event) => {
			if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
				event.preventDefault();
				void show();
			} else if (event.key === 'Escape' && open) {
				event.preventDefault();
				event.stopPropagation();
				close(true);
			}
		}}
	>
		<span class="facet-caption">{label}</span>
		<span class="facet-current" class:facet-preferred={Boolean(value)}>
			{picked?.label ?? label}
		</span>
		<ChevronDown size={15} aria-hidden="true" />
	</button>

	{#if open}
		<div class="facet-popover">
			<div class="facet-search">
				<Search size={15} aria-hidden="true" />
				<input
					type="text"
					role="combobox"
					aria-label={tr('shared.facetSearch', { name: facetName(label, locale.language) })}
					aria-expanded="true"
					aria-controls={`${uid}-list`}
					aria-autocomplete="list"
					aria-activedescendant={activeId}
					placeholder={tr('shared.search')}
					bind:this={input}
					value={query}
					oninput={(event) => {
						query = event.currentTarget.value;
						active = 0;
					}}
					onkeydown={keyboard}
				/>
				{#if value}<button
						type="button"
						class="facet-clear"
						aria-label={tr('shared.facetClear', { name: facetName(label, locale.language) })}
						title={tr('shared.clearFilter')}
						onclick={() => {
							const all = options.find((item) => item.value === '');
							if (all) choose(all);
						}}
					>
						<X size={14} aria-hidden="true" />
					</button>{/if}
			</div>
			<div class="facet-options" id={`${uid}-list`} role="listbox" aria-label={label}>
				{#each visible as item, i (item.value)}
					<button
						id={`${uid}-facet-${i}`}
						type="button"
						class="facet-option"
						class:facet-active={i === active}
						role="option"
						aria-selected={item.value === value}
						tabindex="-1"
						onpointermove={() => (active = i)}
						onmousedown={(event) => event.preventDefault()}
						onclick={() => choose(item)}
					>
						<span>{item.label}</span>
						{#if item.value === value}<Check size={14} aria-hidden="true" />{/if}
					</button>
				{/each}
			</div>
			{#if !visible.length}<p class="facet-no-results" role="status">
					{tr('shared.noMatches')}
				</p>{/if}
		</div>
	{/if}
</div>

<style>
	.facet-picker {
		position: relative;
		min-width: 0;
		width: 100%;
	}
	.facet-trigger {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		grid-template-areas: 'caption icon' 'current icon';
		align-items: center;
		text-align: start;
		width: 100%;
		padding: 0.4rem 0.59rem;
		gap: 0.12rem 0.37rem;
		border: 1px solid var(--line-strong);
		border-radius: 0.7rem;
		background: var(--native-body);
		color: var(--native-copy);
		min-height: 44px;
	}
	.facet-trigger:hover,
	.facet-trigger[aria-expanded='true'] {
		border-color: var(--accent);
	}
	.facet-caption {
		grid-area: caption;
		color: var(--muted);
		font-size: 0.64rem;
		line-height: 1.04;
	}
	.facet-current {
		grid-area: current;
		color: var(--native-copy);
		font-size: 0.75rem;
		font-weight: 640;
		line-height: 1.15;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		min-width: 0;
	}
	.facet-preferred {
		color: var(--accent);
	}
	.facet-trigger :global(svg) {
		grid-area: icon;
		color: var(--muted);
	}
	.facet-popover {
		position: absolute;
		z-index: 32;
		inset: auto 0 auto auto;
		top: calc(100% + 0.28rem);
		width: min(100%, 15.75rem);
		min-width: 0;
		padding: 0.29rem;
		border: 1px solid var(--line-strong);
		border-radius: 0.69rem;
		background: var(--native-body);
		box-shadow: 0 0.36rem 1.08rem #0003;
	}
	.facet-search {
		display: flex;
		align-items: center;
		gap: 0.3rem;
		min-height: 34px;
		padding: 0.19rem 0.33rem;
		border: 1px solid var(--line-strong);
		border-radius: 0.48rem;
		color: var(--muted);
		background: var(--surface);
	}
	.facet-search:focus-within {
		border-color: var(--accent);
	}
	.facet-search :global(svg) {
		flex-shrink: 0;
	}
	.facet-search input {
		width: 100%;
		min-width: 0;
		color: var(--ink);
		font-size: 0.74rem;
		outline: 0;
	}
	.facet-clear {
		width: 24px;
		height: 24px;
		flex-shrink: 0;
		display: grid;
		place-items: center;
		border-radius: 0.32rem;
		color: var(--accent);
	}
	.facet-clear:hover {
		background: var(--native-mint-low);
	}
	.facet-options {
		max-height: min(13.5rem, 42vh);
		overflow-y: auto;
		overscroll-behavior: contain;
		margin: 0.22rem 0 0;
	}
	.facet-option {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.33rem;
		min-height: 35px;
		padding: 0.3rem 0.41rem;
		width: 100%;
		border-radius: 0.4rem;
		color: var(--ink);
		font-size: 0.72rem;
		text-align: start;
	}
	.facet-option span {
		overflow-wrap: anywhere;
		line-height: 1.22;
	}
	.facet-option :global(svg) {
		flex-shrink: 0;
	}
	.facet-option.facet-active {
		background: color-mix(in srgb, var(--accent) 10%, var(--native-body));
		outline: 1px solid color-mix(in srgb, var(--accent) 43%, transparent);
		outline-offset: -1px;
	}
	.facet-option[aria-selected='true'] {
		background: var(--native-mint-low);
		color: var(--native-on-mint);
		font-weight: 680;
		box-shadow: inset 2px 0 var(--accent);
	}
	.facet-no-results {
		font-size: 0.72rem;
		color: var(--muted);
		padding: 0.38rem 0.34rem;
	}
	.facet-trigger:focus-visible,
	.facet-clear:focus-visible {
		outline: 2px solid var(--accent);
		outline-offset: 2px;
	}
	@media (max-width: 599px) {
		.facet-popover {
			inset-inline-start: 0;
			inset-inline-end: auto;
			width: min(100%, 17rem);
		}
	}
</style>
