<script lang="ts">
	import { tr } from '#lib/i18n.svelte.js';
	import MusicRequests from '#lib/components/MusicRequests.svelte';
</script>

<svelte:head><title>{tr('requests.pageTitle')} · Audiofonyx</title></svelte:head>
<MusicRequests admin />
