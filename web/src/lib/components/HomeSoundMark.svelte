<script lang="ts">
	let {
		size = 20,
		strokeWidth = 1.8,
		class: className = ''
	}: { size?: number | string; strokeWidth?: number | string; class?: string } = $props();
</script>

<svg
	xmlns="http://www.w3.org/2000/svg"
	width={size}
	height={size}
	viewBox="0 0 24 24"
	fill="none"
	stroke="currentColor"
	stroke-width={strokeWidth}
	stroke-linecap="round"
	stroke-linejoin="round"
	class={className}
	aria-hidden="true"
>
	<path d="M3.3 10 12 3.2l8.7 6.8v8.7a2 2 0 0 1-2 2H5.3a2 2 0 0 1-2-2z" />
	<path d="M7.4 14.5h2.1l1.5-2.8 2 5 1.5-2.2h2.1" />
</svg>
