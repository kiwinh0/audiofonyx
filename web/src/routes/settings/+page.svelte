<script lang="ts">
	import { tr, pluralMessage } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { administrationLinks } from '#lib/admin-navigation.js';
	import {
		ArrowUpRight,
		CircleCheck,
		FolderOpen,
		KeyRound,
		LoaderCircle,
		Music2,
		Plus,
		Podcast,
		ShieldCheck,
		Sparkles,
		X
	} from '@lucide/svelte';
	import ServerMetrics from '#lib/components/ServerMetrics.svelte';
	import ServerUpdates from '#lib/components/ServerUpdates.svelte';
	import ServerOverview from '#lib/components/ServerOverview.svelte';
	import Modal from '#lib/components/Modal.svelte';
	import {
		getAuthStatus,
		getLibrarySettings,
		getSubsonicSettings,
		updateLibrarySettings,
		updateSubsonicSettings,
		type DirectoryKind,
		type LibraryDirectory,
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
	let section = $derived(page.url.searchParams.get('seccion') ?? fragmentSection);
	const sectionNames: Record<string, string> = $derived({
		biblioteca: tr('settings.libraryFolders'),
		subsonic: 'OpenSubsonic',
		servidor: tr('settings.serverInfo')
	});
	let detailSection = $derived(Object.hasOwn(sectionNames, section) ? sectionNames[section] : '');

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
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('settings.loadError');
		} finally {
			loading = false;
		}
	}

	async function save() {
		error = null;
		success = null;
		if (!username.trim() || !password) {
			error = tr('settings.needCredentials');
			return;
		}
		saving = true;
		try {
			subsonic = await updateSubsonicSettings(username.trim(), password);
			password = '';
			success = tr('settings.saved');
		} catch (cause) {
			error = cause instanceof Error ? cause.message : tr('settings.saveError');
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

<svelte:head><title>{tr('settings.title')} · Audiofonyx</title></svelte:head>

<div class="settings-view mx-auto max-w-[1240px]">
	{#if adminAllowed === null}
		<p class="text-xs text-muted" role="status">{tr('settings.checking')}</p>
	{:else if !adminAllowed}
		<h1 class="font-display text-xl text-ink">{tr('settings.admin')}</h1>
		<p class="mt-2 text-sm text-muted">{tr('settings.denied')}</p>
		<a class="mt-3 inline-flex text-sm text-accent" href={resolve('/')}>{tr('settings.home')}</a>
	{:else}
		<header class="settings-heading">
			<h1>{detailSection ? detailSection : tr('settings.admin')}</h1>
			{#if error}<p class="text-xs text-danger" role="alert">{error}</p>{/if}
		</header>

		{#if !detailSection}
			<nav class="admin-links" aria-label={tr('settings.admin')}>
				{#each administrationLinks() as item (item.href)}
					{@const Icon = item.icon}
					<a href={item.href}>
						<Icon size={17} aria-hidden="true" />{tr(item.label)}<ArrowUpRight
							size={14}
							aria-hidden="true"
						/>
					</a>
				{/each}
			</nav>
		{/if}

		<div class="min-w-0 space-y-3">
			{#if section === 'biblioteca'}
				<section id="biblioteca" class="rounded-panel border border-line bg-surface p-3 sm:p-4">
					<div class="flex flex-wrap items-center justify-between gap-2">
						<div class="flex items-center gap-3">
							<span
								class="grid size-10 place-items-center rounded-xl border border-line bg-surface-raised text-accent"
							>
								<FolderOpen size={18} />
							</span>
							<div>
								<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
									{tr('settings.folders')}
								</h2>
							</div>
						</div>
						<div class="flex max-w-full flex-wrap items-center justify-end gap-2">
							<span class="text-xs text-muted">
								{pluralMessage(
									directories.length,
									'settings.locationOne',
									'settings.locationOther'
								)}
							</span>
							<button
								type="button"
								onclick={openFolderModal}
								class="inline-flex h-9 items-center gap-1.5 rounded-[.58rem] border border-line-strong bg-surface px-3.5 text-xs font-medium text-ink transition hover:border-accent/40 hover:bg-accent/5"
							>
								<Plus size={14} class="text-accent" />
								{tr('settings.add')}
							</button>
						</div>
					</div>
					<p class="mt-2 text-sm leading-relaxed text-muted">
						{tr('settings.folderHelp')}
					</p>

					<ul class="mt-3 space-y-2">
						{#each directories as directory, index (directory.path)}
							{@const TypeIcon = directory.kind === 'podcasts' ? Podcast : Music2}
							<li
								class="flex flex-wrap items-center gap-2 rounded-xl border border-line bg-surface-raised/40 p-2.5"
							>
								<span
									class="grid size-9 shrink-0 place-items-center rounded-xl bg-accent/10 text-accent"
								>
									<TypeIcon size={17} />
								</span>
								<div class="min-w-0 flex-1">
									<div class="flex flex-wrap items-center gap-2">
										<p class="text-sm font-medium text-ink">
											{directory.kind === 'podcasts'
												? tr('settings.podcasts')
												: tr('settings.music')}
										</p>
										{#if directory.automatic}
											<span
												class="inline-flex items-center gap-1 text-[11px] font-medium text-accent"
											>
												<Sparkles size={10} />
												{tr('settings.automatic')}
											</span>
										{/if}
										{#if isDestination(directory)}
											<span class="text-[11px] text-muted">{tr('settings.destination')}</span>
										{/if}
									</div>
									<p
										class="mt-1 font-mono text-[11px] break-all text-muted sm:truncate"
										title={directory.path}
									>
										{directory.path}
									</p>
								</div>
								<div class="flex shrink-0 flex-wrap items-center gap-2">
									{#if !isDestination(directory)}
										<button
											type="button"
											disabled={savingDirectory}
											onclick={() =>
												void saveDirectories([
													directory,
													...directories.filter(({ path }) => path !== directory.path)
												])}
											class="h-9 rounded-[.58rem] border border-line bg-surface px-3 text-xs text-ink transition hover:border-accent/40 disabled:opacity-50"
										>
											{tr('settings.useForDownloads')}
										</button>
									{/if}
									{#if !directory.automatic}
										<label for={`directory-kind-${index}`} class="sr-only">
											{tr('settings.folderType', { path: directory.path })}
										</label>
										<select
											id={`directory-kind-${index}`}
											value={directory.kind}
											disabled={savingDirectory}
											onchange={(event) => void changeDirectoryKind(directory, event.currentTarget)}
											class="h-9 rounded-[.58rem] border border-line bg-surface px-3 text-xs text-ink transition focus:border-accent focus:outline-none disabled:opacity-50"
										>
											<option value="music">{tr('settings.music')}</option>
											<option value="podcasts">{tr('settings.podcasts')}</option>
										</select>
									{/if}
									{#if removable(directory)}
										<button
											type="button"
											aria-label={tr('settings.removeFolder', { path: directory.path })}
											disabled={savingDirectory}
											onclick={() => void removeDirectory(directory.path)}
											class="grid size-9 shrink-0 place-items-center rounded-[.58rem] text-faint transition hover:bg-danger/15 hover:text-danger disabled:opacity-40"
										>
											<X size={14} />
										</button>
									{/if}
								</div>
							</li>
						{/each}
						{#if directories.length === 0}
							<li
								class="rounded-2xl border border-dashed border-line-strong p-4 text-sm text-muted"
							>
								{tr('settings.noFolders')}
							</li>
						{/if}
					</ul>
					{#if settingsError && !folderModalOpen}
						<p class="mt-3 text-sm text-danger" role="alert">{settingsError}</p>
					{/if}

					<p class="mt-3 text-xs text-faint">
						{tr('settings.autoHelp')}
					</p>
					<div class="mt-5 flex flex-wrap items-center gap-3">
						<a
							href={resolve('/library')}
							class="inline-flex items-center gap-2 text-sm font-medium text-accent transition hover:text-accent-strong"
						>
							{tr('shared.goToLibrary')}
							<ArrowUpRight size={15} />
						</a>
						<span class="text-xs text-faint">
							{tr('settings.scanHelp')}
						</span>
					</div>
				</section>
				{#if folderModalOpen}
					<Modal
						title={tr('settings.add')}
						description={tr('settings.addHelp')}
						onclose={closeFolderModal}
					>
						{#snippet footer()}
							<button
								type="button"
								onclick={closeFolderModal}
								disabled={savingDirectory}
								class="rounded-[.58rem] border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink disabled:opacity-40"
							>
								{tr('settings.cancel')}
							</button>
							<button
								type="submit"
								form="add-folder-form"
								disabled={savingDirectory || !newDirectory.trim()}
								class="inline-flex items-center gap-2 rounded-[.58rem] bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition disabled:cursor-not-allowed disabled:opacity-40"
							>
								{#if savingDirectory}
									<LoaderCircle class="animate-spin" size={13} />
								{:else}
									<Plus size={14} />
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
							<div>
								<label for="settings-library-directory" class="text-xs font-medium text-muted">
									{tr('settings.path')}
								</label>
								<input
									id="settings-library-directory"
									bind:value={newDirectory}
									placeholder={tr('settings.pathExample')}
									autocomplete="off"
									spellcheck="false"
									class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 font-mono text-xs text-ink transition placeholder:text-faint focus:border-accent/50 focus:outline-none"
								/>
								<p class="mt-1.5 text-xs text-faint">{tr('settings.pathHelp')}</p>
							</div>
							<fieldset>
								<legend class="text-xs font-medium text-muted">{tr('settings.kind')}</legend>
								<div class="mt-2 grid gap-2 sm:grid-cols-2">
									<button
										type="button"
										aria-pressed={newDirectoryKind === 'music'}
										onclick={() => (newDirectoryKind = 'music')}
										class={[
											'flex items-start gap-3 rounded-2xl border p-3.5 text-start transition',
											newDirectoryKind === 'music'
												? 'border-accent bg-accent/5'
												: 'border-line hover:border-line-strong'
										]}
									>
										<Music2 size={17} class="mt-0.5 shrink-0 text-accent" />
										<span>
											<span class="block text-sm font-medium text-ink">{tr('settings.music')}</span>
											<span class="mt-0.5 block text-xs text-muted">
												{tr('settings.musicHelp')}
											</span>
										</span>
									</button>
									<button
										type="button"
										aria-pressed={newDirectoryKind === 'podcasts'}
										onclick={() => (newDirectoryKind = 'podcasts')}
										class={[
											'flex items-start gap-3 rounded-2xl border p-3.5 text-start transition',
											newDirectoryKind === 'podcasts'
												? 'border-accent bg-accent/5'
												: 'border-line hover:border-line-strong'
										]}
									>
										<Podcast size={17} class="mt-0.5 shrink-0 text-accent" />
										<span>
											<span class="block text-sm font-medium text-ink">
												{tr('settings.podcasts')}
											</span>
											<span class="mt-0.5 block text-xs text-muted">
												{tr('settings.podcastHelp')}
											</span>
										</span>
									</button>
								</div>
							</fieldset>
							{#if settingsError}
								<p
									class="rounded-xl border border-danger/30 bg-danger/5 px-3 py-2 text-xs text-danger"
									role="alert"
								>
									{settingsError}
								</p>
							{/if}
						</form>
					</Modal>
				{/if}
			{/if}

			{#if section === 'subsonic'}
				<section id="subsonic" class="rounded-panel border border-line bg-surface p-3 sm:p-4">
					<div class="flex flex-wrap items-center justify-between gap-2">
						<div class="flex items-center gap-3">
							<span
								class="grid size-10 place-items-center rounded-xl border border-line bg-surface-raised text-accent"
							>
								<KeyRound size={18} />
							</span>
							<div>
								<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
									OpenSubsonic
								</h2>
							</div>
						</div>
						<span
							class={[
								'inline-flex items-center gap-1.5 text-xs font-medium',
								subsonic?.password_set ? 'text-mint' : 'text-muted'
							]}
						>
							<span
								class={[
									'size-1.5 rounded-full',
									subsonic?.password_set ? 'bg-mint' : 'bg-faint'
								].join(' ')}
							></span>
							{loading
								? tr('settings.loading')
								: !subsonic
									? tr('settings.unavailable')
									: subsonic.password_set
										? tr('settings.configured')
										: tr('settings.unconfigured')}
						</span>
					</div>

					<p class="mt-2 text-sm leading-relaxed text-muted">
						{tr('settings.credentialsHelp')}
					</p>

					<form
						class="mt-3 grid gap-3 sm:grid-cols-2"
						onsubmit={(event) => {
							event.preventDefault();
							void save();
						}}
					>
						<div>
							<label for="subsonic-username" class="text-xs font-medium text-muted">
								{tr('settings.username')}
							</label>
							<input
								id="subsonic-username"
								bind:value={username}
								autocomplete="username"
								class="mt-2 h-10 w-full rounded-xl border border-line bg-canvas px-3 text-sm text-ink transition placeholder:text-faint focus:border-accent/50 focus:outline-none"
							/>
						</div>
						<div>
							<label for="subsonic-password" class="text-xs font-medium text-muted">
								{tr('settings.password')}
							</label>
							<input
								id="subsonic-password"
								bind:value={password}
								type="password"
								autocomplete="new-password"
								placeholder={subsonic?.password_set ? '••••••••' : tr('settings.choosePassword')}
								class="mt-2 h-10 w-full rounded-xl border border-line bg-canvas px-3 text-sm text-ink transition placeholder:text-faint focus:border-accent/50 focus:outline-none"
							/>
						</div>
						<div class="flex flex-wrap items-center gap-3 sm:col-span-2">
							<button
								type="submit"
								disabled={saving || loading}
								class="inline-flex items-center gap-2 rounded-[.58rem] bg-accent px-5 py-2.5 text-sm font-semibold text-accent-ink transition hover:bg-accent-strong disabled:opacity-50"
							>
								{#if saving}<LoaderCircle class="animate-spin" size={15} />{/if}
								{tr('settings.save')}
							</button>
							{#if subsonic?.password_set}
								<span class="text-xs text-muted">{tr('settings.replace')}</span>
							{/if}
						</div>
					</form>

					{#if success}
						<p class="mt-3 flex items-center gap-2 text-sm text-mint" role="status">
							<CircleCheck size={16} />
							{success}
						</p>
					{/if}

					<div class="mt-3 rounded-xl border border-line bg-canvas/40 p-3">
						<p class="text-xs font-semibold text-ink">
							{tr('settings.clientUrl')}
						</p>
						<p class="mt-2 font-mono text-xs break-all text-ink">
							{origin || 'http://127.0.0.1:8080'}/rest
						</p>
						<p class="mt-2 flex items-start gap-2 text-xs leading-relaxed text-muted">
							<ShieldCheck class="mt-0.5 shrink-0 text-mint" size={14} />
							{tr('settings.readOnly')}
						</p>
					</div>
				</section>
			{/if}

			{#if section === 'servidor'}
				<ServerUpdates />
				<ServerMetrics />
				<ServerOverview />
			{/if}
		</div>
	{/if}
</div>

<style>
	.settings-heading {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.45rem 1rem;
		margin: 0 0 0.58rem;
	}
	.settings-heading h1 {
		font-family: var(--font-display);
		font-size: clamp(1.63rem, 3vw, 2.1rem);
		font-weight: 650;
		line-height: 1.04;
		letter-spacing: -0.043em;
		color: var(--ink);
	}
	.settings-heading p {
		min-width: 0;
		max-width: 34rem;
		overflow-wrap: anywhere;
	}
	.admin-links {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 16rem), 1fr));
		gap: 0.5rem;
		margin-top: 0.75rem;
	}
	.admin-links a {
		display: flex;
		align-items: center;
		gap: 0.55rem;
		min-height: 48px;
		padding: 0.6rem 0.72rem;
		border: 1px solid var(--line);
		border-radius: 0.62rem;
		background: var(--surface);
		font-size: 0.84rem;
		color: var(--native-copy);
	}
	.admin-links a :global(svg:first-child) {
		color: var(--native-mint);
		flex-shrink: 0;
	}
	.admin-links a :global(svg:last-child) {
		margin-inline-start: auto;
		flex-shrink: 0;
	}
	.admin-links a:hover {
		background: var(--native-mint-low);
		color: var(--native-on-mint);
	}
	.settings-view section {
		scroll-margin-top: 5rem;
		min-width: 0;
	}
	.settings-view :global(:is(button, a, select, input):focus-visible) {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
</style>
