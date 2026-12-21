<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { ChevronRight, Plus, Sparkles } from '@lucide/svelte';
	import NewRequestDialog from '#lib/components/NewRequestDialog.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import { listWanted, type Wanted } from '#lib/api/client.js';
	import { wantedStateClass, wantedStateLabel } from '#lib/acquisition-ui.js';

	let requestModalOpen = $state(false);
	let recent = $state<Wanted[]>([]);

	onMount(() => {
		void loadRecent();
	});

	async function loadRecent() {
		try {
			recent = (await listWanted({ limit: 4 })).wanted;
		} catch {
			// The wishlist must stay usable even if the recent list cannot load.
		}
	}
</script>

<svelte:head><title>Wishlist · Audiofonyx</title></svelte:head>

<div class="mx-auto max-w-[1320px]">
	{#snippet headerActions()}
		<button
			type="button"
			onclick={() => (requestModalOpen = true)}
			class="inline-flex items-center gap-2 rounded-full bg-accent px-4 py-2.5 text-sm font-semibold text-accent-ink transition hover:bg-accent-strong"
		>
			<Plus size={15} strokeWidth={2.5} />
			Nueva petición
		</button>
	{/snippet}

	<PageHeader
		kicker="Flujo"
		title="Pide una canción."
		accent="Nosotros hacemos el resto."
		description="Pega un enlace o describe la pista. Audiofonyx resuelve los metadatos, prueba YouTube Music y, si no encuentra una coincidencia aceptable, recurre a YouTube."
		actions={headerActions}
	/>

	{#if requestModalOpen}
		<NewRequestDialog onClose={() => (requestModalOpen = false)} />
	{/if}

	<div class="mt-4 grid gap-5 lg:grid-cols-[minmax(0,1.35fr)_minmax(18rem,0.8fr)]">
		<section class="rounded-panel border border-line bg-surface p-6 sm:p-8">
			<span class="grid size-11 place-items-center rounded-2xl bg-accent/10 text-accent">
				<Sparkles size={20} />
			</span>
			<p class="mt-5 text-xs font-medium tracking-[0.12em] text-accent uppercase">Nueva petición</p>
			<h2 class="mt-2 font-display text-3xl font-semibold tracking-[-0.035em] text-ink">
				¿Qué te apetece escuchar?
			</h2>
			<p class="mt-3 max-w-xl text-sm leading-relaxed text-muted">
				Pega un enlace individual de YouTube o YouTube Music, o describe la canción si no tienes la
				URL. Audiofonyx busca la mejor coincidencia y la deja en cola para descargar.
			</p>
			<div class="mt-6 flex flex-wrap items-center gap-3">
				<button
					type="button"
					onclick={() => (requestModalOpen = true)}
					class="inline-flex items-center gap-2 rounded-full bg-accent px-5 py-3 text-sm font-semibold text-accent-ink transition hover:bg-accent-strong"
				>
					<Plus size={16} strokeWidth={2.5} />
					Nueva petición
				</button>
				<a
					href={resolve('/downloads')}
					class="inline-flex items-center gap-1.5 text-sm text-muted transition hover:text-ink"
				>
					Ver descargas
					<ChevronRight size={15} />
				</a>
			</div>
		</section>

		<aside class="flex flex-col gap-5">
			<section class="rounded-panel border border-line bg-surface p-6">
				<div class="flex items-center gap-3">
					<span
						class="grid size-10 place-items-center rounded-xl border border-line bg-surface-raised text-accent"
					>
						<Sparkles size={18} />
					</span>
					<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
						Cómo funciona
					</h2>
				</div>
				<ol class="mt-5 space-y-4">
					<li class="flex gap-3">
						<span class="font-display text-sm text-accent">01</span>
						<p class="text-sm leading-relaxed text-muted">
							Se resuelven los metadatos y la duración.
						</p>
					</li>
					<li class="flex gap-3">
						<span class="font-display text-sm text-accent">02</span>
						<p class="text-sm leading-relaxed text-muted">
							Se puntúan los candidatos y se rechazan versiones que no tocan.
						</p>
					</li>
					<li class="flex gap-3">
						<span class="font-display text-sm text-accent">03</span>
						<p class="text-sm leading-relaxed text-muted">
							El archivo se descarga, se verifica, se etiqueta y entra en tu biblioteca.
						</p>
					</li>
				</ol>
				{#if recent.length > 0}
					<div class="mt-6 border-t border-line pt-5">
						<p class="text-[10px] font-medium tracking-[0.18em] text-faint uppercase">
							Últimas peticiones
						</p>
						<ul class="mt-3 space-y-1">
							{#each recent as item (item.id)}
								<li>
									<a
										href={resolve('/downloads')}
										class="flex items-center justify-between gap-3 rounded-xl px-2 py-2 text-sm transition hover:bg-surface-raised"
									>
										<span class="min-w-0 truncate text-ink">{item.title}</span>
										<span
											class={[
												'shrink-0 rounded-full border px-2 py-0.5 text-[10px]',
												wantedStateClass(item.state)
											]}
										>
											{wantedStateLabel(item.state)}
										</span>
									</a>
								</li>
							{/each}
						</ul>
					</div>
				{/if}
			</section>
		</aside>
	</div>
</div>
