<script lang="ts">
	import { onMount } from 'svelte';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { resolve } from '$app/paths';
	import {
		Archive,
		Database,
		Download,
		HardDriveDownload,
		LoaderCircle,
		RefreshCw,
		ShieldCheck,
		X
	} from '@lucide/svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import {
		backupDownloadUrl,
		cancelPendingRestore,
		clearCoverCache,
		createBackup,
		deleteBackup,
		getBackupSchedule,
		getStorageReport,
		optimizeDatabase,
		scheduleRestore,
		setBackupSchedule,
		verifyBackup,
		type StorageReport
	} from '#lib/api/client.js';

	let report = $state<StorageReport | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);
	let creating = $state(false);
	let optimizing = $state(false);
	let deleting = $state<string | null>(null);
	let verifying = $state<string | null>(null);
	let restoring = $state<string | null>(null);
	let cancellingRestore = $state(false);
	let clearingCovers = $state(false);
	let scheduleHours = $state(0);
	let savingSchedule = $state(false);

	onMount(() => {
		void load();
	});

	async function load() {
		loading = true;
		error = null;
		try {
			const [reportResult, schedule] = await Promise.all([getStorageReport(), getBackupSchedule()]);
			report = reportResult;
			scheduleHours = schedule.interval_hours;
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo leer el almacenamiento.');
		} finally {
			loading = false;
		}
	}

	async function makeBackup() {
		if (creating) return;
		creating = true;
		error = null;
		notice = null;
		try {
			const backup = await createBackup();
			report = await getStorageReport();
			notice = `Copia creada: ${backup.name}.`;
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo crear la copia.');
		} finally {
			creating = false;
		}
	}

	async function removeBackup(name: string) {
		if (
			!(await askConfirm({
				title: 'Borrar copia',
				message: `¿Borrar la copia «${name}»?`,
				confirmLabel: 'Borrar',
				danger: true
			}))
		)
			return;
		deleting = name;
		error = null;
		notice = null;
		try {
			await deleteBackup(name);
			report = await getStorageReport();
			notice = `Copia borrada: ${name}.`;
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo borrar la copia.');
		} finally {
			deleting = null;
		}
	}

	async function optimize() {
		if (optimizing) return;
		optimizing = true;
		error = null;
		notice = null;
		try {
			await optimizeDatabase();
			report = await getStorageReport();
			notice = 'Base de datos optimizada.';
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo optimizar la base de datos.');
		} finally {
			optimizing = false;
		}
	}

	async function saveSchedule() {
		if (savingSchedule) return;
		savingSchedule = true;
		error = null;
		notice = null;
		try {
			const result = await setBackupSchedule(scheduleHours);
			scheduleHours = result.interval_hours;
			notice =
				result.interval_hours === 0
					? 'Copias automáticas desactivadas.'
					: `Copias automáticas: cada ${result.interval_hours} horas.`;
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo guardar la frecuencia de las copias.');
		} finally {
			savingSchedule = false;
		}
	}

	async function verify(name: string) {
		if (verifying) return;
		verifying = name;
		error = null;
		notice = null;
		try {
			const verification = await verifyBackup(name);
			if (verification.integrity_ok) {
				notice = `Copia válida: ${name} · esquema v${verification.schema_version} · sha256 ${verification.sha256.slice(0, 12)}…`;
			} else {
				error = `La copia «${name}» no superó la verificación: ${verification.detail || 'integridad no válida'}.`;
			}
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo verificar la copia.');
		} finally {
			verifying = null;
		}
	}

	async function restoreBackup(name: string) {
		if (restoring) return;
		if (
			!(await askConfirm({
				title: 'Programar restauración',
				message: `¿Programar la restauración de «${name}»? Se aplicará al reiniciar el servidor y antes se guardará una copia de seguridad de la base de datos actual.`,
				confirmLabel: 'Programar',
				danger: true
			}))
		) {
			return;
		}
		restoring = name;
		error = null;
		notice = null;
		try {
			await scheduleRestore(name);
			report = await getStorageReport();
			notice = `Restauración programada: «${name}». Detén y reinicia el servidor para aplicarla.`;
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo programar la restauración.');
		} finally {
			restoring = null;
		}
	}

	async function cancelRestore() {
		if (cancellingRestore) return;
		cancellingRestore = true;
		error = null;
		notice = null;
		try {
			await cancelPendingRestore();
			report = await getStorageReport();
			notice = 'Restauración programada cancelada.';
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo cancelar la restauración.');
		} finally {
			cancellingRestore = false;
		}
	}

	async function clearCovers() {
		if (clearingCovers) return;
		if (
			!(await askConfirm({
				title: 'Limpiar caché de carátulas',
				message: '¿Limpiar la caché de carátulas? Las portadas se regenerarán cuando se necesiten.',
				confirmLabel: 'Limpiar'
			}))
		) {
			return;
		}
		clearingCovers = true;
		error = null;
		notice = null;
		try {
			const result = await clearCoverCache();
			report = await getStorageReport();
			notice = `Caché de carátulas limpiada: ${formatBytes(result.removed_bytes)} liberados.`;
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo limpiar la caché de carátulas.');
		} finally {
			clearingCovers = false;
		}
	}

	function download(name: string) {
		window.location.href = backupDownloadUrl(name);
	}

	function formatBytes(value: number): string {
		if (!Number.isFinite(value) || value <= 0) return '0 B';
		const units = ['B', 'KB', 'MB', 'GB', 'TB'];
		let amount = value;
		let unit = 0;
		while (amount >= 1024 && unit < units.length - 1) {
			amount /= 1024;
			unit++;
		}
		return `${amount.toFixed(unit === 0 ? 0 : 1)} ${units[unit]}`;
	}

	function formatDate(value: string): string {
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '';
		return date.toLocaleString('es', {
			day: '2-digit',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	function errorMessage(cause: unknown, fallback: string): string {
		return cause instanceof Error ? cause.message : fallback;
	}
</script>

<svelte:head><title>Mantenimiento · Audiofonyx</title></svelte:head>

<div class="mx-auto max-w-[1320px]">
	{#snippet headerActions()}
		<button
			type="button"
			disabled={optimizing || loading}
			onclick={() => void optimize()}
			class="inline-flex items-center gap-1.5 rounded-full border border-line bg-surface px-4 py-2.5 text-sm text-ink transition hover:border-accent/40 disabled:opacity-40"
		>
			{#if optimizing}
				<LoaderCircle class="animate-spin" size={15} />
			{:else}
				<RefreshCw size={15} />
			{/if}
			Optimizar DB
		</button>
		<button
			type="button"
			disabled={creating || loading}
			onclick={() => void makeBackup()}
			class="inline-flex items-center gap-1.5 rounded-full bg-accent px-4 py-2.5 text-sm font-semibold text-accent-ink transition hover:bg-accent-strong disabled:opacity-40"
		>
			{#if creating}
				<LoaderCircle class="animate-spin" size={15} />
			{:else}
				<HardDriveDownload size={15} />
			{/if}
			Crear copia
		</button>
	{/snippet}

	<PageHeader
		kicker="Sistema"
		title="Cuidar la casa."
		description="Consulta el espacio que ocupa cada cosa, crea una copia consistente de SQLite y descárgala. Las pistas originales de tu biblioteca no se tocan."
		actions={headerActions}
	/>

	{#if error}
		<p
			class="mt-6 rounded-2xl border border-danger/30 bg-danger/5 px-4 py-3 text-sm text-danger"
			role="alert"
		>
			{error}
		</p>
	{/if}
	{#if notice}
		<p class="mt-6 rounded-2xl border border-mint/25 bg-mint/5 px-4 py-3 text-sm text-mint">
			{notice}
		</p>
	{/if}

	{#if loading}
		<div class="mt-8 space-y-4" aria-hidden="true">
			<div class="h-36 animate-pulse rounded-panel border border-line bg-surface"></div>
			<div class="h-56 animate-pulse rounded-panel border border-line bg-surface"></div>
		</div>
	{:else if report}
		<div class="mt-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5">
			<section class="rounded-panel border border-line bg-surface p-5 sm:p-6">
				<div class="flex items-center justify-between gap-2">
					<h2 class="font-display text-xl font-semibold tracking-[-0.025em] text-ink">
						Biblioteca
					</h2>
					<span class="text-xs text-faint">{report.library_tracks} pistas</span>
				</div>
				<p class="mt-3 font-display text-3xl font-medium tracking-[-0.04em] text-ink">
					{formatBytes(report.library_bytes)}
				</p>
				<p class="mt-1 text-xs leading-relaxed text-muted">
					{report.library_albums} álbumes · {report.library_artists} artistas
				</p>
				{#if report.missing_tracks > 0}
					<p class="mt-3 text-xs text-warning">
						{report.missing_tracks} pista(s) marcadas como ausentes; su archivo ya no está en disco.
					</p>
				{/if}
			</section>

			<section class="rounded-panel border border-line bg-surface p-5 sm:p-6">
				<div class="flex items-center justify-between gap-2">
					<h2 class="font-display text-xl font-semibold tracking-[-0.025em] text-ink">
						Base de datos
					</h2>
					<Database class="text-accent" size={18} />
				</div>
				<p class="mt-3 font-display text-3xl font-medium tracking-[-0.04em] text-ink">
					{formatBytes(report.database_bytes + report.wal_bytes + report.shm_bytes)}
				</p>
				<p class="mt-1 text-xs text-muted">
					audiofonyx.db {formatBytes(report.database_bytes)} (+ WAL {formatBytes(report.wal_bytes)},
					SHM {formatBytes(report.shm_bytes)})
				</p>
			</section>

			<section class="rounded-panel border border-line bg-surface p-5 sm:p-6">
				<div class="flex items-center justify-between gap-2">
					<h2 class="font-display text-xl font-semibold tracking-[-0.025em] text-ink">
						Herramientas
					</h2>
					<Archive class="text-accent" size={18} />
				</div>
				<p class="mt-3 font-display text-3xl font-medium tracking-[-0.04em] text-ink">
					{formatBytes(report.tools_bytes)}
				</p>
				<p class="mt-1 text-xs text-muted">yt-dlp, QuickJS-ng y sus manifiestos en data/tools.</p>
			</section>

			<section class="rounded-panel border border-line bg-surface p-5 sm:p-6">
				<div class="flex items-center justify-between gap-2">
					<h2 class="font-display text-xl font-semibold tracking-[-0.025em] text-ink">
						Copias y caché
					</h2>
					<span class="text-xs text-faint">{report.backup_count} copias</span>
				</div>
				<p class="mt-3 font-display text-3xl font-medium tracking-[-0.04em] text-ink">
					{formatBytes(report.backups_bytes)}
				</p>
				<p class="mt-1 text-xs text-muted">
					Staging: {formatBytes(report.staging_bytes)} · Carátulas: {formatBytes(
						report.covers_bytes
					)}.
				</p>
				<button
					type="button"
					disabled={clearingCovers}
					onclick={() => void clearCovers()}
					class="mt-3 inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
				>
					{#if clearingCovers}
						<LoaderCircle class="animate-spin" size={13} />
					{:else}
						<X size={13} />
					{/if}
					Limpiar caché
				</button>
			</section>

			<section class="rounded-panel border border-line bg-surface p-5 sm:p-6">
				<div class="flex items-center justify-between gap-2">
					<h2 class="font-display text-xl font-semibold tracking-[-0.025em] text-ink">
						Espacio libre
					</h2>
					<ShieldCheck class="text-accent" size={18} />
				</div>
				<p class="mt-3 font-display text-3xl font-medium tracking-[-0.04em] text-ink">
					{formatBytes(report.free_bytes)}
				</p>
				<p class="mt-1 text-xs text-muted">Disponible en el volumen del data dir.</p>
			</section>
		</div>

		<section class="mt-5 rounded-panel border border-line bg-surface p-5 sm:p-6">
			<div class="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
				<div>
					<h2 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
						Copias automáticas
					</h2>
					<p class="mt-1 max-w-2xl text-sm leading-relaxed text-muted">
						Si la última copia es más antigua que el intervalo, se crea una nueva automáticamente.
						El servidor comprueba cada minuto y se conservan las últimas 20.
					</p>
				</div>
				<div class="flex flex-wrap items-center gap-2">
					<label for="backup-interval" class="text-xs text-muted">Frecuencia</label>
					<select
						id="backup-interval"
						value={scheduleHours}
						onchange={(event) => (scheduleHours = Number(event.currentTarget.value))}
						class="h-9 rounded-full border border-line bg-canvas px-3 text-xs text-ink focus:border-accent/50 focus:outline-none"
					>
						<option value={0}>Desactivado</option>
						<option value={6}>Cada 6 horas</option>
						<option value={12}>Cada 12 horas</option>
						<option value={24}>Cada 24 horas</option>
						<option value={168}>Cada 7 días</option>
					</select>
					<button
						type="button"
						disabled={savingSchedule}
						onclick={() => void saveSchedule()}
						class="inline-flex h-9 items-center gap-1.5 rounded-full bg-accent px-4 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong disabled:opacity-40"
					>
						{#if savingSchedule}
							<LoaderCircle class="animate-spin" size={13} />
						{:else}
							Guardar
						{/if}
					</button>
				</div>
			</div>
		</section>

		<section class="mt-5 rounded-panel border border-line bg-surface p-5 sm:p-6">
			<div class="flex flex-wrap items-start justify-between gap-3">
				<div>
					<h2 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
						Copias de seguridad
					</h2>
					<p class="mt-1 text-sm text-muted">
						Una copia es un archivo SQLite completo de la base de datos. Los archivos de música no
						se incluyen.
					</p>
				</div>
				<a href={resolve('/settings')} class="text-sm text-muted transition hover:text-ink">
					Volver a Ajustes
				</a>
			</div>

			{#if report.pending_restore}
				<div
					class="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-accent/40 bg-accent/10 px-4 py-3"
				>
					<p class="text-sm text-ink">
						Restauración pendiente: <span class="font-mono">{report.pending_restore}</span>. Se
						aplicará al reiniciar el servidor y antes se guardará una copia de la base actual.
					</p>
					<button
						type="button"
						disabled={cancellingRestore}
						onclick={() => void cancelRestore()}
						class="inline-flex items-center gap-1.5 rounded-full border border-line-strong px-3 py-1.5 text-xs font-medium text-ink transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
					>
						{#if cancellingRestore}
							<LoaderCircle class="animate-spin" size={13} />
						{:else}
							<X size={13} />
						{/if}
						Cancelar restauración
					</button>
				</div>
			{/if}

			{#if report.backups.length === 0}
				<p
					class="mt-5 rounded-xl border border-dashed border-line-strong px-4 py-8 text-center text-sm text-muted"
				>
					Todavía no hay copias. Crea la primera con el botón «Crear copia».
				</p>
			{:else}
				<ul class="mt-4 divide-y divide-line/70">
					{#each report.backups as backup (backup.name)}
						<li class="flex flex-col gap-3 py-3 sm:flex-row sm:items-center sm:justify-between">
							<div class="min-w-0">
								<p class="truncate font-mono text-sm text-ink">{backup.name}</p>
								<p class="mt-0.5 text-xs text-faint">
									{formatDate(backup.modified_at)} · {formatBytes(backup.size_bytes)} ·
									<span class="font-mono" title={`SHA-256: ${backup.sha256}`}>
										sha256 {backup.sha256.slice(0, 12)}…
									</span>
								</p>
							</div>
							<div class="flex shrink-0 items-center gap-2">
								<button
									type="button"
									disabled={verifying === backup.name || restoring === backup.name}
									onclick={() => void verify(backup.name)}
									class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:text-ink disabled:opacity-40"
								>
									{#if verifying === backup.name}
										<LoaderCircle class="animate-spin" size={13} />
									{:else}
										<ShieldCheck size={13} />
									{/if}
									Verificar
								</button>
								<button
									type="button"
									disabled={restoring === backup.name || report.pending_restore === backup.name}
									onclick={() => void restoreBackup(backup.name)}
									class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:border-accent/50 hover:text-accent disabled:opacity-40"
								>
									{#if restoring === backup.name}
										<LoaderCircle class="animate-spin" size={13} />
									{:else}
										<Archive size={13} />
									{/if}
									Restaurar
								</button>
								<button
									type="button"
									onclick={() => download(backup.name)}
									class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:text-ink"
								>
									<Download size={13} /> Descargar
								</button>
								<button
									type="button"
									disabled={deleting === backup.name}
									onclick={() => void removeBackup(backup.name)}
									class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:border-danger/40 hover:text-danger disabled:opacity-40"
								>
									{#if deleting === backup.name}
										<LoaderCircle class="animate-spin" size={13} />
									{:else}
										<X size={13} />
									{/if}
									Borrar
								</button>
							</div>
						</li>
					{/each}
				</ul>
			{/if}

			<p
				class="mt-4 rounded-xl border border-line bg-canvas/40 px-4 py-3 text-xs leading-relaxed text-muted"
			>
				«Restaurar» verifica la copia y la deja programada; al reiniciar el servidor se guarda una
				copia previa de <code class="text-ink/80">audiofonyx.db</code> y se sustituye por la copia elegida.
				También puedes descargar una copia y restaurarla manualmente con el servidor parado. Se conservan
				las últimas 20 copias y cada una muestra su SHA-256.
			</p>
		</section>
		{#if report.folders && report.folders.length > 0}
			<section class="mt-5 rounded-panel border border-line bg-surface p-5 sm:p-6">
				<h2 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
					Carpetas de biblioteca
				</h2>
				<ul class="mt-3 divide-y divide-line/70">
					{#each report.folders as folder (folder.path)}
						<li class="flex flex-col gap-1 py-3 sm:flex-row sm:items-center sm:justify-between">
							<span class="min-w-0 truncate font-mono text-xs text-ink">{folder.path}</span>
							<span class="shrink-0 text-sm font-medium text-muted">
								{formatBytes(folder.bytes)}
							</span>
						</li>
					{/each}
				</ul>
			</section>
		{/if}
	{/if}
</div>
