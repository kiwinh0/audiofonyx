<script lang="ts">
	import { tr, formatLocalDate, type MessageKey } from '#lib/i18n.svelte.js';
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
			error = errorMessage(cause, tr('tools.readError'));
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
			error = errorMessage(cause, tr('tools.actionError'));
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
			notice = tr('tools.checked');
		});
	}

	function toggleAutoUpdate() {
		void run('auto-update', async () => {
			autoUpdate = (await setToolAutoUpdate(!autoUpdate)).enabled;
			notice = autoUpdate ? tr('tools.autoOn') : tr('tools.autoOff');
		});
	}

	function handleDoctor() {
		void run('doctor', async () => {
			await refreshDoctor();
			notice = tr('tools.diagnosisUpdated');
		});
	}

	function handleInstall(name: string, version: string) {
		void run(`${name}:install`, async () => {
			status = await installTool(name, version, true);
			await refreshDoctor();
			versionInputs[name] = '';
			notice =
				version === 'latest' ? tr('tools.latestActivated') : tr('tools.installed', { version });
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
			notice = tr('tools.activated', { version });
		});
	}

	function handlePin(name: string, version: string) {
		void run(`${name}:pin`, async () => {
			status = await pinTool(name, version);
			notice = tr('tools.pinnedVersion', { version });
		});
	}

	function handleUnpin(name: string) {
		void run(`${name}:unpin`, async () => {
			status = await unpinTool(name);
			notice = tr('tools.unpinned');
		});
	}

	function handleRollback(name: string) {
		void run(`${name}:rollback`, async () => {
			status = await rollbackTool(name);
			await refreshDoctor();
			notice = tr('tools.restored');
		});
	}

	function errorMessage(cause: unknown, fallback: string): string {
		return cause instanceof Error ? cause.message : fallback;
	}

	/** What each tool is for. One this page does not know keeps the server's own words. */
	const uses: Record<string, MessageKey> = {
		'yt-dlp': 'tools.useYtDlp',
		quickjs: 'tools.useQuickJs',
		ffmpeg: 'tools.useFfmpeg'
	};
	function describe(tool: { name: string; description: string }): string {
		return uses[tool.name] ? tr(uses[tool.name]) : tool.description;
	}

	function sourceLabel(source: string): string {
		if (source === 'managed') return tr('tools.managed');
		if (source === 'system') return tr('tools.system');
		return tr('tools.missing');
	}

	function sourceClass(source: string): string {
		if (source === 'managed') return 'text-mint';
		if (source === 'system') return 'text-muted';
		return 'text-danger';
	}

	function formatDate(value: string): string {
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '';
		return formatLocalDate(date, { day: '2-digit', month: 'short', year: 'numeric' });
	}

	function formatBytes(value: number): string {
		if (!Number.isFinite(value) || value <= 0) return '—';
		if (value >= 1024 * 1024) return `${(value / (1024 * 1024)).toFixed(1)} MB`;
		return `${Math.round(value / 1024)} KB`;
	}
</script>

<svelte:head><title>{tr('tools.title')} · Audiofonyx</title></svelte:head>

