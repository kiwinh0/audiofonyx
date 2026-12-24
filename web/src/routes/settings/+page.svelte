<script lang="ts">
	import { locale, pluralMessage, tr } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { copyIssuedToken } from '#lib/copy-issued-token.js';
	import { formatBytes } from '#lib/format.js';
	import { KeyRound, LoaderCircle, Music2, Plus, Podcast, Radio, Trash2 } from '@lucide/svelte';
	import ServerMetrics from '#lib/components/ServerMetrics.svelte';
	import ServerUpdates from '#lib/components/ServerUpdates.svelte';
	import ServerOverview from '#lib/components/ServerOverview.svelte';
	import SettingsFrame from '#lib/components/SettingsFrame.svelte';
	import Modal from '#lib/components/Modal.svelte';
	import {
		getAuthStatus,
		getLibrarySettings,
		getMusicLibrarySummary,
		getSubsonicSettings,
		updateLibrarySettings,
		updateSubsonicSettings,
		type DirectoryKind,
		type LibraryDirectory,
		type MusicLibrarySummary,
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
	function contents(directory: LibraryDirectory): string {
		if (!summary) return '';
		const same = directories.filter(({ kind }) => kind === directory.kind);
		if (directory.kind === 'podcasts') {
			if (same.length > 1) return '';
			const { downloaded, sizeBytes } = summary.podcasts;
			return joined(
				pluralMessage(downloaded, 'home.episodeOne', 'home.episodeMany'),
				formatBytes(sizeBytes, locale.language)
			);
		}
		const paths = same.map(({ path }) => path).toSorted((a, b) => (a < b ? -1 : 1));
		const folder = summary.folders[paths.indexOf(directory.path)];
		if (!folder || summary.folders.length !== paths.length) return '';
		return joined(
			pluralMessage(folder.tracks, 'shared.songOne', 'shared.songMany'),
			formatBytes(folder.sizeBytes, locale.language)
		);
	}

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

	function openFolderModal() {
		newDirectory = '';
		newDirectoryKind = 'music';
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

{#snippet folderAction()}
	<button type="button" class="ui-button ui-button--main" onclick={openFolderModal}>
		<Plus size={15} aria-hidden="true" />{tr('settings.add')}
	</button>
{/snippet}

{#snippet folderRow(directory: LibraryDirectory)}
	{@const TypeIcon = directory.kind === 'podcasts' ? Podcast : Music2}
	<li class="ui-row">
		<span class="ui-row__icon"><TypeIcon size={18} aria-hidden="true" /></span>
		<span class="ui-text">
			<b><bdi title={directory.path}>{directory.path}</bdi></b>
			<small title={directory.automatic ? tr('settings.autoHelp') : undefined}>
				{joined(contents(directory), directory.automatic ? tr('settings.automatic') : '')}
			</small>
		</span>
		<span class="ui-row__actions">
			{#if isDestination(directory)}
				<span class="ui-state ui-state--ok">{tr('settings.destination')}</span>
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
	</li>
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
		action={section === 'biblioteca' ? folderAction : undefined}
	>
		{#if section === 'servidor'}
			<ServerUpdates />
			<ServerMetrics />
			<ServerOverview />
		{:else if loading}
			<div class="ui-sheet h-48 motion-safe:animate-pulse" aria-hidden="true"></div>
		{:else if section === 'biblioteca'}
			<section class="ui-sheet">
				{#each ['music', 'podcasts'] as const as kind (kind)}
					{@const listed = directories.filter((directory) => directory.kind === kind)}
					{#if listed.length > 0}
						<h2 class="ui-group">
							{tr(kind === 'music' ? 'settings.music' : 'settings.podcasts')}
						</h2>
						<ul>
							{#each listed as directory (directory.path)}{@render folderRow(directory)}{/each}
						</ul>
					{/if}
				{/each}
				{#if directories.length === 0}
					<div class="ui-empty"><p>{tr('settings.noFolders')}</p></div>
				{/if}
			</section>
			{#if summary && summary.unassignedTracks > 0}
				<p class="note">
					{joined(
						tr('serverInfo.unassigned'),
						pluralMessage(summary.unassignedTracks, 'shared.songOne', 'shared.songMany'),
						formatBytes(summary.unassignedBytes, locale.language)
					)}
				</p>
			{/if}
		{:else}
			<section class="ui-sheet">
				<ul>
					<li class="ui-row">
						<span class="ui-row__icon"><Radio size={18} aria-hidden="true" /></span>
						<span class="ui-text">
							<b>{tr('settings.clientUrl')}</b>
							<textarea
								bind:this={addressField}
								value={`${origin}/rest`}
								readonly
								rows="1"
								dir="ltr"
								spellcheck="false"
								aria-label={tr('settings.clientUrl')}></textarea>
						</span>
						<button
							type="button"
							class="ui-button ui-button--small"
							onclick={() => void copyAddress()}
						>
							{tr(addressCopied ? 'action.copied' : 'action.copy')}
						</button>
					</li>
					<li class="ui-row">
						<span class="ui-row__icon"><KeyRound size={18} aria-hidden="true" /></span>
						<span class="ui-text">
							<b>{tr('settings.shared')}</b>
							<small title={tr('settings.readOnly')}>{tr('settings.sharedHelp')}</small>
						</span>
						<span class="ui-row__actions">
							<span class={['ui-state', subsonic?.password_set && 'ui-state--ok']}>
								{!subsonic
									? tr('settings.unavailable')
									: subsonic.password_set
										? tr('settings.configured')
										: tr('settings.unconfigured')}
							</span>
							<button
								type="button"
								class="ui-button ui-button--small"
								disabled={!subsonic}
								onclick={openCredentials}
							>
								{tr(subsonic?.password_set ? 'action.change' : 'settings.configure')}
							</button>
						</span>
					</li>
				</ul>
			</section>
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
	textarea {
		display: block;
		width: 100%;
		height: 1.25rem;
		resize: none;
		overflow: hidden;
		background: none;
		color: var(--muted);
		font-size: 0.78rem;
		line-height: 1.25rem;
		white-space: nowrap;
		outline-offset: 3px;
	}
	:global([dir='rtl']) textarea {
		text-align: end;
	}
	.note {
		color: var(--muted);
		font-size: 0.8125rem;
	}
	.kinds {
		margin-top: 0.4rem;
	}
</style>
