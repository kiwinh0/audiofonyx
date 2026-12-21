<script lang="ts">
 import { onMount } from 'svelte';
 import { askConfirm } from '#lib/confirm.svelte.js';
 import { listMusicRequests, reviewMusicRequest, type MusicRequest } from '#lib/api/client.js';
 import NewRequestDialog from '#lib/components/NewRequestDialog.svelte';
 let { admin = false }: { admin?: boolean } = $props();
 let requests = $state<MusicRequest[]>([]);
 let error = $state('');
 let notice = $state('');
 let loading = $state(true);
 let busy = $state<string | null>(null);
 let form = $state(false);
 const status = { pending: 'Pendiente de aprobación', approved: 'Aprobada', rejected: 'Rechazada' };
 let rows = $derived([...requests].sort((a,b) => Number(b.status === 'pending') - Number(a.status === 'pending')));
 async function load(signal?: AbortSignal) {
  loading = true;
  error = '';
  try { requests = (await listMusicRequests(signal)).requests ?? []; }
  catch { if (!signal?.aborted) error = 'No se pudieron cargar las peticiones.'; }
  finally { if (!signal?.aborted) loading = false; }
 }
 onMount(() => {
  const controller = new AbortController();
  void load(controller.signal);
  return () => controller.abort();
 });
 async function decide(item: MusicRequest, decision: 'approve' | 'reject') {
  if (!admin || busy || item.status !== 'pending') return;
  busy = item.id;
  const approve = decision === 'approve';
  try {
   if (!(await askConfirm({
    title: approve ? 'Aprobar petición' : 'Rechazar petición',
    message: approve ? 'La música se añadirá a la cola de descargas.' : 'La petición se marcará como rechazada y no se descargará.',
    confirmLabel: approve ? 'Aprobar y poner en cola' : 'Rechazar'
   }))) return;
   error = '';
   notice = '';
   const updated = await reviewMusicRequest(item.id, decision);
   requests = requests.map((entry) => entry.id === item.id ? updated : entry);
   notice = approve ? 'Petición aprobada y puesta en cola.' : 'Petición rechazada.';
  } catch (cause) {
   error = cause instanceof Error ? cause.message : 'No se pudo actualizar la petición.';
  } finally { busy = null; }
 }
</script>

<section class="mx-auto max-w-[1320px]" aria-labelledby="music-requests-heading">
 <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
  <div>
   <h1 id="music-requests-heading" class="font-display text-3xl font-semibold text-ink">{admin ? 'Peticiones' : 'Mis peticiones'}</h1>
   <p class="mt-1 text-sm text-muted">{admin ? 'Revisa la música que han solicitado los usuarios. Solo se añade a la cola cuando la apruebas.' : 'La música que pidas no se descargará hasta que un administrador la apruebe.'}</p>
  </div>
  <div class="flex flex-wrap gap-2">
   <button type="button" class="rounded-lg border border-line px-3 py-2 text-sm text-ink" onclick={() => void load()} disabled={loading || busy !== null}>Actualizar</button>
   {#if !admin}<button type="button" class="rounded-lg bg-accent px-3 py-2 text-sm font-semibold text-accent-ink" onclick={() => (form = true)}>Solicitar música</button>{/if}
  </div>
 </div>
 {#if form}
  <NewRequestDialog compact onClose={() => (form = false)} onCreated={() => {
   form = false;
   notice = 'Solicitud enviada. Pendiente de aprobación.';
   void load();
  }} />
 {/if}
 {#if error}<p class="mb-3 text-sm text-danger" role="alert">{error}</p>{/if}
 {#if notice}<p class="mb-3 text-sm text-muted" role="status">{notice}</p>{/if}
 {#if loading}<p class="text-sm text-muted" role="status">Cargando peticiones…</p>
 {:else if rows.length === 0 && !error}<p class="rounded-panel border border-line bg-surface p-5 text-sm text-muted">{admin ? 'Todavía no hay peticiones.' : 'Todavía no has solicitado música.'}</p>
 {:else}
  <ul class="grid gap-2">
   {#each rows as item (item.id)}
    <li class="flex flex-wrap items-center justify-between gap-3 rounded-panel border border-line bg-surface p-4">
     <div class="min-w-0 flex-1">
      <h2 class="break-words font-semibold text-ink">{item.title || 'Música solicitada por enlace'}</h2>
      {#if item.artist || item.album}<p class="text-sm text-muted">{[item.artist, item.album].filter(Boolean).join(' · ')}</p>{/if}
      {#if item.source_url && !item.title}<p class="break-all text-xs text-muted">{item.source_url}</p>{/if}
      {#if admin}<p class="mt-1 text-xs text-muted">Solicitada por {item.requester_username || 'usuario'}</p>{/if}
      <p class="mt-1 text-sm text-accent">{status[item.status]}</p>
     </div>
     {#if admin && item.status === 'pending'}
      <div class="flex flex-wrap gap-2">
       <button type="button" class="rounded-lg border border-line px-3 py-2 text-sm text-ink" disabled={busy !== null || loading} onclick={() => void decide(item, 'reject')}>Rechazar</button>
       <button type="button" class="rounded-lg bg-accent px-3 py-2 text-sm font-semibold text-accent-ink" disabled={busy !== null || loading} onclick={() => void decide(item, 'approve')}>Aprobar</button>
      </div>
     {/if}
    </li>
   {/each}
  </ul>
 {/if}
</section>