<div class="tools-view mx-auto max-w-[1320px]">
	<header class="tools-heading">
		<h1>{tr('tools.title')}</h1>
		{#if error}
			<p class="text-xs text-danger" role="alert">{error}</p>
		{:else if notice}
			<p class="text-xs text-accent" role="status">{notice}</p>
		{/if}
	</header>

	<div class="tools-actions" role="group" aria-label={tr('tools.updates')}>
		<button
			type="button"
			disabled={locked}
			onclick={toggleAutoUpdate}
			aria-pressed={autoUpdate}
			class={[
				'inline-flex items-center gap-2 rounded-[.58rem] border px-4 py-2.5 text-sm transition disabled:opacity-40',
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
			{tr('tools.auto')}
		</button>
		<button
			type="button"
			disabled={locked}
			onclick={handleCheckUpdates}
			class="inline-flex items-center gap-2 rounded-[.58rem] border border-line bg-surface px-4 py-2.5 text-sm text-ink transition hover:border-accent/40 disabled:opacity-40"
		>
			{#if busy === 'check'}
				<LoaderCircle class="animate-spin" size={15} />
			{:else}
				<RefreshCw size={15} />
			{/if}
			{tr('tools.check')}
		</button>
	</div>

	{#if loading}
		<div class="mt-8 space-y-4" aria-hidden="true">
			{#each [0, 1, 2] as skeleton (skeleton)}
				<div class="h-44 animate-pulse rounded-panel border border-line bg-surface"></div>
			{/each}
		</div>
	{:else if status}
		{#if doctor}
			<section class="mt-3 rounded-panel border border-line bg-surface p-3 sm:p-4">
				<div class="flex flex-wrap items-start justify-between gap-3">
					<div class="flex items-start gap-3">
						<span
							class="grid size-10 shrink-0 place-items-center rounded-xl border border-line bg-surface-raised text-accent"
						>
							<ShieldCheck size={18} />
						</span>
						<div>
							<h2 class="font-display text-xl font-medium tracking-[-0.02em] text-ink">
								{tr('tools.diagnostics')}
							</h2>
							<p class="mt-0.5 text-xs text-faint">
								{tr('tools.checkedAt', { date: formatDate(doctor.checked_at) })}
							</p>
						</div>
					</div>
					<div class="flex items-center gap-2">
						<span class={['text-xs font-medium', doctor.ok ? 'text-mint' : 'text-danger']}>
							{doctor.ok ? tr('tools.oK') : tr('tools.issues')}
						</span>
						<button
							type="button"
							disabled={locked}
							onclick={handleDoctor}
							class="rounded-[.58rem] border border-line px-3 py-1.5 text-xs text-muted transition hover:text-ink disabled:opacity-40"
						>
							{tr('tools.review')}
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
								{diagnostic.ok
									? diagnostic.version
									: diagnostic.path
										? diagnostic.error
										: tr('tools.missing')}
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

		<div class="mt-4 space-y-3">
			<h2 class="text-sm font-semibold text-ink">{tr('tools.versions')}</h2>
			{#each status.tools as tool (tool.name)}
				<article class="rounded-panel border border-line bg-surface p-3 sm:p-4">
					<div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
						<div class="flex min-w-0 items-start gap-3">
							<span
								class="grid size-10 shrink-0 place-items-center rounded-xl border border-line bg-surface-raised text-muted"
							>
								<Wrench size={17} />
							</span>
							<div class="min-w-0">
								<div class="flex flex-wrap items-center gap-2">
									<h3 class="font-display text-lg font-semibold tracking-[-0.02em] text-ink">
										{tool.display_name}
									</h3>
									<span class={['text-xs font-medium', sourceClass(tool.active_source)]}>
										{sourceLabel(tool.active_source)}
									</span>
									{#if tool.pinned_version}
										<span
											class="inline-flex items-center gap-1 text-[11px] font-medium text-accent"
										>
											<Pin size={10} />
											{tr('tools.pinned')}
										</span>
									{/if}
								</div>
								<p class="mt-1 text-sm text-muted">{describe(tool)}</p>
							</div>
						</div>
					</div>

					<div class="mt-4 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted">
						<span>
							{tr('tools.currentLabel')}
							{#if tool.active_source === 'managed'}
								<span class="font-mono text-ink">{tool.active_version}</span>
							{:else if tool.active_source === 'system'}
								<span class="text-ink">{tr('tools.system')}</span>
								{#if tool.system_path}
									<code class="ms-1 font-mono text-[10px] break-all text-faint">
										{tool.system_path}
									</code>
								{/if}
							{:else}
								<span class="text-danger">{tr('tools.missing')}</span>
							{/if}
						</span>
						{#if tool.recommended_version}
							<span class="text-faint">
								{tr('tools.tested')} <span class="font-mono">{tool.recommended_version}</span>
							</span>
						{/if}
						{#if tool.latest_version}
							<span class="text-faint">
								{tr('tools.latest')} <span class="font-mono text-ink">{tool.latest_version}</span>
								{#if tool.latest_checked_at}
									· {formatDate(tool.latest_checked_at)}
								{/if}
							</span>
						{/if}
					</div>

					{#if !tool.managed}
						<p class="mt-4 text-sm leading-relaxed text-muted">
							{tr('tools.systemProvided')}
						</p>
					{:else}
						<div class="mt-5 border-t border-line pt-4">
							<div class="flex flex-wrap items-center justify-between gap-2">
								<p class="text-xs font-semibold text-ink">
									{tr('tools.managedVersions')}
								</p>
								{#if tool.previous_version && !tool.pinned_version}
									<button
										type="button"
										disabled={locked}
										onclick={() => handleRollback(tool.name)}
										class="inline-flex items-center gap-1.5 rounded-[.58rem] border border-line px-3 py-1.5 text-xs text-muted transition hover:text-ink disabled:opacity-40"
									>
										<Undo2 size={13} />
										{tr('tools.rollback', { version: tool.previous_version })}
									</button>
								{/if}
							</div>

							{#if tool.installed.length === 0}
								<p class="mt-2 text-sm text-muted">
									{tr('tools.noneManaged')}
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
													<span class="text-[11px] font-medium text-accent">
														{tr('tools.active')}
													</span>
												{/if}
												{#if version.pinned}
													<span
														class="inline-flex items-center gap-1 text-[11px] font-medium text-accent"
													>
														<Pin size={10} />
														{tr('tools.pinned')}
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
															class="inline-flex items-center gap-1.5 rounded-[.58rem] border border-line px-3 py-1.5 text-xs text-muted transition hover:text-ink disabled:opacity-40"
														>
															<PinOff size={13} />
															{tr('tools.unpin')}
														</button>
													{:else}
														<button
															type="button"
															disabled={locked}
															onclick={() => handlePin(tool.name, version.version)}
															class="inline-flex items-center gap-1.5 rounded-[.58rem] border border-line px-3 py-1.5 text-xs text-muted transition hover:text-ink disabled:opacity-40"
														>
															<Pin size={13} />
															{tr('tools.pin')}
														</button>
													{/if}
												{:else}
													<button
														type="button"
														disabled={locked || Boolean(tool.pinned_version)}
														onclick={() => handleActivate(tool.name, version.version)}
														class="rounded-[.58rem] border border-line px-3 py-1.5 text-xs text-muted transition hover:border-accent/40 hover:text-accent disabled:opacity-40"
													>
														{tr('tools.use')}
													</button>
												{/if}
											</div>
										</li>
									{/each}
								</ul>
							{/if}

							{#if tool.pinned_version}
								<p class="mt-3 text-xs leading-relaxed text-muted">
									{tr('tools.pinnedHelp', { version: tool.pinned_version })}
								</p>
							{:else}
								<div
									class="mt-4 flex flex-col gap-3 border-t border-line pt-4 sm:flex-row sm:items-center sm:justify-between"
								>
									<div class="flex flex-wrap items-center gap-2">
										{#if tool.latest_version}
											{#if tool.latest_version === tool.active_version}
												<span class="inline-flex items-center gap-1.5 text-xs text-mint">
													<CircleCheck size={14} />
													{tr('tools.currentVersion', { version: tool.latest_version })}
												</span>
											{:else}
												<button
													type="button"
													disabled={locked}
													onclick={() => handleInstall(tool.name, 'latest')}
													class="inline-flex items-center gap-1.5 rounded-[.58rem] bg-accent px-3.5 py-2 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong disabled:opacity-40"
												>
													{#if busy === `${tool.name}:install`}
														<LoaderCircle class="animate-spin" size={13} />
													{:else}
														<Download size={13} />
													{/if}
													{tr('tools.install', { version: tool.latest_version })}
												</button>
											{/if}
										{:else if tool.installed.length === 0}
											<button
												type="button"
												disabled={locked}
												onclick={() => handleInstall(tool.name, 'latest')}
												class="inline-flex items-center gap-1.5 rounded-[.58rem] bg-accent px-3.5 py-2 text-xs font-semibold text-accent-ink transition hover:bg-accent-strong disabled:opacity-40"
											>
												{#if busy === `${tool.name}:install`}
													<LoaderCircle class="animate-spin" size={13} />
												{:else}
													<Download size={13} />
												{/if}
												{tr('tools.installLatest')}
											</button>
										{:else}
											<span class="text-xs text-faint">
												{tr('tools.findLatest')}
											</span>
										{/if}
									</div>
									<form
										class="flex min-w-0 flex-wrap items-center gap-2"
										onsubmit={(event) => {
											event.preventDefault();
											handleInstallInput(tool);
										}}
									>
										<label class="sr-only" for={`install-${tool.name}`}>
											{tr('tools.installVersion', { tool: tool.display_name })}
										</label>
										<input
											id={`install-${tool.name}`}
											bind:value={versionInputs[tool.name]}
											placeholder={tool.recommended_version ?? tr('tools.version')}
											autocomplete="off"
											class="h-9 w-36 rounded-[.58rem] border border-line bg-canvas px-3 font-mono text-xs text-ink placeholder:text-faint focus:border-accent/50 focus:outline-none"
										/>
										<button
											type="submit"
											disabled={locked || !(versionInputs[tool.name] ?? '').trim()}
											class="rounded-[.58rem] border border-line px-3 py-1.5 text-xs text-muted transition hover:text-ink disabled:opacity-40"
										>
											{tr('tools.installUse')}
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
		{tr('tools.validationHelp')}
	</p>
</div>

<style>
	.tools-heading,
	.tools-actions {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.45rem 1rem;
	}
	.tools-heading {
		margin: 0 0 0.58rem;
	}
	.tools-heading h1 {
		font-family: var(--font-display);
		font-size: clamp(1.63rem, 3vw, 2.1rem);
		font-weight: 650;
		line-height: 1.04;
		letter-spacing: -0.043em;
		color: var(--ink);
	}
	.tools-heading p {
		min-width: 0;
		max-width: 34rem;
		overflow-wrap: anywhere;
	}
	.tools-actions {
		justify-content: flex-end;
		gap: 0.35rem;
	}
	.tools-actions button {
		min-height: 35px;
		padding: 0.35rem 0.62rem;
		font-size: 0.74rem;
		line-height: 1.15;
	}
	.tools-view :global(:is(button, a, input):focus-visible) {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
</style>
