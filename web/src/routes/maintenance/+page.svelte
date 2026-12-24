<script lang="ts">
	import { formatLocalDate, locale, tr } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import {
		DatabaseBackup,
		Download,
		LoaderCircle,
		Plus,
		RefreshCw,
		ShieldCheck,
		Trash2,
		Wrench
	} from '@lucide/svelte';
	import SettingsFrame from '#lib/components/SettingsFrame.svelte';
	import { formatBytes } from '#lib/format.js';
	import {
		backupDownloadUrl,
		cancelPendingRestore,
		clearCoverCache,
		createBackup,
		deleteBackup,
		getBackupSchedule,
		getMusicLibrarySummary,
		getStorageReport,
		optimizeDatabase,
		scheduleRestore,
		setBackupSchedule,
		verifyBackup,
		type MusicLibrarySummary,
		type StorageReport
	} from '#lib/api/client.js';

	let report = $state<StorageReport | null>(null);
	let library = $state.raw<MusicLibrarySummary>();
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
			library = await getMusicLibrarySummary().catch(() => undefined);
		} catch (cause) {
			error = errorMessage(cause, tr('maintenance.loadError'));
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
			notice = tr('maintenance.created', { name: backup.name });
		} catch (cause) {
			error = errorMessage(cause, tr('maintenance.createError'));
		} finally {
			creating = false;
		}
	}

	async function removeBackup(name: string) {
		if (
			!(await askConfirm({
				title: tr('maintenance.deleteTitle'),
				message: tr('maintenance.deleteConfirm', { name }),
				confirmLabel: tr('maintenance.delete'),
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
			notice = tr('maintenance.deleted', { name });
		} catch (cause) {
			error = errorMessage(cause, tr('maintenance.deleteError'));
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
			notice = tr('maintenance.optimized');
		} catch (cause) {
			error = errorMessage(cause, tr('maintenance.optimizeError'));
		} finally {
			optimizing = false;
		}
	}

	async function saveSchedule(hours: number) {
		if (savingSchedule) return;
		const before = scheduleHours;
		scheduleHours = hours;
		savingSchedule = true;
		error = null;
		notice = null;
		try {
			const result = await setBackupSchedule(scheduleHours);
			scheduleHours = result.interval_hours;
			notice =
				result.interval_hours === 0
					? tr('maintenance.autoOff')
					: tr('maintenance.autoEvery', { hours: result.interval_hours });
		} catch (cause) {
			scheduleHours = before;
			error = errorMessage(cause, tr('maintenance.scheduleError'));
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
				notice = tr('maintenance.valid', {
					name,
					schema: verification.schema_version,
					hash: verification.sha256.slice(0, 12)
				});
			} else {
				error = tr('maintenance.invalid', {
					name,
					reason: verification.detail || tr('maintenance.integrityError')
				});
			}
		} catch (cause) {
			error = errorMessage(cause, tr('maintenance.verifyError'));
		} finally {
			verifying = null;
		}
	}

	async function restoreBackup(name: string) {
		if (restoring) return;
		if (
			!(await askConfirm({
				title: tr('maintenance.scheduleRestore'),
				message: tr('maintenance.restoreConfirm', { name }),
				confirmLabel: tr('maintenance.schedule'),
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
			notice = tr('maintenance.restoreScheduled', { name });
		} catch (cause) {
			error = errorMessage(cause, tr('maintenance.restoreError'));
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
			notice = tr('maintenance.restoreCancelled');
		} catch (cause) {
			error = errorMessage(cause, tr('maintenance.cancelError'));
		} finally {
			cancellingRestore = false;
		}
	}

	async function clearCovers() {
		if (clearingCovers) return;
		if (
			!(await askConfirm({
				title: tr('maintenance.clearCovers'),
				message: tr('maintenance.clearConfirm'),
				confirmLabel: tr('maintenance.clear')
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
			notice = tr('maintenance.cacheCleared', { size: size(result.removed_bytes) });
		} catch (cause) {
			error = errorMessage(cause, tr('maintenance.clearError'));
		} finally {
			clearingCovers = false;
		}
	}

	function download(name: string) {
		window.location.href = backupDownloadUrl(name);
	}

	const size = (bytes: number) => formatBytes(bytes, locale.language);

	/** What fills the disk, and what is left of it. */
	const parts = $derived.by(() => {
		if (!report) return [];
		const podcasts = library?.podcasts.sizeBytes ?? 0;
		return [
			{
				id: 'music',
				label: tr('settings.music'),
				bytes: library?.sizeBytes ?? report.library_bytes
			},
			{ id: 'podcasts', label: tr('nav.podcasts'), bytes: podcasts },
			{
				id: 'database',
				label: tr('maintenance.database'),
				bytes: report.database_bytes + report.wal_bytes + report.shm_bytes
			},
			{
				id: 'cache',
				label: tr('maintenance.cache'),
				bytes: report.backups_bytes + report.covers_bytes + report.staging_bytes
			},
			{ id: 'tools', label: tr('maintenance.tools'), bytes: report.tools_bytes },
			{ id: 'free', label: tr('serverInfo.free'), bytes: report.free_bytes }
		];
	});

	function formatDate(value: string): string {
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '';
		return formatLocalDate(date, {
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

{#snippet createAction()}
	<button
		type="button"
		class="ui-button ui-button--main"
		disabled={creating || loading}
		onclick={() => void makeBackup()}
	>
		{#if creating}
			<LoaderCircle class="motion-safe:animate-spin" size={15} aria-hidden="true" />
		{:else}
			<Plus size={15} aria-hidden="true" />
		{/if}
		{tr('maintenance.create')}
	</button>
{/snippet}

<SettingsFrame
	area="admin"
	current="copias"
	{error}
	{notice}
	onretry={report ? undefined : () => void load()}
	action={createAction}
>
	{#if loading}
		<div class="ui-sheet h-36 motion-safe:animate-pulse" aria-hidden="true"></div>
		<div class="ui-sheet h-56 motion-safe:animate-pulse" aria-hidden="true"></div>
	{:else if report}
		{#if report.pending_restore}
			<div class="ui-alert pending" role="status">
				<p>{tr('maintenance.pending', { name: report.pending_restore })}</p>
				<button
					type="button"
					class="ui-button ui-button--small"
					disabled={cancellingRestore}
					onclick={() => void cancelRestore()}
				>
					{tr('maintenance.cancelRestore')}
				</button>
			</div>
		{/if}

		<section class="ui-sheet disk" aria-labelledby="disk-heading">
			<h2 id="disk-heading" class="ui-sheet__title">{tr('maintenance.storage')}</h2>
			<div class="bar" aria-hidden="true">
				{#each parts as part (part.id)}
					{#if part.bytes > 0}<i data-part={part.id} style:flex-grow={part.bytes}></i>{/if}
				{/each}
			</div>
			<dl>
				{#each parts as part (part.id)}
					<div title={part.id === 'free' ? tr('maintenance.freeHelp') : undefined}>
						<dt><i data-part={part.id} aria-hidden="true"></i>{part.label}</dt>
						<dd>{size(part.bytes)}</dd>
					</div>
				{/each}
			</dl>
			{#if report.missing_tracks > 0}
				<p class="text-warning">{tr('maintenance.missing', { count: report.missing_tracks })}</p>
			{/if}
		</section>

		<section class="ui-sheet">
			<ul>
				<li class="ui-row">
					<span class="ui-row__icon"><RefreshCw size={18} aria-hidden="true" /></span>
					<span class="ui-text">
						<b>{tr('maintenance.auto')}</b>
						<small title={tr('maintenance.autoHelp')}>{tr('maintenance.kept')}</small>
					</span>
					<select
						class="ui-select"
						aria-label={`${tr('maintenance.auto')}: ${tr('maintenance.frequency')}`}
						value={scheduleHours}
						disabled={savingSchedule}
						onchange={(event) => void saveSchedule(Number(event.currentTarget.value))}
					>
						<option value={0}>{tr('maintenance.disabled')}</option>
						<option value={6}>{tr('maintenance.six')}</option>
						<option value={12}>{tr('maintenance.twelve')}</option>
						<option value={24}>{tr('maintenance.day')}</option>
						<option value={168}>{tr('maintenance.week')}</option>
					</select>
				</li>
				{#each report.backups as backup (backup.name)}
					{@const working = [verifying, restoring, deleting].includes(backup.name)}
					<li class="ui-row">
						<span class="ui-row__icon"><DatabaseBackup size={18} aria-hidden="true" /></span>
						<span class="ui-text">
							<b title={`SHA-256: ${backup.sha256}`}>{formatDate(backup.modified_at)}</b>
							<small title={backup.name}>
								{size(backup.size_bytes)} · <bdi>{backup.name}</bdi>
							</small>
						</span>
						<span class="ui-row__actions">
							<button
								type="button"
								class="ui-icon-button"
								disabled={working}
								aria-label={`${tr('maintenance.verify')}: ${backup.name}`}
								title={tr('maintenance.verify')}
								onclick={() => void verify(backup.name)}
							>
								{#if verifying === backup.name}
									<LoaderCircle class="motion-safe:animate-spin" size={16} aria-hidden="true" />
								{:else}
									<ShieldCheck size={16} aria-hidden="true" />
								{/if}
							</button>
							<button
								type="button"
								class="ui-icon-button"
								aria-label={`${tr('maintenance.download')}: ${backup.name}`}
								title={tr('maintenance.download')}
								onclick={() => download(backup.name)}
							>
								<Download size={16} aria-hidden="true" />
							</button>
							<button
								type="button"
								class="ui-button ui-button--small"
								aria-label={`${tr('maintenance.restore')}: ${backup.name}`}
								disabled={working}
								onclick={() => void restoreBackup(backup.name)}
							>
								{tr('maintenance.restore')}
							</button>
							<button
								type="button"
								class="ui-icon-button ui-icon-button--danger"
								disabled={working}
								aria-label={`${tr('maintenance.delete')}: ${backup.name}`}
								title={tr('maintenance.delete')}
								onclick={() => void removeBackup(backup.name)}
							>
								<Trash2 size={16} aria-hidden="true" />
							</button>
						</span>
					</li>
				{/each}
			</ul>
			{#if report.backups.length === 0}
				<div class="ui-empty none">
					<b>{tr('maintenance.empty')}</b>
					<p>{tr('maintenance.backupHelp')}</p>
				</div>
			{/if}
		</section>

		<section class="ui-sheet">
			<div class="ui-row">
				<span class="ui-row__icon"><Wrench size={18} aria-hidden="true" /></span>
				<span class="ui-text">
					<b>{tr('maintenance.title')}</b>
					<small>{tr('maintenance.description')}</small>
				</span>
				<span class="ui-row__actions">
					<button
						type="button"
						class="ui-button ui-button--small"
						disabled={clearingCovers}
						onclick={() => void clearCovers()}
					>
						{tr('maintenance.clearCache')}
					</button>
					<button
						type="button"
						class="ui-button ui-button--small"
						disabled={optimizing}
						onclick={() => void optimize()}
					>
						{tr('maintenance.optimize')}
					</button>
				</span>
			</div>
		</section>
	{/if}
</SettingsFrame>

<style>
	.pending {
		border-color: color-mix(in srgb, var(--warning) 45%, var(--line));
		color: var(--ink);
	}
	.disk {
		padding: 1.125rem;
	}
	.disk > p {
		margin-top: 0.75rem;
		font-size: 0.8125rem;
	}
	.bar {
		display: flex;
		gap: 2px;
		height: 14px;
		margin-block: 0.9rem 1rem;
		overflow: hidden;
		border-radius: 0.4rem;
	}
	.bar i {
		flex: 1 1 0;
		min-width: 3px;
	}
	i {
		background: var(--part);
	}
	[data-part='music'] {
		--part: var(--storage-music);
	}
	[data-part='podcasts'] {
		--part: var(--storage-podcasts);
	}
	[data-part='database'] {
		--part: var(--storage-database);
	}
	[data-part='cache'] {
		--part: var(--storage-cache);
	}
	[data-part='tools'] {
		--part: var(--storage-tools);
	}
	[data-part='free'] {
		--part: var(--line-strong);
	}
	dl {
		display: grid;
		grid-template-columns: repeat(6, minmax(0, 1fr));
		gap: 0.75rem;
	}
	dt {
		display: flex;
		align-items: center;
		gap: 0.45rem;
		color: var(--muted);
		font-size: 0.78rem;
	}
	dt i {
		flex: none;
		width: 0.6rem;
		height: 0.6rem;
		border-radius: 0.2rem;
	}
	dd {
		margin-top: 0.15rem;
		color: var(--ink);
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}
	.none {
		padding-block: 2.25rem;
		border-top: 1px solid var(--line);
	}
	@container (max-width: 820px) {
		dl {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
	@container (max-width: 600px) {
		dl {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
