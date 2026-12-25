<script lang="ts">
	import { formatLocalDate, locale, tr } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import {
		DatabaseBackup,
		Download,
		HardDrive,
		LoaderCircle,
		Plus,
		ShieldCheck,
		Trash2,
		Wrench
	} from '@lucide/svelte';
	import HeroCard from '#lib/components/HeroCard.svelte';
	import { momentLabel } from '#lib/relative-time.js';
	import SettingsFrame from '#lib/components/SettingsFrame.svelte';
	import { formatBytes } from '#lib/format.js';
	import {
		backupDownloadUrl,
		cancelPendingRestore,
		clearCoverCache,
		type CoverRepair,
		createBackup,
		deleteBackup,
		getBackupSchedule,
		getCoverRepair,
		startCoverRepair,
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
	let repair = $state.raw<CoverRepair>();
	let startingRepair = $state(false);
	let repairTimer: ReturnType<typeof setTimeout> | undefined;
	let scheduleHours = $state(0);
	let savingSchedule = $state(false);
	/** How many copies are kept, and how many the list shows before it is opened. */
	const kept = 20;
	const shown = 4;
	let allBackups = $state(false);

	onMount(() => {
		void load();
		void followRepair();
		return () => clearTimeout(repairTimer);
	});

	/** Reads the progress of a repair and keeps reading while it runs. */
	async function followRepair() {
		clearTimeout(repairTimer);
		repair = await getCoverRepair().catch(() => repair);
		if (repair?.running) repairTimer = setTimeout(() => void followRepair(), 1500);
	}

	async function repairCovers() {
		if (startingRepair || repair?.running) return;
		if (
			!(await askConfirm({
				title: tr('maintenance.repairCovers'),
				message: tr('maintenance.repairConfirm'),
				confirmLabel: tr('maintenance.repair')
			}))
		) {
			return;
		}
		startingRepair = true;
		error = null;
		notice = null;
		try {
			repair = await startCoverRepair();
			await followRepair();
		} catch (cause) {
			error = errorMessage(cause, tr('maintenance.repairError'));
		} finally {
			startingRepair = false;
		}
	}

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

	const occupied = $derived(
		parts.reduce((sum, part) => (part.id === 'free' ? sum : sum + part.bytes), 0)
	);
	const backups = $derived(report?.backups ?? []);
	const latest = $derived(backups[0]?.modified_at);
	/** When the server will make the next copy by itself, if it is not already due. */
	const next = $derived.by(() => {
		if (!latest || scheduleHours === 0) return '';
		const time = new Date(latest).getTime() + scheduleHours * 3_600_000;
		return time > Date.now() ? momentLabel(time, locale.language) : '';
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
		disabled={creating}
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

{#snippet schedule()}
	<div class="kept">
		<span class="slots" aria-hidden="true">
			{#each { length: kept }, i (i)}<i class:on={i < backups.length}></i>{/each}
		</span>
		<small title={tr('maintenance.kept')}>
			{tr('maintenance.slots', { count: backups.length, total: kept })}
		</small>
	</div>
	<label title={tr('maintenance.autoHelp')}>
		<small>{tr('maintenance.auto')}</small>
		<select
			class="ui-select"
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
	</label>
{/snippet}

<SettingsFrame
	area="admin"
	current="copias"
	{error}
	{notice}
	onretry={report ? undefined : () => void load()}
>
	{#if loading}
		<div class="ui-sheet h-64 motion-safe:animate-pulse" aria-hidden="true"></div>
		<div class="ui-sheet h-36 motion-safe:animate-pulse" aria-hidden="true"></div>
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

		<HeroCard
			tone={latest ? 'ok' : 'warn'}
			icon={ShieldCheck}
			title={latest
				? tr('maintenance.lastCopy', { date: momentLabel(latest, locale.language) })
				: tr('maintenance.empty')}
			said={!latest
				? tr('maintenance.risk')
				: next
					? tr('maintenance.nextCopy', { date: next })
					: scheduleHours === 0
						? tr('maintenance.autoOff')
						: ''}
			actions={createAction}
			foot={schedule}
		>
			<p>{tr('maintenance.backupHelp')}</p>
		</HeroCard>

		<section class="ui-panel" aria-labelledby="disk-heading">
			<h2 id="disk-heading" class="ui-panel__title">
				<HardDrive size={17} aria-hidden="true" />{tr('maintenance.storage')}
				<small>{`Audiofonyx · ${size(occupied)}`}</small>
			</h2>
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
				<p class="missing">{tr('maintenance.missing', { count: report.missing_tracks })}</p>
			{/if}
		</section>

		<div class="ui-grid ui-grid--wide">
			<section class="ui-panel" aria-labelledby="backups-heading">
				<h2 id="backups-heading" class="ui-panel__title">
					<DatabaseBackup size={17} aria-hidden="true" />{tr('maintenance.list')}
				</h2>
				{#if backups.length === 0}<p>{tr('maintenance.kept')}</p>{/if}
				<ul class="ui-list">
					{#each allBackups ? backups : backups.slice(0, shown) as backup (backup.name)}
						{@const working = [verifying, restoring, deleting].includes(backup.name)}
						<li>
							<span class="ui-text">
								<b title={`SHA-256: ${backup.sha256}`}>{formatDate(backup.modified_at)}</b>
								<small title={backup.name}>
									{size(backup.size_bytes)} · <bdi>{backup.name}</bdi>
								</small>
							</span>
							<span class="tools">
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
				{#if backups.length > shown && !allBackups}
					<div class="ui-panel__foot">
						<button type="button" class="ui-link" onclick={() => (allBackups = true)}>
							{tr('shared.seeAllCount', { count: backups.length })}
						</button>
					</div>
				{/if}
			</section>
			<section class="ui-panel" aria-labelledby="care-heading">
				<h2 id="care-heading" class="ui-panel__title">
					<Wrench size={17} aria-hidden="true" />{tr('maintenance.title')}
				</h2>
				<h3>{tr('maintenance.database')}</h3>
				<p>{tr('maintenance.optimizeHelp')}</p>
				<button
					type="button"
					class="ui-button ui-button--small care"
					disabled={optimizing}
					onclick={() => void optimize()}
				>
					{tr('maintenance.optimize')}
				</button>
				<h3>{tr('maintenance.clearCovers')}</h3>
				<p>{tr('maintenance.cacheHelp')}</p>
				<button
					type="button"
					class="ui-button ui-button--small care"
					disabled={clearingCovers || report.covers_bytes === 0}
					onclick={() => void clearCovers()}
				>
					{tr('maintenance.clear')} · {size(report.covers_bytes)}
				</button>
				<h3>{tr('maintenance.repairCovers')}</h3>
				<p>{tr('maintenance.repairHelp')}</p>
				<button
					type="button"
					class="ui-button ui-button--small care"
					disabled={startingRepair || repair?.running}
					onclick={() => void repairCovers()}
				>
					{repair?.running
						? tr('maintenance.repairProgress', { done: repair.done, total: repair.total })
						: tr('maintenance.repair')}
				</button>
				{#if repair && !repair.running && repair.done > 0}
					<p role="status">
						{tr('maintenance.repairResult', {
							repaired: repair.repaired,
							joined: repair.joined,
							failed: repair.failed
						})}
					</p>
				{/if}
			</section>
		</div>
	{/if}
</SettingsFrame>

<style>
	.pending {
		border-color: color-mix(in srgb, var(--warning) 45%, var(--line));
		color: var(--ink);
	}
	.kept {
		display: flex;
		flex: 1;
		align-items: center;
		gap: 0.8125rem;
		min-width: 0;
	}
	.slots {
		display: flex;
		flex: 1;
		gap: 4px;
		max-width: 20.5rem;
		height: 2.125rem;
	}
	.slots i {
		flex: 1;
		border-radius: 4px;
		background: var(--line-strong);
	}
	.slots .on {
		background: var(--native-mint);
	}
	.missing {
		color: var(--warning);
	}
	.tools {
		display: flex;
		flex: none;
		align-items: center;
		gap: 0.25rem;
		margin-inline-start: auto;
	}
	.care {
		align-self: flex-start;
		margin-top: 0.75rem;
	}
	.care + p[role='status'] {
		margin-top: 0.5rem;
	}
	.care + h3 {
		margin-top: 1.25rem;
	}
	.bar {
		display: flex;
		gap: 2px;
		height: 1.375rem;
		margin-block: 1.125rem 1rem;
		overflow: hidden;
		border-radius: 0.5rem;
	}
	.bar i {
		flex: 1 1 0;
		min-width: 3px;
	}
	[data-part] {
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
		font-size: 1.125rem;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}
	@container (max-width: 1000px) {
		dl {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
	@container (max-width: 760px) {
		.kept {
			flex-basis: 100%;
		}
		.slots {
			max-width: none;
		}
	}
	@container (max-width: 600px) {
		dl {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
