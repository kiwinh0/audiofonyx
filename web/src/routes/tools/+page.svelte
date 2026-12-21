<script lang="ts">
	import { onMount } from 'svelte';
	import {
		CircleCheck,
		CircleX,
		Download,
		LoaderCircle,
		Pin,
		PinOff,
		RefreshCw,
		ShieldCheck,
		Undo2,
		Wrench
	} from '@lucide/svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import {
		activateTool,
		checkToolUpdates,
		getToolAutoUpdate,
		getTools,
		getToolsDoctor,
		installTool,
		pinTool,
		rollbackTool,
		setToolAutoUpdate,
		unpinTool,
		type ToolDoctorReport,
		type ToolInfo,
		type ToolStatus
	} from '#lib/api/client.js';

	let status = $state<ToolStatus | null>(null);
	let doctor = $state<ToolDoctorReport | null>(null);
	let loading = $state(true);
	let busy = $state<string | null>(null);
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);
	let versionInputs = $state<Record<string, string>>({});
	let autoUpdate = $state(false);

	const diagnosticLabels: Record<string, string> = {
		'yt-dlp': 'yt-dlp',
		quickjs: 'QuickJS-ng',
		ffmpeg: 'FFmpeg',
		ffprobe: 'ffprobe'
	};

	const locked = $derived(busy !== null);

	onMount(() => {
		void reload();
	});

	async function reload() {
		loading = true;
		error = null;
		try {
			const [nextStatus, nextDoctor, auto] = await Promise.all([
				getTools(),
				getToolsDoctor(),
				getToolAutoUpdate()
			]);
			status = nextStatus;
			doctor = nextDoctor;
			autoUpdate = auto.enabled;
		} catch (cause) {
			error = errorMessage(cause, 'No se pudo leer el estado de las herramientas.');
		} finally {
			loading = false;
		}
	}

	async function run(key: string, action: () => Promise<void>) {
		if (locked) return;
		busy = key;
		error = null;
		notice = null;
		try {
			await action();
		} catch (cause) {
			error = errorMessage(cause, 'La operación falló.');
		} finally {
			busy = null;
		}
	}

	async function refreshDoctor() {
		doctor = await getToolsDoctor();
	}

	function handleCheckUpdates() {
		void run('check', async () => {
			status = await checkToolUpdates();
			notice = 'Actualizaciones comprobadas.';
		});
	}

	function toggleAutoUpdate() {
		void run('auto-update', async () => {
			autoUpdate = (await setToolAutoUpdate(!autoUpdate)).enabled;
			notice = autoUpdate
				? 'Actualización automática activada.'
				: 'Actualización automática desactivada.';
		});
	}

	function handleDoctor() {
		void run('doctor', async () => {
			await refreshDoctor();
			notice = 'Diagnóstico actualizado.';
		});
	}

	function handleInstall(name: string, version: string) {
		void run(`${name}:install`, async () => {
			status = await installTool(name, version, true);
			await refreshDoctor();
			versionInputs[name] = '';
			notice =
				version === 'latest'
					? 'Última versión instalada y activada.'
					: `Versión ${version} instalada y activada.`;
		});
	}

	function handleInstallInput(tool: ToolInfo) {
		const version = (versionInputs[tool.name] ?? '').trim();
		if (version) handleInstall(tool.name, version);
	}

	function handleActivate(name: string, version: string) {
		void run(`${name}:activate`, async () => {
			status = await activateTool(name, version);
			await refreshDoctor();
			notice = `Versión ${version} activada.`;
		});
	}

	function handlePin(name: string, version: string) {
		void run(`${name}:pin`, async () => {
			status = await pinTool(name, version);
			notice = `Versión ${version} fijada.`;
		});
	}

	function handleUnpin(name: string) {
		void run(`${name}:unpin`, async () => {
			status = await unpinTool(name);
			notice = 'Pin retirado.';
		});
	}

	function handleRollback(name: string) {
		void run(`${name}:rollback`, async () => {
			status = await rollbackTool(name);
			await refreshDoctor();
			notice = 'Se restauró la versión anterior.';
		});
	}

	function errorMessage(cause: unknown, fallback: string): string {
		return cause instanceof Error ? cause.message : fallback;
	}

	function sourceLabel(source: string): string {
		if (source === 'managed') return 'Gestionada';
		if (source === 'system') return 'Sistema';
		return 'No encontrada';
	}

	function sourceClass(source: string): string {
		if (source === 'managed') return 'border-mint/30 text-mint';
		if (source === 'system') return 'border-line text-muted';
		return 'border-danger/30 text-danger';
	}

	function formatDate(value: string): string {
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '';
		return date.toLocaleDateString('es', { day: '2-digit', month: 'short', year: 'numeric' });
	}

	function formatBytes(value: number): string {
		if (!Number.isFinite(value) || value <= 0) return '—';
		if (value >= 1024 * 1024) return `${(value / (1024 * 1024)).toFixed(1)} MB`;
		return `${Math.round(value / 1024)} KB`;
	}
