<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import {
		ArrowUpRight,
		CircleCheck,
		FolderOpen,
		KeyRound,
		LoaderCircle,
		Music2,
		Plus,
		Podcast,
		Server,
		ShieldCheck,
		Sparkles,
		Wrench,
		X
	} from '@lucide/svelte';
	import Modal from '#lib/components/Modal.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import {
		getLibrarySettings,
		getSubsonicSettings,
		getSystemInfo,
		updateLibrarySettings,
		updateSubsonicSettings,
		type DirectoryKind,
		type LibraryDirectory,
		type SubsonicSettings,
		type SystemInfo
	} from '#lib/api/client.js';

	let subsonic = $state<SubsonicSettings | null>(null);
	let system = $state<SystemInfo | null>(null);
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
	const settingsSections = [
		{ href: '#biblioteca', label: 'Carpetas', index: '01' },
		{ href: '#subsonic', label: 'OpenSubsonic', index: '02' },
		{ href: '#acceso', label: 'Acceso y usuarios', index: '03' },
		{ href: '#almacenamiento', label: 'Copias y almacenamiento', index: '04' },
		{ href: '#herramientas', label: 'Herramientas', index: '05' },
		{ href: '#servidor', label: 'Servidor', index: '06' }
	];

	onMount(() => {
		origin = window.location.origin;
		void load();
	});

	async function load() {
		loading = true;
		error = null;
		try {
			const [settings, info, librarySettings] = await Promise.all([
				getSubsonicSettings(),
				getSystemInfo(),
				getLibrarySettings()
			]);
			subsonic = settings;
			system = info;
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

<div class="mx-auto max-w-[1240px]">
	<PageHeader
		kicker="Sistema"
		title="Ajustes del"
		accent="servidor."
		description="Biblioteca, OpenSubsonic, acceso, copias y herramientas: todo lo que se configura, en un solo lugar."
	/>

	{#if error}
		<p class="mt-6 rounded-2xl border border-danger/30 bg-danger/5 px-4 py-3 text-sm text-danger">
			{error}
		</p>
	{/if}

	<nav
		class="mt-4 flex gap-2 overflow-x-auto rounded-[1.2rem] border border-line bg-surface/55 p-2 lg:hidden"
		aria-label="Secciones de ajustes"
	>
		{#each settingsSections as item (item.href)}
			<a
				href={item.href}
				class="shrink-0 rounded-full border border-line px-3 py-1.5 text-[11px] font-medium text-muted transition hover:border-accent/40 hover:text-ink"
			>
				{item.label}
			</a>
		{/each}
	</nav>

	<div class="mt-5 grid gap-5 lg:grid-cols-[205px_minmax(0,1fr)]">
		<nav class="hidden lg:block" aria-label="Secciones de ajustes">
			<div class="sticky top-24 rounded-[1.35rem] border border-line bg-surface/55 p-3">
				<p class="px-2 pt-1 pb-2 font-mono text-[9px] tracking-[0.18em] text-faint uppercase">
					Secciones
				</p>
				<ul class="space-y-0.5">
					{#each settingsSections as item (item.href)}
						<li>
							<a
								href={item.href}
								class="group flex items-center gap-2.5 rounded-xl px-2.5 py-2 text-xs text-muted transition hover:bg-surface-raised/60 hover:text-ink"
							>
								<span class="font-mono text-[9px] text-faint group-hover:text-accent">
									{item.index}
								</span>
								<span>{item.label}</span>
							</a>
						</li>
					{/each}
				</ul>
			</div>
		</nav>
		<div class="min-w-0 space-y-5">
			<section id="biblioteca" class="rounded-panel border border-line bg-surface p-6 sm:p-7">
				<div class="flex items-start justify-between gap-4">
					<div class="flex items-center gap-3">
						<span
							class="grid size-10 place-items-center rounded-xl border border-line bg-surface-raised text-accent"
						>
							<FolderOpen size={18} />
						</span>
						<div>
							<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">Carpetas</h2>
							<p class="text-xs text-muted">Música y podcasts, siempre listos</p>
						</div>
					</div>
					<div class="flex shrink-0 flex-wrap items-center justify-end gap-2">
						<span
							class="rounded-full border border-line px-2.5 py-1 text-[10px] tracking-[0.14em] text-faint uppercase"
						>
							{directories.length}
							{directories.length === 1 ? 'ubicación' : 'ubicaciones'}
						</span>
						<button
							type="button"
							onclick={openFolderModal}
							class="inline-flex h-9 items-center gap-1.5 rounded-full border border-line-strong bg-surface px-3.5 text-xs font-medium text-ink transition hover:border-accent/40 hover:bg-accent/5"
						>
							<Plus size={14} class="text-accent" />
							Añadir carpeta
						</button>
					</div>
				</div>
				<p class="mt-5 text-sm leading-relaxed text-muted">
					Audiofonyx crea y vigila automáticamente una carpeta para música y otra para podcasts.
					Puedes añadir otras rutas si guardas tu colección en más sitios y elegir qué tipo de
					contenido recibirá cada una.
				</p>

				<ul class="mt-5 space-y-2.5">
					{#each directories as directory, index (directory.path)}
						{@const TypeIcon = directory.kind === 'podcasts' ? Podcast : Music2}
						<li
							class="flex flex-col gap-3 rounded-2xl border border-line bg-surface-raised/40 p-3.5 sm:flex-row sm:items-center"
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
											class="inline-flex items-center gap-1 rounded-full bg-accent/10 px-2 py-0.5 text-[10px] font-medium text-accent"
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
										class="h-9 rounded-full border border-line bg-surface px-3 text-xs text-ink transition focus:border-accent focus:outline-none disabled:opacity-50"
									>
										<option value="music">Música</option>
										<option value="podcasts">Podcasts</option>
									</select>
									<button
										type="button"
										aria-label={`Quitar carpeta ${directory.path}`}
										disabled={savingDirectory}
										onclick={() => void removeDirectory(directory.path)}
										class="grid size-9 shrink-0 place-items-center rounded-full text-faint transition hover:bg-danger/15 hover:text-danger disabled:opacity-40"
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
							class="rounded-full border border-line px-4 py-2 text-xs text-muted transition hover:border-line-strong hover:text-ink disabled:opacity-40"
						>
							Cancelar
						</button>
						<button
							type="submit"
							form="add-folder-form"
							disabled={savingDirectory || !newDirectory.trim()}
							class="inline-flex items-center gap-2 rounded-full bg-accent px-4 py-2 text-xs font-semibold text-accent-ink transition disabled:cursor-not-allowed disabled:opacity-40"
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

			<section id="subsonic" class="rounded-panel border border-line bg-surface p-6 sm:p-7">
				<div class="flex items-start justify-between gap-4">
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
							<p class="text-xs text-muted">Cliente API compatible para música</p>
						</div>
					</div>
					<span
						class={[
							'inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-[10px] font-medium tracking-[0.12em] uppercase',
							subsonic?.password_set ? 'border-mint/30 text-mint' : 'border-line text-faint'
						]}
					>
						<span
							class={[
								'size-1.5 rounded-full',
								subsonic?.password_set ? 'bg-mint' : 'bg-faint'
							].join(' ')}
						></span>
						{subsonic?.password_set ? 'Configurado' : 'Sin configurar'}
					</span>
				</div>

				<p class="mt-5 text-sm leading-relaxed text-muted">
					Usa estas credenciales en Symfonium, Feishin, Amperfy u otro cliente OpenSubsonic. La
					contraseña se guarda cifrada y no se vuelve a mostrar.
				</p>

				<form
					class="mt-6 grid gap-4 sm:grid-cols-2"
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
							class="inline-flex items-center gap-2 rounded-full bg-accent px-5 py-2.5 text-sm font-semibold text-accent-ink transition hover:bg-accent-strong disabled:opacity-50"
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
					<p class="mt-4 flex items-center gap-2 text-sm text-mint">
						<CircleCheck size={16} />
						{success}
					</p>
				{/if}

				<div class="mt-6 rounded-2xl border border-line bg-canvas/40 p-4">
					<p class="text-[10px] font-medium tracking-[0.18em] text-faint uppercase">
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

			<div class="grid gap-5 sm:grid-cols-2">
				<section id="acceso" class="rounded-panel border border-line bg-surface p-6">
					<div class="flex items-center gap-3">
						<span
							class="grid size-10 place-items-center rounded-xl border border-line bg-surface-raised text-muted"
						>
							<KeyRound size={18} />
						</span>
						<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
							Acceso y usuarios
						</h2>
					</div>
					<p class="mt-3 text-sm leading-relaxed text-muted">
						Crea el primer administrador, inicia sesión y gestiona usuarios y tokens para clientes.
					</p>
					<a
						href={resolve('/access')}
						class="mt-3 inline-flex items-center gap-2 text-sm font-medium text-accent transition hover:text-accent-strong"
					>
						Gestionar acceso
						<ArrowUpRight size={15} />
					</a>
				</section>

				<section id="almacenamiento" class="rounded-panel border border-line bg-surface p-6">
					<p class="text-[10px] font-medium tracking-[0.18em] text-faint uppercase">
						Almacenamiento y copias
					</p>
					<p class="mt-2 text-sm leading-relaxed text-muted">
						Consulta el uso de disco, crea una copia consistente de SQLite y descárgala.
					</p>
					<a
						href={resolve('/maintenance')}
						class="mt-3 inline-flex items-center gap-2 text-sm font-medium text-accent transition hover:text-accent-strong"
					>
						Abrir mantenimiento
						<ArrowUpRight size={15} />
					</a>
				</section>

				<section id="herramientas" class="rounded-panel border border-line bg-surface p-6">
					<div class="flex items-center gap-3">
						<span
							class="grid size-10 place-items-center rounded-xl border border-line bg-surface-raised text-muted"
						>
							<Wrench size={18} />
						</span>
						<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
							Herramientas
						</h2>
					</div>
					<p class="mt-2 text-sm leading-relaxed text-muted">
						Instala, fija y actualiza yt-dlp y QuickJS; consulta el doctor de dependencias.
					</p>
					<a
						href={resolve('/tools')}
						class="mt-3 inline-flex items-center gap-2 text-sm font-medium text-accent transition hover:text-accent-strong"
					>
						Abrir herramientas
						<ArrowUpRight size={15} />
					</a>
				</section>
				<section id="servidor" class="rounded-panel border border-line bg-surface p-6">
					<div class="flex items-center gap-3">
						<span
							class="grid size-10 place-items-center rounded-xl border border-line bg-surface-raised text-muted"
						>
							<Server size={18} />
						</span>
						<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">Servidor</h2>
					</div>
					<dl class="mt-5 space-y-3 text-sm">
						<div class="flex items-baseline justify-between gap-3">
							<dt class="text-muted">Versión</dt>
							<dd class="font-mono text-xs text-ink">{loading ? '…' : (system?.version ?? '—')}</dd>
						</div>
						<div class="flex items-baseline justify-between gap-3">
							<dt class="text-muted">API</dt>
							<dd class="font-mono text-xs text-ink">{system?.api_version ?? 'v1'}</dd>
						</div>
						<div class="flex items-baseline justify-between gap-3">
							<dt class="text-muted">Go</dt>
							<dd class="font-mono text-xs text-ink">{system?.go_version ?? '—'}</dd>
						</div>
					</dl>
					<a
						href={resolve('/library')}
						class="mt-5 inline-flex items-center gap-2 text-sm font-medium text-accent transition hover:text-accent-strong"
					>
						Gestionar biblioteca
						<ArrowUpRight size={15} />
					</a>
				</section>
			</div>
		</div>
	</div>
</div>
