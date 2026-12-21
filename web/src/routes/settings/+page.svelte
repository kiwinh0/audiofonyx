<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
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
	const sectionNames: Record<string, string> = {
		biblioteca: 'Carpetas de la biblioteca',
		subsonic: 'OpenSubsonic',
		servidor: 'Información del servidor'
	};
	let detailSection = $derived(Object.hasOwn(sectionNames, section) ? sectionNames[section] : '');

	onMount(() => {
		origin = window.location.origin;
		const readFragment = () => { fragmentSection = window.location.hash.slice(1); };
		readFragment();
		window.addEventListener('hashchange', readFragment);
		const controller = new AbortController();
		void getAuthStatus(controller.signal).then((status) => {
			if (controller.signal.aborted) return;
			adminAllowed = status.authenticated && status.user?.role === 'admin';
			if (adminAllowed) void load();
		}).catch(() => { if (!controller.signal.aborted) adminAllowed = false; });
		return () => { controller.abort(); window.removeEventListener('hashchange', readFragment); };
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
			error = cause instanceof Error ? cause.message : 'No se pudieron cargar los ajustes.';
		} finally {
			loading = false;
		}
	}

	async function save() {
		error = null;
		success = null;
		if (!username.trim() || !password) {
			error = 'Introduce un usuario y una contraseña.';
			return;
		}
		saving = true;
		try {
			subsonic = await updateSubsonicSettings(username.trim(), password);
			password = '';
			success = 'Credenciales guardadas. Ya puedes conectar tu cliente OpenSubsonic.';
		} catch (cause) {
			error = cause instanceof Error ? cause.message : 'No se pudieron guardar las credenciales.';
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
			settingsError =
				cause instanceof Error ? cause.message : 'No se pudieron guardar las carpetas.';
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
		await saveDirectories(directories.filter((entry) => entry.path !== path));
	}

	async function changeDirectoryKind(path: string, kind: DirectoryKind) {
		await saveDirectories(
			directories.map((entry) => (entry.path === path ? { ...entry, kind } : entry))
		);
	}
</script>

<svelte:head><title>Ajustes · Audiofonyx</title></svelte:head>

<div class="settings-view mx-auto max-w-[1240px]">
	{#if adminAllowed === null}
		<p class="text-xs text-muted" role="status">Comprobando permisos…</p>
	{:else if !adminAllowed}
		<h1 class="font-display text-xl text-ink">Administración del servidor</h1>
		<p class="mt-2 text-sm text-muted">Solo los administradores pueden acceder a esta sección.</p>
		<a class="mt-3 inline-flex text-sm text-accent" href={resolve('/')}>Volver al inicio</a>
	{:else}
	<header class="settings-heading">
		<h1>{detailSection ? detailSection : 'Administración del servidor'}</h1>
		{#if error}<p class="text-xs text-danger" role="alert">{error}</p>{/if}
		{#if detailSection}<a class="text-xs text-accent" href={resolve('/settings')}>Volver a Administración</a>{/if}
	</header>

	{#if !detailSection}
		<nav class="admin-links" aria-label="Administración del servidor">
			{#each administrationLinks() as item (item.href)}
				{@const Icon = item.icon}
				<a href={item.href}><Icon size={17} aria-hidden="true" />{item.label}<ArrowUpRight size={14} aria-hidden="true" /></a>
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
							<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">Carpetas</h2>
						</div>
					</div>
					<div class="flex max-w-full flex-wrap items-center justify-end gap-2">
						<span
							class="text-xs text-muted"
						>
							{directories.length}
							{directories.length === 1 ? 'ubicación' : 'ubicaciones'}
						</span>
						<button
							type="button"
							onclick={openFolderModal}
							class="inline-flex h-9 items-center gap-1.5 rounded-[.58rem] border border-line-strong bg-surface px-3.5 text-xs font-medium text-ink transition hover:border-accent/40 hover:bg-accent/5"
						>
							<Plus size={14} class="text-accent" />
							Añadir carpeta
						</button>
					</div>
				</div>
				<p class="mt-2 text-sm leading-relaxed text-muted">
					Añade las carpetas del servidor donde guardas música o pódcasts.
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
										{directory.kind === 'podcasts' ? 'Podcasts' : 'Música'}
									</p>
									{#if directory.automatic}
										<span
											class="inline-flex items-center gap-1 text-[11px] font-medium text-accent"
										>
											<Sparkles size={10} />
											Automática
										</span>
									{/if}
								</div>
								<p
									class="mt-1 font-mono text-[11px] break-all text-muted sm:truncate"
									title={directory.path}
								>
									{directory.path}
								</p>
							</div>
							{#if !directory.automatic}
								<div class="flex shrink-0 items-center gap-2">
									<label for={`directory-kind-${index}`} class="sr-only">
										Tipo de la carpeta {directory.path}
									</label>
									<select
										id={`directory-kind-${index}`}
										value={directory.kind}
										disabled={savingDirectory}
										onchange={(event) =>
											void changeDirectoryKind(
												directory.path,
												event.currentTarget.value as DirectoryKind
											)}
										class="h-9 rounded-[.58rem] border border-line bg-surface px-3 text-xs text-ink transition focus:border-accent focus:outline-none disabled:opacity-50"
									>
										<option value="music">Música</option>
										<option value="podcasts">Podcasts</option>
									</select>
									<button
										type="button"
										aria-label={`Quitar carpeta ${directory.path}`}
										disabled={savingDirectory}
										onclick={() => void removeDirectory(directory.path)}
										class="grid size-9 shrink-0 place-items-center rounded-[.58rem] text-faint transition hover:bg-danger/15 hover:text-danger disabled:opacity-40"
									>
										<X size={14} />
									</button>
								</div>
							{/if}
						</li>
					{/each}
					{#if directories.length === 0}
						<li class="rounded-2xl border border-dashed border-line-strong p-4 text-sm text-muted">
							Todavía no hay ninguna carpeta configurada.
						</li>
					{/if}
				</ul>

				<p class="mt-3 text-xs text-faint">
					Las carpetas automáticas viven dentro de los datos de Audiofonyx y se crean al arrancar.
				</p>
				<div class="mt-5 flex flex-wrap items-center gap-3">
					<a
						href={resolve('/library')}
						class="inline-flex items-center gap-2 text-sm font-medium text-accent transition hover:text-accent-strong"
					>
						Ir a la biblioteca
						<ArrowUpRight size={15} />
					</a>
					<span class="text-xs text-faint">
						El botón «Escanear biblioteca» está en la Biblioteca.
					</span>
				</div>
			</section>
			{#if folderModalOpen}
				<Modal
					title="Añadir carpeta"
					description="Elige una ruta de este equipo y qué tipo de contenido guardará."
					onclose={closeFolderModal}
				>
					{#snippet footer()}
						<button
							type="button"
							onclick={closeFolderModal}
							disabled={savingDirectory}
							class="rounded-[.58rem] border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink disabled:opacity-40"
						>
							Cancelar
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
							Añadir carpeta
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
								Ruta de la carpeta
							</label>
							<input
								id="settings-library-directory"
								bind:value={newDirectory}
								placeholder="/ruta/a/otra/carpeta"
								autocomplete="off"
								spellcheck="false"
								class="mt-1.5 h-11 w-full rounded-xl border border-line bg-canvas px-4 font-mono text-xs text-ink transition placeholder:text-faint focus:border-accent/50 focus:outline-none"
							/>
							<p class="mt-1.5 text-xs text-faint">Ruta absoluta en este equipo.</p>
						</div>
						<fieldset>
							<legend class="text-xs font-medium text-muted">Tipo de contenido</legend>
							<div class="mt-2 grid gap-2 sm:grid-cols-2">
								<button
									type="button"
									aria-pressed={newDirectoryKind === 'music'}
									onclick={() => (newDirectoryKind = 'music')}
									class={[
										'flex items-start gap-3 rounded-2xl border p-3.5 text-left transition',
										newDirectoryKind === 'music'
											? 'border-accent bg-accent/5'
											: 'border-line hover:border-line-strong'
									]}
								>
									<Music2 size={17} class="mt-0.5 shrink-0 text-accent" />
									<span>
										<span class="block text-sm font-medium text-ink">Música</span>
										<span class="mt-0.5 block text-xs text-muted">Álbumes y canciones</span>
									</span>
								</button>
								<button
									type="button"
									aria-pressed={newDirectoryKind === 'podcasts'}
									onclick={() => (newDirectoryKind = 'podcasts')}
									class={[
										'flex items-start gap-3 rounded-2xl border p-3.5 text-left transition',
										newDirectoryKind === 'podcasts'
											? 'border-accent bg-accent/5'
											: 'border-line hover:border-line-strong'
									]}
								>
									<Podcast size={17} class="mt-0.5 shrink-0 text-accent" />
									<span>
										<span class="block text-sm font-medium text-ink">Podcasts</span>
										<span class="mt-0.5 block text-xs text-muted">Episodios descargados</span>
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
						{loading ? 'Cargando…' : !subsonic ? 'Estado no disponible' : subsonic.password_set ? 'Configurado' : 'Sin configurar'}
					</span>
				</div>

				<p class="mt-2 text-sm leading-relaxed text-muted">
					Usa estas credenciales para conectar un cliente OpenSubsonic. La contraseña no se vuelve a mostrar.
				</p>

				<form
					class="mt-3 grid gap-3 sm:grid-cols-2"
					onsubmit={(event) => {
						event.preventDefault();
						void save();
					}}
				>
					<div>
						<label for="subsonic-username" class="text-xs font-medium text-muted">Usuario</label>
						<input
							id="subsonic-username"
							bind:value={username}
							autocomplete="username"
							class="mt-2 h-10 w-full rounded-xl border border-line bg-canvas px-3 text-sm text-ink transition placeholder:text-faint focus:border-accent/50 focus:outline-none"
						/>
					</div>
					<div>
						<label for="subsonic-password" class="text-xs font-medium text-muted">
							Contraseña
						</label>
						<input
							id="subsonic-password"
							bind:value={password}
							type="password"
							autocomplete="new-password"
							placeholder={subsonic?.password_set ? '••••••••' : 'Elige una contraseña'}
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
							Guardar credenciales
						</button>
						{#if subsonic?.password_set}
							<span class="text-xs text-muted">Actualizar sustituye la contraseña anterior.</span>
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
						Dirección para tu cliente
					</p>
					<p class="mt-2 font-mono text-xs break-all text-ink">
						{origin || 'http://127.0.0.1:8080'}/rest
					</p>
					<p class="mt-2 flex items-start gap-2 text-xs leading-relaxed text-muted">
						<ShieldCheck class="mt-0.5 shrink-0 text-mint" size={14} />
						Compatible con autenticación por token y contraseña. Solo lectura: catálogo, búsqueda, streaming
						con Range y carátulas.
					</p>
				</div>
			</section>
		{/if}

		{#if section === 'servidor'}
			<ServerMetrics />
			<ServerOverview />
		{/if}
	</div>
	{/if}
</div>

<style>
.settings-heading{display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:.45rem 1rem;margin:0 0 .58rem}
.settings-heading h1{font-family:var(--font-display);font-size:clamp(1.63rem,3vw,2.1rem);font-weight:650;line-height:1.04;letter-spacing:-.043em;color:var(--ink)}
.settings-heading p{min-width:0;max-width:34rem;overflow-wrap:anywhere}
.admin-links{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,16rem),1fr));gap:.5rem;margin-top:.75rem}
.admin-links a{display:flex;align-items:center;gap:.55rem;min-height:48px;padding:.6rem .72rem;border:1px solid var(--line);border-radius:.62rem;background:var(--surface);font-size:.84rem;color:var(--native-copy)}
.admin-links a :global(svg:first-child){color:var(--native-mint);flex-shrink:0}
.admin-links a :global(svg:last-child){margin-inline-start:auto;flex-shrink:0}
.admin-links a:hover{background:var(--native-mint-low);color:var(--native-on-mint)}
.settings-view section{scroll-margin-top:5rem;min-width:0}
.settings-view :global(:is(button,a,select,input):focus-visible){outline:2px solid var(--native-mint);outline-offset:2px}
</style>
