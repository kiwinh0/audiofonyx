<script lang="ts">
	import { onMount } from 'svelte';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import {
		ArrowUpRight,
		CircleCheck,
		CircleX,
		Inbox,
		LoaderCircle,
		Plus,
		RotateCcw,
		Trash2,
		X
	} from '@lucide/svelte';
	import NewRequestDialog from '#lib/components/NewRequestDialog.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import {
		acquisitionEventsUrl,
		cancelWanted,
		clearWantedHistory,
		deleteWanted,
		getWantedDetail,
		listWanted,
		retryWanted,
		type Wanted,
		type WantedDetail
	} from '#lib/api/client.js';
	import {
		isWantedActive,
		isWantedTerminal,
		wantedStateClass,
		wantedStateLabel
	} from '#lib/acquisition-ui.js';
	import { formatDurationMs } from '#lib/format.js';

	let wanted = $state<Wanted[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let connected = $state(false);
	let expanded = $state<string | null>(null);
	let details = $state<Record<string, WantedDetail>>({});
	let detailLoading = $state<string | null>(null);
	let busy = $state<string | null>(null);
	let eventSource: EventSource | undefined;
	let newRequestOpen = $state(false);

	onMount(() => {
		void load();
		eventSource = new EventSource(acquisitionEventsUrl);
		eventSource.onopen = () => {
			connected = true;
		};
		eventSource.onerror = () => {
			connected = false;
		};
		eventSource.addEventListener('wanted', (event) => {
			if (!(event instanceof MessageEvent)) return;
			try {
				const payload: unknown = event.data;
				if (typeof payload !== 'string') return;
				const update = JSON.parse(payload) as { wanted?: Wanted };
				if (update.wanted) apply(update.wanted);
			} catch {
				// Ignore malformed SSE frames; the next snapshot or reload wins.
			}
		});
		return () => {
			eventSource?.close();
		};
	});

	async function load() {
		loading = true;
		error = null;
		try {
			wanted = (await listWanted({ limit: 200 })).wanted;
		} catch (cause) {
			error = cause instanceof Error ? cause.message : 'No se pudo cargar la cola.';
		} finally {
			loading = false;
		}
	}

	function apply(item: Wanted) {
		const index = wanted.findIndex((entry) => entry.id === item.id);
		if (index >= 0) {
			wanted = wanted.map((entry) => (entry.id === item.id ? item : entry));
		} else {
			wanted = [item, ...wanted];
		}
		const existing = details[item.id];
		if (existing) {
			details = { ...details, [item.id]: { ...existing, ...item } };
		}
	}

	async function toggleDetail(id: string) {
		if (expanded === id) {
			expanded = null;
			return;
		}
		expanded = id;
		detailLoading = id;
		try {
			const detail = await getWantedDetail(id);
			details = { ...details, [id]: detail };
		} catch (cause) {
			error = cause instanceof Error ? cause.message : 'No se pudo leer la decisión.';
		} finally {
			if (detailLoading === id) detailLoading = null;
		}
	}

	async function cancelItem(id: string) {
		busy = id;
		error = null;
		try {
			apply(await cancelWanted(id));
		} catch (cause) {
			error = cause instanceof Error ? cause.message : 'No se pudo cancelar la petición.';
		} finally {
			busy = null;
		}
	}

	async function retryItem(id: string) {
		busy = id;
		error = null;
		try {
			apply(await retryWanted(id));
		} catch (cause) {
			error = cause instanceof Error ? cause.message : 'No se pudo reintentar la petición.';
		} finally {
			busy = null;
		}
	}

	async function deleteItem(id: string) {
		if (
			!(await askConfirm({
				title: 'Borrar entrada',
				message: '¿Borrar esta entrada del historial de descargas?',
				confirmLabel: 'Borrar',
				danger: true
			}))
		)
			return;
		busy = id;
		error = null;
		try {
			await deleteWanted(id);
			wanted = wanted.filter((entry) => entry.id !== id);
			if (expanded === id) expanded = null;
			const nextDetails = { ...details };
			delete nextDetails[id];
			details = nextDetails;
		} catch (cause) {
			error = cause instanceof Error ? cause.message : 'No se pudo borrar la entrada.';
		} finally {
			busy = null;
		}
	}

	async function clearHistory() {
		if (
			!(await askConfirm({
				title: 'Limpiar historial',
				message: '¿Limpiar el historial de descargas terminadas?',
				confirmLabel: 'Limpiar',
				danger: true
			}))
		)
			return;
		busy = 'clear';
		error = null;
		try {
			await clearWantedHistory();
			wanted = wanted.filter((entry) => !isWantedTerminal(entry));
			expanded = null;
		} catch (cause) {
			error = cause instanceof Error ? cause.message : 'No se pudo limpiar el historial.';
		} finally {
			busy = null;
		}
	}

	function clock(value: string): string {
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '';
		return date.toLocaleTimeString('es', { hour: '2-digit', minute: '2-digit' });
	}

	let ordered = $derived(
		[...wanted].sort((a, b) => {
			const activeA = isWantedActive(a) ? 0 : 1;
			const activeB = isWantedActive(b) ? 0 : 1;
			if (activeA !== activeB) return activeA - activeB;
			return new Date(b.created_at).getTime() - new Date(a.created_at).getTime();
		})
	);
	let activeCount = $derived(wanted.filter(isWantedActive).length);
	let terminalCount = $derived(wanted.filter(isWantedTerminal).length);
	let readyCount = $derived(wanted.filter((item) => item.state === 'ready').length);
	let failedCount = $derived(wanted.filter((item) => item.state === 'failed').length);
</script>

<svelte:head><title>Descargas · Audiofonyx</title></svelte:head>

<div class="mx-auto max-w-[1320px]">
	{#snippet headerActions()}
		<span class="inline-flex items-center gap-2 px-1 text-xs text-muted">
			<span class={['size-1.5 rounded-full', connected ? 'bg-mint' : 'bg-warning']}></span>
			{connected ? 'En vivo' : 'Reconectando…'}
		</span>
		<button
			type="button"
			onclick={() => (newRequestOpen = true)}
			class="inline-flex items-center gap-2 rounded-full bg-accent px-4 py-2.5 text-sm font-semibold text-accent-ink transition hover:bg-accent-strong"
		>
			<Plus size={15} strokeWidth={2.5} />
			Nueva petición
		</button>
	{/snippet}

	<PageHeader
		kicker="Flujo"
		title="Del deseo"
		accent="al disco."
		description="Cada pista muestra su estado, la decisión sobre sus candidatos y cualquier error con su reintento."
		actions={headerActions}
	/>

	{#if newRequestOpen}
		<NewRequestDialog
			onClose={() => (newRequestOpen = false)}
			onCreated={() => {
				newRequestOpen = false;
				void load();
			}}
		/>
	{/if}

	{#if error}
		<p
			class="mt-6 rounded-2xl border border-danger/30 bg-danger/5 px-4 py-3 text-sm text-danger"
			role="alert"
		>
			{error}
		</p>
	{/if}

	<div
		class="mt-4 flex flex-wrap items-center gap-2 rounded-[1.2rem] border border-line bg-surface/60 px-3 py-2.5"
	>
		<span
			class="rounded-full border border-accent/35 bg-accent/10 px-3 py-1.5 font-mono text-[9px] font-medium tracking-[0.12em] text-accent uppercase"
		>
			{activeCount} activas
		</span>
		<span
			class="rounded-full border border-line px-3 py-1.5 font-mono text-[9px] tracking-[0.12em] text-muted uppercase"
		>
			{readyCount} en biblioteca
		</span>
		{#if failedCount > 0}
			<span
				class="rounded-full border border-danger/25 px-3 py-1.5 font-mono text-[9px] tracking-[0.12em] text-danger uppercase"
			>
				{failedCount} con error
			</span>
		{/if}
		<span
			class="rounded-full border border-line px-3 py-1.5 font-mono text-[9px] tracking-[0.12em] text-faint uppercase"
		>
			{wanted.length} en total
		</span>
		{#if terminalCount > 0}
			<button
				type="button"
				disabled={busy === 'clear'}
				onclick={() => void clearHistory()}
				class="ml-auto inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1 text-[11px] text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
			>
				<Trash2 size={12} /> Limpiar historial
			</button>
		{/if}
	</div>

	{#if loading}
		<div class="mt-5 space-y-3" aria-hidden="true">
			{#each [0, 1] as skeleton (skeleton)}
				<div class="h-28 animate-pulse rounded-panel border border-line bg-surface"></div>
			{/each}
		</div>
	{:else if wanted.length === 0}
		<div
			class="mt-5 grid place-items-center rounded-panel border border-dashed border-line-strong bg-surface px-6 py-16 text-center"
		>
			<span
				class="grid size-12 place-items-center rounded-2xl border border-line bg-surface-raised text-muted"
			>
				<Inbox size={22} />
			</span>
			<p class="mt-4 font-display text-2xl font-medium tracking-[-0.03em] text-ink">
				La cola está vacía.
			</p>
			<p class="mt-2 max-w-md text-sm leading-relaxed text-muted">
				Pega un enlace de YouTube Music o describe una canción con «Nueva petición». La petición
				aparecerá aquí y avanzará sola.
			</p>
			<button
				type="button"
				onclick={() => (newRequestOpen = true)}
				class="mt-5 inline-flex items-center gap-2 rounded-full bg-accent px-5 py-2.5 text-sm font-semibold text-accent-ink transition hover:bg-accent-strong"
			>
				Pedir una canción
				<ArrowUpRight size={15} />
			</button>
		</div>
	{:else}
		<div class="mt-5 space-y-3">
			{#each ordered as item (item.id)}
				{@const active = isWantedActive(item)}
				{@const terminal = isWantedTerminal(item)}
				<article class="rounded-panel border border-line bg-surface p-4 sm:p-5">
					<div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
						<div class="min-w-0">
							<div class="flex flex-wrap items-center gap-2">
								<span
									class={[
										'inline-flex items-center gap-1.5 rounded-full border px-2 py-0.5 text-[10px] font-medium tracking-[0.1em] uppercase',
										wantedStateClass(item.state)
									]}
								>
									{#if active}
										<LoaderCircle class="animate-spin" size={11} />
									{/if}
									{wantedStateLabel(item.state)}
								</span>
								{#if item.attempts > 0}
									<span class="text-[11px] text-faint">
										{item.attempts}
										{item.attempts === 1 ? 'intento fallido' : 'intentos fallidos'}
									</span>
								{/if}
								{#if item.duration_ms > 0}
									<span class="text-[11px] text-faint">
										{formatDurationMs(item.duration_ms)}
									</span>
								{/if}
							</div>
							<h2
								class="mt-2 truncate font-display text-xl font-medium tracking-[-0.02em] text-ink"
							>
								{item.title}
							</h2>
							<p class="mt-0.5 truncate text-sm text-muted">
								{[item.artist, item.album].filter(Boolean).join(' · ') || 'Sin metadatos todavía'}
							</p>
						</div>
						<div class="flex shrink-0 flex-wrap items-center gap-2">
							{#if !terminal && item.import_pending}
								<span class="text-xs text-muted">Guardando en la biblioteca</span>
							{:else if !terminal}
								<button
									type="button"
									disabled={busy === item.id}
									onclick={() => void cancelItem(item.id)}
									class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
								>
									<X size={13} />
									Cancelar
								</button>
							{:else if item.state === 'failed' || item.state === 'cancelled'}
								<button
									type="button"
									disabled={busy === item.id}
									onclick={() => void retryItem(item.id)}
									class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:border-accent/40 hover:text-accent disabled:opacity-40"
								>
									<RotateCcw size={13} />
									Reintentar
								</button>
							{/if}
							<button
								type="button"
								onclick={() => void toggleDetail(item.id)}
								class="inline-flex items-center gap-1 rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:text-ink"
							>
								{item.state === 'ready' ? 'Ver procedencia' : 'Ver decisión'}
							</button>
							{#if terminal}
								<button
									type="button"
									disabled={busy === item.id}
									onclick={() => void deleteItem(item.id)}
									aria-label={`Borrar ${item.title} del historial`}
									class="grid size-8 place-items-center rounded-full border border-line text-faint transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
								>
									<Trash2 size={13} />
								</button>
							{/if}
						</div>
					</div>

					{#if item.state === 'downloading'}
						<div class="mt-4 h-1.5 overflow-hidden rounded-full bg-surface-raised">
							<div
								class="h-full rounded-full bg-accent transition-[width] duration-300"
								style={`width: ${Math.round(item.progress * 100)}%`}
							></div>
						</div>
					{/if}

					{#if item.error}
						<p class="mt-3 text-sm leading-relaxed text-danger">{item.error}</p>
					{/if}
					{#if item.state === 'queued' && item.next_attempt_at}
						<p class="mt-2 text-xs text-faint">
							Próximo intento a las {clock(new Date(item.next_attempt_at * 1000).toISOString())}.
						</p>
					{/if}
					{#if item.state === 'ready' && item.track_id}
						<p class="mt-3 flex items-center gap-2 text-xs text-mint">
							<CircleCheck size={14} />
							En tu biblioteca · {item.track_id}
						</p>
					{/if}
					{#if item.state === 'failed' && item.error}
						<p class="mt-1 flex items-center gap-2 text-xs text-faint">
							<CircleX size={13} />
							Puedes reintentar sin volver a escribir la petición.
						</p>
					{/if}

					{#if expanded === item.id}
						<div class="mt-5 border-t border-line pt-4">
							{#if detailLoading === item.id}
								<p class="flex items-center gap-2 text-sm text-muted">
									<LoaderCircle class="animate-spin" size={15} /> Cargando decisión…
								</p>
							{:else if details[item.id]}
								{@const detail = details[item.id]}
								{#if detail.candidates.length > 0}
									<p class="text-[10px] font-medium tracking-[0.18em] text-faint uppercase">
										Candidatos
									</p>
									<ul class="mt-3 space-y-2">
										{#each detail.candidates as candidate (candidate.id ?? candidate.url)}
											<li class="rounded-xl border border-line bg-canvas/40 p-3">
												<div class="flex flex-wrap items-start justify-between gap-2">
													<div class="min-w-0">
														<p class="truncate text-sm text-ink">{candidate.title}</p>
														<p class="truncate text-xs text-muted">
															{candidate.artist}{candidate.album ? ` · ${candidate.album}` : ''}
														</p>
													</div>
													<div class="flex shrink-0 items-center gap-2 text-xs">
														<span class="text-faint">
															{candidate.provider} · {candidate.score.toFixed(0)}
														</span>
														<span
															class={[
																'rounded-full border px-2 py-0.5 text-[10px]',
																candidate.accepted
																	? 'border-mint/30 text-mint'
																	: 'border-line text-faint'
															]}
														>
															{candidate.accepted ? 'Aceptado' : 'Descartado'}
														</span>
													</div>
												</div>
												<ul class="mt-2 space-y-1 text-xs leading-relaxed text-muted">
													{#each candidate.reasons as reason (reason)}
														<li>· {reason}</li>
													{/each}
												</ul>
											</li>
										{/each}
									</ul>
								{:else}
									<p class="text-sm text-muted">Todavía no hay candidatos para esta petición.</p>
								{/if}

								{#if detail.tool_versions}
									<p class="mt-5 text-[10px] font-medium tracking-[0.18em] text-faint uppercase">
										Herramientas usadas
									</p>
									<p class="mt-2 text-xs leading-relaxed break-words text-muted">
										{detail.tool_versions}
									</p>
								{/if}

								{#if detail.events.length > 0}
									<p class="mt-5 text-[10px] font-medium tracking-[0.18em] text-faint uppercase">
										Historial
									</p>
									<ul class="mt-2 space-y-1.5">
										{#each detail.events as event (event.id)}
											<li class="flex gap-3 text-xs leading-relaxed text-muted">
												<span class="w-10 shrink-0 text-faint tabular-nums">
													{clock(event.created_at)}
												</span>
												<span class="min-w-0">{event.message}</span>
											</li>
										{/each}
									</ul>
								{/if}
							{/if}
						</div>
					{/if}
				</article>
			{/each}
		</div>
	{/if}
</div>
