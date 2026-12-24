<script lang="ts">
	import { formatLocalDate, locale, tr, type MessageKey } from '#lib/i18n.svelte.js';
	import { onMount } from 'svelte';
	import { ChevronDown, LoaderCircle, RefreshCw, Wrench } from '@lucide/svelte';
	import SettingsFrame from '#lib/components/SettingsFrame.svelte';
	import { formatBytes } from '#lib/format.js';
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

	/** The tools whose versions are in view. */
	let opened = $state<Record<string, boolean>>({});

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
			await refreshDoctor();
			notice = tr('tools.checked');
		});
	}

	async function toggleAutoUpdate(input: HTMLInputElement) {
		await run('auto-update', async () => {
			autoUpdate = (await setToolAutoUpdate(input.checked)).enabled;
			notice = autoUpdate ? tr('tools.autoOn') : tr('tools.autoOff');
		});
		// The browser has already moved the switch: a refusal puts it back.
		input.checked = autoUpdate;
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

	/** The checks of a tool. FFmpeg comes with ffprobe, which has no row of its own. */
	const checks = (tool: ToolInfo) =>
		(doctor?.tools ?? []).filter(
			(check) => check.tool === tool.name || (tool.name === 'ffmpeg' && check.tool === 'ffprobe')
		);

	/** What does not work: the first check that failed, in the words of the server. */
	const failure = (tool: ToolInfo) => {
		if (tool.active_source === 'missing') return tr('tools.missing');
		const failed = checks(tool).find((check) => !check.ok);
		return failed ? (failed.path && failed.error) || tr('tools.missing') : '';
	};

	const updatable = (tool: ToolInfo) =>
		tool.managed &&
		!tool.pinned_version &&
		(tool.active_source === 'missing' ||
			Boolean(tool.latest_version && tool.latest_version !== tool.active_version));

	/** FFmpeg answers with a whole line of credits: only its number is of use here. */
	const versionOf = (tool: ToolInfo) => {
		const reported = checks(tool).find((check) => check.version)?.version ?? '';
		return tool.active_version || (/\bversion (\S+)/.exec(reported)?.[1] ?? reported);
	};

	const joined = (...parts: string[]) => parts.filter(Boolean).join(' · ');

	function formatDate(value: string): string {
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '';
		return formatLocalDate(date, { day: '2-digit', month: 'short', year: 'numeric' });
	}
</script>

{#snippet checkAction()}
	<button type="button" class="ui-button" disabled={locked} onclick={handleCheckUpdates}>
		<span class:motion-safe:animate-spin={busy === 'check'}>
			<RefreshCw size={15} aria-hidden="true" />
		</span>
		{tr('updates.check')}
	</button>
{/snippet}

<SettingsFrame
	area="admin"
	current="herramientas"
	{error}
	{notice}
	onretry={status ? undefined : () => void reload()}
	action={checkAction}
>
	{#if loading}
		<div class="ui-sheet h-64 motion-safe:animate-pulse" aria-hidden="true"></div>
	{:else if status}
		<section class="ui-sheet">
			<ul>
				<li class="ui-row">
					<span class="ui-row__icon"><RefreshCw size={18} aria-hidden="true" /></span>
					<label class="ui-text" for="tools-auto-update">
						<b>{tr('tools.auto')}</b>
						<small title={tr('tools.validationHelp')}>{tr('tools.autoHelp')}</small>
					</label>
					<input
						id="tools-auto-update"
						type="checkbox"
						role="switch"
						class="ui-switch"
						checked={autoUpdate}
						disabled={locked}
						onchange={(event) => void toggleAutoUpdate(event.currentTarget)}
					/>
				</li>
				{#each status.tools as tool (tool.name)}
					{@const problem = failure(tool)}
					{@const version = versionOf(tool)}
					<li class="tool">
						<div class="ui-row">
							<span class="ui-row__icon"><Wrench size={18} aria-hidden="true" /></span>
							<span class="ui-text">
								<b>{tool.display_name}</b>
								<small title={describe(tool)}>{describe(tool)}</small>
							</span>
							<span class="ui-row__actions">
								{#if version}<span class="ui-state version" title={version}>{version}</span>{/if}
								{#if problem}
									<span class="ui-state ui-state--bad version" title={problem}>{problem}</span>
								{:else if tool.pinned_version}
									<span class="ui-state">{tr('tools.pinned')}</span>
								{:else if tool.active_source === 'system'}
									<span class="ui-state ui-state--ok">{tr('tools.system')}</span>
								{:else if tool.latest_version && !updatable(tool)}
									<span class="ui-state ui-state--ok">{tr('tools.upToDate')}</span>
								{/if}
								{#if updatable(tool)}
									<button
										type="button"
										class={[
											'ui-button ui-button--small',
											tool.active_source === 'missing' && 'ui-button--main'
										]}
										aria-label={`${tr(tool.active_version ? 'updates.install' : 'tools.installAction')}: ${tool.display_name}`}
										title={tool.latest_version}
										disabled={locked}
										onclick={() => handleInstall(tool.name, 'latest')}
									>
										{#if busy === `${tool.name}:install`}
											<LoaderCircle class="motion-safe:animate-spin" size={14} aria-hidden="true" />
										{/if}
										{tr(tool.active_version ? 'updates.install' : 'tools.installAction')}
									</button>
								{/if}
								<button
									type="button"
									class="ui-icon-button"
									aria-expanded={opened[tool.name] ?? false}
									aria-controls={`tool-${tool.name}`}
									aria-label={`${tr('tools.versions')}: ${tool.display_name}`}
									onclick={() => (opened[tool.name] = !opened[tool.name])}
								>
									<ChevronDown size={16} aria-hidden="true" />
								</button>
							</span>
						</div>
						{#if opened[tool.name]}
							<ul id={`tool-${tool.name}`} class="versions">
								{#each tool.installed as installed (installed.version)}
									<li>
										<span title={`SHA-256: ${installed.sha256}`}>
											<b>{installed.version}</b>
											{joined(
												installed.active ? tr('tools.inUse') : '',
												formatDate(installed.installed_at),
												formatBytes(installed.size, locale.language)
											)}
										</span>
										{#if installed.active}
											<button
												type="button"
												class="ui-button ui-button--small"
												disabled={locked}
												onclick={() =>
													installed.pinned
														? handleUnpin(tool.name)
														: handlePin(tool.name, installed.version)}
											>
												{tr(installed.pinned ? 'tools.unpin' : 'tools.pin')}
											</button>
										{:else}
											<button
												type="button"
												class="ui-button ui-button--small"
												disabled={locked || Boolean(tool.pinned_version)}
												onclick={() =>
													installed.version === tool.previous_version
														? handleRollback(tool.name)
														: handleActivate(tool.name, installed.version)}
											>
												{installed.version === tool.previous_version
													? tr('tools.rollback', { version: installed.version })
													: tr('tools.use')}
											</button>
										{/if}
									</li>
								{:else}
									{#if tool.managed}<li>{tr('tools.noneManaged')}</li>{/if}
								{/each}
								{#if !tool.managed || tool.installed.length === 0}
									{#each checks(tool).filter((check) => check.path) as check (check.tool)}
										<li><span dir="ltr">{check.path}</span></li>
									{/each}
								{/if}
								{#if !tool.managed}
									<li>{tr('tools.systemProvided')}</li>
								{:else if tool.pinned_version}
									<li>{tr('tools.pinnedHelp', { version: tool.pinned_version })}</li>
								{:else}
									<li>
										<form
											onsubmit={(event) => {
												event.preventDefault();
												handleInstallInput(tool);
											}}
										>
											<label for={`install-${tool.name}`}>{tr('tools.otherVersion')}</label>
											<input
												id={`install-${tool.name}`}
												bind:value={versionInputs[tool.name]}
												placeholder={tool.recommended_version ?? tr('tools.version')}
												title={tool.recommended_version
													? `${tr('tools.tested')} ${tool.recommended_version}`
													: undefined}
												dir="ltr"
												autocomplete="off"
											/>
											<button
												type="submit"
												class="ui-button ui-button--small"
												disabled={locked || !(versionInputs[tool.name] ?? '').trim()}
											>
												{tr('tools.installUse')}
											</button>
										</form>
									</li>
								{/if}
							</ul>
						{/if}
					</li>
				{/each}
			</ul>
		</section>
	{/if}
</SettingsFrame>

<style>
	.tool {
		border-top: 1px solid var(--line);
	}
	.version {
		max-width: 16rem;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	[aria-expanded] > :global(svg) {
		transition: rotate 0.15s;
	}
	[aria-expanded='true'] > :global(svg) {
		rotate: 180deg;
	}
	.versions {
		padding: 0 1.125rem 0.75rem 4.375rem;
		color: var(--muted);
		font-size: 0.8125rem;
	}
	:global([dir='rtl']) .versions {
		padding-inline: 4.375rem 1.125rem;
	}
	.versions li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
		min-height: 2.75rem;
		padding-block: 0.35rem;
		border-top: 1px solid var(--line);
	}
	.versions span {
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.versions b {
		margin-inline-end: 0.35rem;
		color: var(--ink);
		font-weight: 600;
	}
	form {
		display: flex;
		flex: 1;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
	}
	form label {
		flex: 1 1 8rem;
	}
	form button {
		margin-inline-start: auto;
	}
	form input {
		width: 9rem;
		height: 2rem;
		padding: 0 0.625rem;
		border: 1px solid var(--line-strong);
		border-radius: 0.625rem;
		background: var(--canvas);
		color: var(--ink);
	}
	form input:focus-visible {
		outline: 2px solid var(--native-mint);
		outline-offset: 2px;
	}
	@container (max-width: 600px) {
		.versions,
		:global([dir='rtl']) .versions {
			padding-inline: 0.875rem;
		}
		.version {
			max-width: 10rem;
		}
	}
</style>
