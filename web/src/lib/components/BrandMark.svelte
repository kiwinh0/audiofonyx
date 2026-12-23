<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import { resolve } from '$app/paths';
	import logo from '#lib/assets/favicon.svg';

	let { compact = false, showSubtitle = true }: { compact?: boolean; showSubtitle?: boolean } =
		$props();
</script>

<a
	href={resolve('/')}
	class="group inline-flex items-center gap-3"
	aria-label={`Audiofonyx, ${tr('nav.home')}`}
>
	<img
		src={logo}
		alt=""
		class="size-9 shrink-0 rounded-[0.7rem] transition-transform duration-200 group-hover:scale-[1.03]"
	/>
	{#if !compact}
		<span class="flex flex-col leading-none">
			<span
				class="font-display text-[1.15rem] font-semibold tracking-[-0.03em] whitespace-nowrap text-ink"
			>
				Audiofonyx
			</span>
			{#if showSubtitle}
				<span class="mt-1 text-[0.62rem] font-medium tracking-[0.06em] text-faint">
					{tr('shared.tagline')}
				</span>
			{/if}
		</span>
	{/if}
</a>
