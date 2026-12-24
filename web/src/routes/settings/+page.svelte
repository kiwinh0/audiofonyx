<script lang="ts">
	import { locale, pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { onDestroy, onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { copyIssuedToken } from '#lib/copy-issued-token.js';
	import { formatBytes } from '#lib/format.js';
	import {
		Copy,
		FolderPlus,
		KeyRound,
		ListChecks,
		LoaderCircle,
		Music2,
		Podcast,
		Radio,
		RefreshCw,
		Trash2
	} from '@lucide/svelte';
	import HeroCard from '#lib/components/HeroCard.svelte';
	import ServerMetrics from '#lib/components/ServerMetrics.svelte';
	import ServerUpdates from '#lib/components/ServerUpdates.svelte';
	import ServerOverview from '#lib/components/ServerOverview.svelte';
	import SettingsFrame from '#lib/components/SettingsFrame.svelte';
	import Modal from '#lib/components/Modal.svelte';
	import {
		ApiError,
		getAuthStatus,
		getLibrarySettings,
		getMusicLibrarySummary,
		getScanStatus,
		getSubsonicSettings,
		startScan,
		updateLibrarySettings,
		updateSubsonicSettings,
		type DirectoryKind,
		type LibraryDirectory,
		type MusicLibrarySummary,
		type ScanStatus,
		type SubsonicSettings
	} from '#lib/api/client.js';

	let subsonic = $state<SubsonicSettings | null>(null);
	let username = $state('admin');
	let password = $state('');
	let origin = $state('');
	let loading = $state(true);
	let saving = $state(false);
	let error = $state<string | null>(null);
	let success = $state<string | null>(null);
	let directories = $state<LibraryDirectory[]>([]);
	let newDirectory = $state('');
	let newDirectoryKind = $state<DirectoryKind>('music');
	let folderModalOpen = $state(false);
	let savingDirectory = $state(false);
	let settingsError = $state<string | null>(null);
	let adminAllowed = $state<boolean | null>(null);
	let fragmentSection = $state('');
	const sections = ['biblioteca', 'subsonic', 'servidor'];
	let section = $derived.by(() => {
		const requested = page.url.searchParams.get('seccion') ?? fragmentSection;
		return sections.includes(requested) ? requested : 'biblioteca';
	});
	let summary = $state.raw<MusicLibrarySummary>();
	let scanning = $state(false);
	let scanTimer: ReturnType<typeof setTimeout>;
	let host = $state('');
	let credentialsOpen = $state(false);
	let credentialsError = $state<string | null>(null);
	let addressField = $state<HTMLTextAreaElement>();
	let addressCopied = $state(false);

	onMount(() => {
		origin = window.location.origin;
		const readFragment = () => {
			fragmentSection = window.location.hash.slice(1);
		};
		readFragment();
		window.addEventListener('hashchange', readFragment);
		const controller = new AbortController();
		void getAuthStatus(controller.signal)
			.then((status) => {
				if (controller.signal.aborted) return;
				adminAllowed = status.authenticated && status.user?.role === 'admin';
				if (adminAllowed) void load();
			})
			.catch(() => {
				if (!controller.signal.aborted) adminAllowed = false;
			});
		return () => {
			controller.abort();
			window.removeEventListener('hashchange', readFragment);
		};
	});

	async function load() {
		loading = true;
		error = null;
		try {
			const [settings, librarySettings] = await Promise.all([
				getSubsonicSettings(),
				getLibrarySettings()
			]);
			subsonic = settings;
			directories = librarySettings.directories;
			if (settings.username) username = settings.username;
			void readSummary();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('settings.loadError');
		} finally {
			loading = false;
		}
	}

	/** What each folder holds is a detail: without it the folders are still listed. */
	async function readSummary() {
		try {
			summary = await getMusicLibrarySummary();
		} catch {
			summary = undefined;
		}
	}

	/** The server lists its music folders by path and does not repeat the paths. */
	function contents(directory: LibraryDirectory): { count: string; bytes: number } | undefined {
		if (!summary) return;
		const same = directories.filter(({ kind }) => kind === directory.kind);
		if (directory.kind === 'podcasts') {
			if (same.length > 1) return;
			const { downloaded, sizeBytes } = summary.podcasts;
			return {
				count: pluralMessage(downloaded, 'home.episodeOne', 'home.episodeMany'),
				bytes: sizeBytes
			};
		}
		const paths = same.map(({ path }) => path).toSorted((a, b) => (a < b ? -1 : 1));
		const folder = summary.folders[paths.indexOf(directory.path)];
		if (!folder || summary.folders.length !== paths.length) return;
		return {
			count: pluralMessage(folder.tracks, 'shared.songOne', 'shared.songMany'),
			bytes: folder.sizeBytes
		};
	}

	/** All the audio of the server, which the bar of each folder is a part of. */
	const audioBytes = $derived(summary ? summary.sizeBytes + summary.podcasts.sizeBytes : 0);
	const percentage = $derived(
		new Intl.NumberFormat(locale.language, { style: 'percent', maximumFractionDigits: 0 })
	);

	async function scan() {
		scanning = true;
		settingsError = null;
		success = null;
		try {
			await follow(await startScan());
		} catch (cause) {
			// Another scan was already under way: this page follows that one.
			if (cause instanceof ApiError && cause.code === 'scan_in_progress') await followAgain();
			else scanFailed(cause instanceof Error ? cause.message : tr('library.scanStartError'));
		}
	}

	async function follow(status: ScanStatus) {
		if (status.state === 'running') {
			scanTimer = setTimeout(() => void followAgain(), 1000);
			return;
		}
		if (status.state === 'failed') {
			scanFailed(status.error || tr('library.scanFailed'));
			return;
		}
		scanning = false;
		success = tr('library.scanComplete');
		await readSummary();
	}

	async function followAgain() {
		try {
			await follow(await getScanStatus());
		} catch (cause) {
			scanFailed(cause instanceof Error ? cause.message : tr('library.scanFailed'));
		}
	}

	function scanFailed(message: string) {
		scanning = false;
		settingsError = message;
	}

	onDestroy(() => clearTimeout(scanTimer));

	const tokensPage = $derived(`${tr('account.heading')} › ${tr('account.tokens')}`);
	const joined = (...parts: string[]) => parts.filter(Boolean).join(' · ');

	async function copyAddress() {
		if (!addressField) return;
		addressCopied = (await copyIssuedToken(addressField)) === 'copied';
		success = tr(addressCopied ? 'action.copied' : 'credentials.copySelected');
	}

	function openCredentials() {
		password = '';
		success = null;
		credentialsError = null;
		credentialsOpen = true;
	}

	function closeCredentials() {
		if (saving) return;
		password = '';
		credentialsOpen = false;
	}

	async function save() {
		credentialsError = null;
		success = null;
		if (!username.trim() || !password) {
			credentialsError = tr('settings.needCredentials');
			return;
		}
		saving = true;
		try {
			subsonic = await updateSubsonicSettings(username.trim(), password);
			saving = false;
			closeCredentials();
			success = tr('settings.saved');
		} catch (cause) {
			credentialsError = cause instanceof Error ? cause.message : tr('settings.saveError');
		} finally {
			saving = false;
		}
	}

	async function saveDirectories(next: LibraryDirectory[]): Promise<boolean> {
		savingDirectory = true;
		settingsError = null;
		try {
			const result = await updateLibrarySettings(next);
			directories = result.directories;
			void readSummary();
			return true;
		} catch (cause) {
			settingsError = cause instanceof Error ? cause.message : tr('settings.foldersError');
			return false;
		} finally {
			savingDirectory = false;
		}
	}

	async function addDirectory() {
		const value = newDirectory.trim();
		if (!value) return;
		if (await saveDirectories([...directories, { path: value, kind: newDirectoryKind }])) {
			newDirectory = '';
			folderModalOpen = false;
		}
	}

	function openFolderModal(kind: DirectoryKind) {
		newDirectory = '';
		newDirectoryKind = kind;
		settingsError = null;
		folderModalOpen = true;
	}

	function closeFolderModal() {
		if (savingDirectory) return;
		folderModalOpen = false;
		settingsError = null;
	}

	async function removeDirectory(path: string) {
		const confirmed = await askConfirm({
			title: tr('settings.removeFolder', { path }),
			message: tr('settings.removeFolderHelp'),
			confirmLabel: tr('shared.remove')
		});
		if (!confirmed) return;
		await saveDirectories(directories.filter((entry) => entry.path !== path));
	}

	/** Downloads go to the first folder of their kind. */
	const isDestination = (directory: LibraryDirectory) =>
		directories.find(({ kind }) => kind === directory.kind)?.path === directory.path;

	// The automatic folder can go once there is another one for the same content.
	const removable = (directory: LibraryDirectory) =>
		!directory.automatic ||
		directories.some(({ path, kind }) => path !== directory.path && kind === directory.kind);

	async function changeDirectoryKind(directory: LibraryDirectory, select: HTMLSelectElement) {
		const kind = select.value as DirectoryKind;
		const saved = await saveDirectories(
			directories.map((entry) => (entry.path === directory.path ? { ...entry, kind } : entry))
		);
		if (!saved) select.value = directory.kind;
	}
</script>

{#snippet scanAction()}
	<button
		type="button"
		class="ui-button"
		disabled={scanning || loading || directories.length === 0}
		onclick={() => void scan()}
	>
		<span class:motion-safe:animate-spin={scanning}>
			<RefreshCw size={15} aria-hidden="true" />
		</span>
		{tr(scanning ? 'library.scanning' : 'library.scanAction')}
	</button>
{/snippet}

{#snippet folderCard(directory: LibraryDirectory)}
	{@const TypeIcon = directory.kind === 'podcasts' ? Podcast : Music2}
	{@const held = contents(directory)}
	{@const percent = held && audioBytes > 0 ? held.bytes / audioBytes : 0}
	{@const destination = isDestination(directory)}
	<li class={['ui-panel', destination && 'ui-panel--now']}>
		<div class="ui-panel__top">
			<span class="ui-tile"><TypeIcon size={21} aria-hidden="true" /></span>
			<span class="tools">
				{#if !directory.automatic}
					<select
						class="ui-select"
						aria-label={tr('settings.folderType', { path: directory.path })}
						value={directory.kind}
						disabled={savingDirectory}
						onchange={(event) => void changeDirectoryKind(directory, event.currentTarget)}
					>
						<option value="music">{tr('settings.music')}</option>
						<option value="podcasts">{tr('settings.podcasts')}</option>
					</select>
				{/if}
				{#if removable(directory)}
					<button
						type="button"
						class="ui-icon-button ui-icon-button--danger"
						aria-label={tr('settings.removeFolder', { path: directory.path })}
						title={tr('shared.remove')}
						disabled={savingDirectory}
						onclick={() => void removeDirectory(directory.path)}
					>
						<Trash2 size={16} aria-hidden="true" />
					</button>
				{/if}
			</span>
		</div>
		<h3><bdi>{directory.path}</bdi></h3>
		<p title={directory.automatic ? tr('settings.autoHelp') : undefined}>
			{joined(held?.count ?? '', directory.automatic ? tr('settings.automatic') : '') || '—'}
		</p>
		{#if held}
			<div class="ui-share">
				<span>{formatBytes(held.bytes, locale.language)}</span>
				<span>{percentage.format(percent)}</span>
				<span class="ui-meter" data-kind={directory.kind}>
					<i style:width={`${percent * 100}%`}></i>
				</span>
			</div>
		{/if}
		<div class="ui-panel__foot">
			{#if destination}
				<span class="ui-tag ui-tag--ok">{tr('settings.destination')}</span>
			{:else}
				<button
					type="button"
					class="ui-button ui-button--small"
					disabled={savingDirectory}
					onclick={() =>
						void saveDirectories([
							directory,
							...directories.filter(({ path }) => path !== directory.path)
						])}
				>
					{tr('settings.useForDownloads')}
				</button>
			{/if}
		</div>
	</li>
{/snippet}

{#snippet address()}
	<div class="address">
		<textarea
			bind:this={addressField}
			value={origin}
			readonly
			rows="1"
			dir="ltr"
			spellcheck="false"
			aria-label={tr('settings.clientUrl')}></textarea>
		<button
			type="button"
			class="ui-button ui-button--main ui-button--small"
			onclick={() => void copyAddress()}
		>
			<Copy size={14} aria-hidden="true" />
			{tr(addressCopied ? 'action.copied' : 'action.copy')}
		</button>
	</div>
{/snippet}

{#if adminAllowed === null}
	<p class="text-sm text-muted" role="status">{tr('settings.checking')}</p>
{:else if !adminAllowed}
	<div class="ui-page">
		<header class="ui-heading"><h1>{tr('settings.admin')}</h1></header>
		<section class="ui-sheet ui-empty">
			<p>{tr('settings.denied')}</p>
			<div><a class="ui-button" href={resolve('/')}>{tr('settings.home')}</a></div>
		</section>
	</div>
{:else}
	<SettingsFrame
		area="admin"
		current={section}
		error={error ?? (folderModalOpen ? null : settingsError)}
		notice={success}
		onretry={error ? () => void load() : undefined}
		action={section === 'biblioteca' ? scanAction : undefined}
	>
		{#if section === 'servidor'}
			<ServerUpdates />
			<ServerMetrics bind:host />
			<ServerOverview {host} />
		{:else if loading}
			<div class="ui-sheet h-48 motion-safe:animate-pulse" aria-hidden="true"></div>
		{:else if section === 'biblioteca'}
			{#each ['music', 'podcasts'] as const as kind (kind)}
				<section aria-labelledby={`folders-${kind}`}>
					<div class="ui-section-head">
						<h2 id={`folders-${kind}`}>
							{tr(kind === 'music' ? 'settings.music' : 'settings.podcasts')}
						</h2>
						{#if summary}
							<span class="ui-help">
								{kind === 'music'
									? joined(
											pluralMessage(summary.tracks, 'shared.songOne', 'shared.songMany'),
											formatBytes(summary.sizeBytes, locale.language)
										)
									: joined(
											pluralMessage(
												summary.podcasts.downloaded,
												'home.episodeOne',
												'home.episodeMany'
											),
											formatBytes(summary.podcasts.sizeBytes, locale.language)
										)}
							</span>
						{/if}
					</div>
					<ul class="ui-grid">
						{#each directories.filter((directory) => directory.kind === kind) as directory (directory.path)}
							{@render folderCard(directory)}
						{/each}
						<li class="contents">
							<button type="button" class="ui-add" onclick={() => openFolderModal(kind)}>
								<span class="ui-tile"><FolderPlus size={20} aria-hidden="true" /></span>
								{tr('settings.add')}
							</button>
						</li>
					</ul>
				</section>
			{/each}
			{#if summary && summary.unassignedTracks > 0}
				<p class="ui-help">
					{joined(
						tr('serverInfo.unassigned'),
						pluralMessage(summary.unassignedTracks, 'shared.songOne', 'shared.songMany'),
						formatBytes(summary.unassignedBytes, locale.language)
					)}
				</p>
			{/if}
		{:else}
			{@const ready = subsonic?.password_set}
			<HeroCard
				tone={ready ? 'ok' : 'warn'}
				icon={Radio}
				title={tr('settings.clientHeading')}
				said={tr(
					!subsonic
						? 'settings.unavailable'
						: ready
							? 'settings.clientReady'
							: 'settings.clientMissing'
				)}
			>
				{@render address()}
			</HeroCard>
			<div class="ui-grid ui-grid--two">
				<section class="ui-panel" aria-labelledby="client-steps">
					<h2 id="client-steps" class="ui-panel__title">
						<ListChecks size={17} aria-hidden="true" />{tr('settings.connect')}
					</h2>
					<ol class="steps">
						{#each ['App', 'Address', 'Credential'] as const as step (step)}
							<li>
								<span>
									<b>{tr(`settings.step${step}`)}</b>
									{tr(`settings.step${step}Help`, { page: tokensPage })}
								</span>
							</li>
						{/each}
					</ol>
				</section>
				<section class="ui-panel" aria-labelledby="client-credential">
					<h2 id="client-credential" class="ui-panel__title">
						<KeyRound size={17} aria-hidden="true" />{tr('settings.shared')}
					</h2>
					<h3>
						<bdi>{ready ? subsonic?.username : tr('settings.unconfigured')}</bdi>
					</h3>
					<p title={tr('settings.readOnly')}>{tr('settings.sharedHelp')}</p>
					<p>{tr('settings.ownCredential', { page: tokensPage })}</p>
					<div class="ui-panel__foot">
						<button
							type="button"
							class={['ui-button', subsonic && !ready && 'ui-button--main']}
							disabled={!subsonic}
							onclick={openCredentials}
						>
							{tr(ready ? 'action.change' : 'settings.configure')}
						</button>
						<a class="ui-link ms-auto" href={resolve('/access?vista=tokens')}>
							{tr('account.tokens')}
						</a>
					</div>
				</section>
			</div>
		{/if}
	</SettingsFrame>
{/if}

{#if credentialsOpen}
	<Modal
		size="sm"
		title={tr('settings.shared')}
		description={tr('settings.credentialsHelp')}
		onclose={closeCredentials}
	>
		{#snippet footer()}
			<button type="button" class="ui-button" disabled={saving} onclick={closeCredentials}>
				{tr('settings.cancel')}
			</button>
			<button
				type="submit"
				form="subsonic-form"
				class="ui-button ui-button--main"
				disabled={saving}
			>
				{#if saving}
					<LoaderCircle class="motion-safe:animate-spin" size={15} aria-hidden="true" />
				{/if}
				{tr('settings.save')}
			</button>
		{/snippet}
		<form
			id="subsonic-form"
			class="space-y-3"
			onsubmit={(event) => {
				event.preventDefault();
				void save();
			}}
		>
			<label class="ui-field">
				{tr('settings.username')}
				<input bind:value={username} autocomplete="username" />
			</label>
			<label class="ui-field">
				{tr('settings.password')}
				<input
					bind:value={password}
					type="password"
					autocomplete="new-password"
					placeholder={subsonic?.password_set ? '••••••••' : tr('settings.choosePassword')}
				/>
				{#if subsonic?.password_set}<small>{tr('settings.replace')}</small>{/if}
			</label>
			{#if credentialsError}
				<p class="text-sm text-danger" role="alert">{credentialsError}</p>
			{/if}
		</form>
	</Modal>
{/if}

{#if folderModalOpen}
	<Modal title={tr('settings.add')} description={tr('settings.addHelp')} onclose={closeFolderModal}>
		{#snippet footer()}
			<button type="button" class="ui-button" disabled={savingDirectory} onclick={closeFolderModal}>
				{tr('settings.cancel')}
			</button>
			<button
				type="submit"
				form="add-folder-form"
				class="ui-button ui-button--main"
				disabled={savingDirectory || !newDirectory.trim()}
			>
				{#if savingDirectory}
					<LoaderCircle class="motion-safe:animate-spin" size={15} aria-hidden="true" />
				{/if}
				{tr('settings.add')}
			</button>
		{/snippet}
		<form
			id="add-folder-form"
			class="space-y-4"
			onsubmit={(event) => {
				event.preventDefault();
				void addDirectory();
			}}
		>
			<label class="ui-field">
				{tr('settings.path')}
				<input
					bind:value={newDirectory}
					placeholder={tr('settings.pathExample')}
					dir="ltr"
					autocomplete="off"
					spellcheck="false"
				/>
				<small>{tr('settings.pathHelp')}</small>
			</label>
			<div class="ui-field">
				<span id="folder-kind">{tr('settings.kind')}</span>
				<div class="kinds" role="group" aria-labelledby="folder-kind">
					<div class="ui-tabs">
						<button
							type="button"
							aria-pressed={newDirectoryKind === 'music'}
							onclick={() => (newDirectoryKind = 'music')}
						>
							<Music2 size={15} aria-hidden="true" />{tr('settings.music')}
						</button>
						<button
							type="button"
							aria-pressed={newDirectoryKind === 'podcasts'}
							onclick={() => (newDirectoryKind = 'podcasts')}
						>
							<Podcast size={15} aria-hidden="true" />{tr('settings.podcasts')}
						</button>
					</div>
				</div>
				<small>
					{tr(newDirectoryKind === 'music' ? 'settings.musicHelp' : 'settings.podcastHelp')}
				</small>
			</div>
			{#if settingsError}
				<p class="text-sm text-danger" role="alert">{settingsError}</p>
			{/if}
		</form>
	</Modal>
{/if}

<style>
	.contents {
		display: contents;
	}
	.tools {
		display: flex;
		align-items: center;
		gap: 0.25rem;
	}
	.tools .ui-select {
		height: 2rem;
	}
	[data-kind='music'] {
		--meter: var(--storage-music);
	}
	[data-kind='podcasts'] {
		--meter: var(--storage-podcasts);
	}
	.address {
		display: flex;
		align-items: center;
		gap: 0.625rem;
		max-width: 32.5rem;
		margin-top: 0.875rem;
		padding: 0.375rem;
		padding-inline-start: 1rem;
		border: 1px solid var(--line-strong);
		border-radius: 0.75rem;
		background: color-mix(in srgb, var(--native-body) 55%, var(--surface));
	}
	textarea {
		display: block;
		flex: 1;
		min-width: 0;
		height: 1.5rem;
		resize: none;
		overflow: hidden;
		background: none;
		color: var(--ink);
		font-family: var(--font-mono, monospace);
		font-size: 0.9375rem;
		font-weight: 500;
		line-height: 1.5rem;
		white-space: nowrap;
		outline-offset: 3px;
	}
	:global([dir='rtl']) textarea {
		text-align: end;
	}
	.steps {
		display: grid;
		gap: 0.9375rem;
		margin-top: 1rem;
		counter-reset: step;
	}
	.steps li {
		display: flex;
		gap: 0.8125rem;
		color: var(--muted);
		font-size: 0.84rem;
	}
	.steps li::before {
		display: grid;
		flex: none;
		place-items: center;
		width: 1.625rem;
		height: 1.625rem;
		border-radius: 0.5rem;
		background: var(--native-mint-low);
		color: var(--native-on-mint);
		font-size: 0.78rem;
		font-weight: 650;
		content: counter(step);
		counter-increment: step;
	}
	.steps b {
		display: block;
		color: var(--ink);
		font-weight: 600;
	}
	.kinds {
		margin-top: 0.4rem;
	}
	@container (max-width: 760px) {
		.address {
			margin-inline: auto;
		}
	}
	@container (max-width: 600px) {
		textarea {
			font-size: 0.78rem;
		}
	}
</style>