</script>

<svelte:head><title>Herramientas · Audiofonyx</title></svelte:head>

<div class="mx-auto max-w-[1320px]">
	{#snippet headerActions()}
		<button
			type="button"
			disabled={locked}
			onclick={toggleAutoUpdate}
			aria-pressed={autoUpdate}
			class={[
				'inline-flex items-center gap-2 rounded-full border px-4 py-2.5 text-sm transition disabled:opacity-40',
				autoUpdate
					? 'border-accent/40 bg-accent/10 text-accent'
					: 'border-line bg-surface text-ink hover:border-accent/40'
			]}
		>
			{#if busy === 'auto-update'}
				<LoaderCircle class="animate-spin" size={15} />
			{:else}
				<CircleCheck size={15} />
			{/if}
			Auto-actualizar: {autoUpdate ? 'activado' : 'desactivado'}
		</button>
		<button
			type="button"
			disabled={locked}
			onclick={handleCheckUpdates}
			class="inline-flex items-center gap-2 rounded-full border border-line bg-surface px-4 py-2.5 text-sm text-ink transition hover:border-accent/40 disabled:opacity-40"
		>
			{#if busy === 'check'}
				<LoaderCircle class="animate-spin" size={15} />
			{:else}
				<RefreshCw size={15} />
			{/if}
			Comprobar actualizaciones
		</button>
	{/snippet}

	<PageHeader
		kicker="Sistema"
		title="Piezas de confianza."
		description="Versiones verificadas de yt-dlp y QuickJS-ng en data/tools, con manifiesto y SHA-256. Elige qué versión corre, fíjala o vuelve a la anterior."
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
			{#each [0, 1, 2] as skeleton (skeleton)}
				<div class="h-44 animate-pulse rounded-panel border border-line bg-surface"></div>
			{/each}
		</div>
	{:else if status}
		{#if doctor}
			<section class="mt-7 rounded-panel border border-line bg-surface p-5 sm:p-6">
				<div class="flex flex-wrap items-start justify-between gap-3">
					<div class="flex items-start gap-3">
						<span
							class="grid size-10 shrink-0 place-items-center rounded-xl border border-line bg-surface-raised text-accent"
						>
							<ShieldCheck size={18} />
						</span>
						<div>
							<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
								Salud de las herramientas
							</h2>
							<p class="mt-0.5 text-xs text-faint">
								Comprobado {formatDate(doctor.checked_at)} · el doctor no descarga nada
							</p>
						</div>
					</div>
					<div class="flex items-center gap-2">
						<span
							class={[
								'rounded-full border px-2.5 py-1 text-[10px] font-medium tracking-[0.12em] uppercase',
								doctor.ok ? 'border-mint/30 text-mint' : 'border-danger/30 text-danger'
							]}
						>
							{doctor.ok ? 'Todo bien' : 'Con incidencias'}
						</span>
						<button
							type="button"
							disabled={locked}
							onclick={handleDoctor}
							class="rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:text-ink disabled:opacity-40"
						>
							Revisar
						</button>
					</div>
				</div>
				<div class="mt-4 grid gap-2 sm:grid-cols-2 xl:grid-cols-4">
					{#each doctor.tools as diagnostic (diagnostic.tool)}
						<div class="min-w-0 rounded-xl border border-line bg-canvas/40 p-3">
							<div class="flex items-center justify-between gap-2">
								<span class="text-xs font-medium text-ink">
									{diagnosticLabels[diagnostic.tool] ?? diagnostic.tool}
								</span>
								{#if diagnostic.ok}
									<CircleCheck class="shrink-0 text-mint" size={15} />
								{:else}
									<CircleX class="shrink-0 text-danger" size={15} />
								{/if}
							</div>
							<p class="mt-1 truncate text-xs text-muted" title={diagnostic.version}>
								{diagnostic.ok ? diagnostic.version : diagnostic.error}
							</p>
							{#if diagnostic.path}
								<p class="mt-0.5 truncate font-mono text-[10px] text-faint" title={diagnostic.path}>
									{diagnostic.path}
								</p>
							{/if}
						</div>
					{/each}
				</div>
			</section>
		{/if}

		<div class="mt-5 space-y-4">
			{#each status.tools as tool (tool.name)}
				<article class="rounded-panel border border-line bg-surface p-5 sm:p-6">
					<div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
						<div class="flex min-w-0 items-start gap-3">
							<span
								class="grid size-10 shrink-0 place-items-center rounded-xl border border-line bg-surface-raised text-muted"
							>
								<Wrench size={17} />
							</span>
							<div class="min-w-0">
								<div class="flex flex-wrap items-center gap-2">
									<h2 class="font-display text-2xl font-medium tracking-[-0.03em] text-ink">
										{tool.display_name}
									</h2>
									<span
										class={[
											'rounded-full border px-2 py-0.5 text-[10px] font-medium tracking-[0.12em] uppercase',
											sourceClass(tool.active_source)
										]}
									>
										{sourceLabel(tool.active_source)}
									</span>
									{#if tool.pinned_version}
										<span
											class="inline-flex items-center gap-1 rounded-full border border-accent/30 px-2 py-0.5 text-[10px] text-accent"
										>
											<Pin size={10} /> Fijada
										</span>
									{/if}
								</div>
								<p class="mt-1 text-sm text-muted">{tool.description}</p>
							</div>
						</div>
					</div>

					<div class="mt-4 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted">
						<span>
							Activa:
							{#if tool.active_source === 'managed'}
								<span class="font-mono text-ink">{tool.active_version}</span>
							{:else if tool.active_source === 'system'}
								<span class="text-ink">Sistema</span>
								{#if tool.system_path}
									<code class="ml-1 font-mono text-[10px] break-all text-faint">
										{tool.system_path}
									</code>
								{/if}
							{:else}
								<span class="text-danger">No encontrada</span>
							{/if}
						</span>
						{#if tool.recommended_version}
							<span class="text-faint">
								Probada con este build: <span class="font-mono">{tool.recommended_version}</span>
							</span>
						{/if}
						{#if tool.latest_version}
							<span class="text-faint">
								Última disponible: <span class="font-mono text-ink">{tool.latest_version}</span>
								{#if tool.latest_checked_at}
									· {formatDate(tool.latest_checked_at)}
								{/if}
							</span>
						{/if}
					</div>

					{#if !tool.managed}
						<p class="mt-4 text-sm leading-relaxed text-muted">
							La aporta el sistema (imagen o entorno de ejecución). Audiofonyx no la descarga ni la
							actualiza desde aquí.
						</p>
					{:else}
						<div class="mt-5 border-t border-line pt-4">
							<div class="flex flex-wrap items-center justify-between gap-2">
								<p class="text-[10px] font-medium tracking-[0.18em] text-faint uppercase">
									Versiones gestionadas
								</p>
								{#if tool.previous_version && !tool.pinned_version}
									<button
										type="button"
										disabled={locked}
										onclick={() => handleRollback(tool.name)}
										class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:text-ink disabled:opacity-40"
									>
										<Undo2 size={13} />
										Volver a {tool.previous_version}
									</button>
								{/if}
							</div>

							{#if tool.installed.length === 0}
								<p class="mt-2 text-sm text-muted">
									Todavía no hay versiones gestionadas. Se usará la del sistema si existe.
								</p>
							{:else}
								<ul class="mt-2 space-y-2">
									{#each tool.installed as version (version.version)}
										<li
											class="flex flex-col gap-2 rounded-xl border border-line bg-canvas/40 p-3 sm:flex-row sm:items-center sm:justify-between"
										>
											<div class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
												<span class="font-mono text-sm text-ink">{version.version}</span>
												{#if version.active}
													<span
														class="rounded-full border border-accent/30 px-2 py-0.5 text-[10px] text-accent"
													>
														Activa
													</span>
												{/if}
												{#if version.pinned}
													<span
														class="inline-flex items-center gap-1 rounded-full border border-accent/30 px-2 py-0.5 text-[10px] text-accent"
													>
														<Pin size={10} /> Fijada
													</span>
												{/if}
												<span class="text-[11px] text-faint">
													{formatDate(version.installed_at)} · {formatBytes(version.size)}
												</span>
												<span
													class="font-mono text-[10px] text-faint"
													title={`SHA-256: ${version.sha256}`}
												>
													sha256 {version.sha256.slice(0, 10)}…
												</span>
											</div>
											<div class="flex shrink-0 flex-wrap items-center gap-2">
												{#if version.active}
													{#if version.pinned}
														<button
															type="button"
															disabled={locked}
															onclick={() => handleUnpin(tool.name)}
															class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:text-ink disabled:opacity-40"
														>
															<PinOff size={13} /> Quitar pin
														</button>
													{:else}
														<button
															type="button"
															disabled={locked}
															onclick={() => handlePin(tool.name, version.version)}
															class="inline-flex items-center gap-1.5 rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:text-ink disabled:opacity-40"
														>
															<Pin size={13} /> Fijar
														</button>
													{/if}
												{:else}
													<button
														type="button"
														disabled={locked || Boolean(tool.pinned_version)}
														onclick={() => handleActivate(tool.name, version.version)}
														class="rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:border-accent/40 hover:text-accent disabled:opacity-40"
													>
														Usar
													</button>
												{/if}
											</div>
										</li>
									{/each}
								</ul>
							{/if}

							{#if tool.pinned_version}
								<p class="mt-3 text-xs leading-relaxed text-muted">
									Fijada a <span class="font-mono text-ink">{tool.pinned_version}</span>. Quita el
									pin para actualizar o cambiar de versión.
								</p>
							{:else}
								<div
									class="mt-4 flex flex-col gap-3 border-t border-line pt-4 sm:flex-row sm:items-center sm:justify-between"
								>
									<div class="flex flex-wrap items-center gap-2">
										{#if tool.latest_version}
											{#if tool.latest_version === tool.active_version}
												<span class="inline-flex items-center gap-1.5 text-xs text-mint">
													<CircleCheck size={14} /> Al día con {tool.latest_version}
												</span>
											{:else}
												<button
													type="button"
													disabled={locked}
													onclick={() => handleInstall(tool.name, 'latest')}
													class="inline-flex items-center gap-1.5 rounded-full bg-accent px-3.5 py-2 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong disabled:opacity-40"
												>
													{#if busy === `${tool.name}:install`}
														<LoaderCircle class="animate-spin" size={13} />
													{:else}
														<Download size={13} />
													{/if}
													Instalar {tool.latest_version}
												</button>
											{/if}
										{:else if tool.installed.length === 0}
											<button
												type="button"
												disabled={locked}
												onclick={() => handleInstall(tool.name, 'latest')}
												class="inline-flex items-center gap-1.5 rounded-full bg-accent px-3.5 py-2 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong disabled:opacity-40"
											>
												{#if busy === `${tool.name}:install`}
													<LoaderCircle class="animate-spin" size={13} />
												{:else}
													<Download size={13} />
												{/if}
												Instalar última
											</button>
										{:else}
											<span class="text-xs text-faint">
												Comprueba actualizaciones para ver si hay una nueva.
											</span>
										{/if}
									</div>
									<form
										class="flex min-w-0 items-center gap-2"
										onsubmit={(event) => {
											event.preventDefault();
											handleInstallInput(tool);
										}}
									>
										<label class="sr-only" for={`install-${tool.name}`}>
											Instalar versión de {tool.display_name}
										</label>
										<input
											id={`install-${tool.name}`}
											bind:value={versionInputs[tool.name]}
											placeholder={tool.recommended_version ?? 'versión'}
											autocomplete="off"
											class="h-9 w-36 rounded-full border border-line bg-canvas px-3 font-mono text-xs text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
										/>
										<button
											type="submit"
											disabled={locked || !(versionInputs[tool.name] ?? '').trim()}
											class="rounded-full border border-line px-3 py-1.5 text-xs text-muted transition hover:text-ink disabled:opacity-40"
										>
											Instalar y usar
										</button>
									</form>
								</div>
							{/if}
						</div>
					{/if}
				</article>
			{/each}
		</div>
	{/if}

	<p class="mt-8 text-sm leading-relaxed text-muted">
		Cada versión se descarga de una release oficial de GitHub, se verifica su SHA-256 y se prueba
		antes de activarla. Si algo falla, la versión anterior sigue disponible.
	</p>
</div>
