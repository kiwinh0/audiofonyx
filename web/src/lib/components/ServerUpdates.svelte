<script lang="ts">
	import { onMount } from 'svelte';
	import { askConfirm } from '#lib/confirm.svelte.js';
	import { tr } from '#lib/i18n.svelte.js';
	import {
		ApiError,
		getSystemInfo,
		getUpdateStatus,
		requestManagedApply,
		requestManagedMigration,
		runReleaseUpdate,
		type UpdateStatus
	} from '#lib/api/client.js';
	import { confirmInstalledUpdate } from '#lib/update-confirmation.js';

	type Phase =
		| 'idle'
		| 'checking'
		| 'downloading'
		| 'verified'
		| 'requesting'
		| 'queued'
		| 'confirming'
		| 'installed'
		| 'uncertain'
		| 'error'
		| 'requestError';
	let releaseState = $state<UpdateStatus>();
	let phase = $state<Phase>('idle');
	let target = $state('');
	let checked = $state(false);
	let confirmingDialog = $state(false);
	let mounted = false;
	let cancellation: AbortController | undefined;
	const busy = $derived(
		confirmingDialog ||
			['checking', 'downloading', 'requesting', 'queued', 'confirming'].includes(phase)
	);
	const managedResult = $derived(['installed', 'uncertain', 'requestError'].includes(phase));

	let migrationVersion = $state('');
	let recoveryAcknowledged = $state(false);
	let migrationError = $state(false);
	const migrationAvailable = $derived(
		releaseState?.configured === true &&
			releaseState.can_apply === true &&
			releaseState.can_migrate === true &&
			!!releaseState.version &&
			releaseState.staged_file?.startsWith(releaseState.version + '/') === true &&
			!releaseState.queued_version
	);

	function closeMigration() {
		migrationVersion = '';
		recoveryAcknowledged = false;
		migrationError = false;
	}

	async function migrate(event: SubmitEvent) {
		event.preventDefault();
		const version = migrationVersion;
		if (busy || !migrationAvailable || version !== releaseState?.version || !recoveryAcknowledged)
			return;
		const form = event.currentTarget as HTMLFormElement;
		const data = new FormData(form);
		const password = data.get('password');
		const code = data.get('totp_code');
		const totp = typeof code === 'string' ? code.trim() : '';
		if (typeof password !== 'string' || !password) return;
		form.reset();
		recoveryAcknowledged = false;
		migrationError = false;
		target = version;
		const controller = new AbortController();
		cancellation = controller;
		phase = 'requesting';
		try {
			const result = await requestManagedMigration(version, password, totp, controller.signal);
			if (controller.signal.aborted) return;
			closeMigration();
			releaseState = result;
			if (result.queued_version === version) await confirmRestart(true);
			else phase = 'requestError';
		} catch (error) {
			if (controller.signal.aborted) return;
			if (
				error instanceof ApiError &&
				['invalid_credentials', 'totp_required'].includes(error.code)
			) {
				migrationError = true;
				phase = 'verified';
			} else {
				closeMigration();
				phase = 'requestError';
			}
		}
	}

	onMount(() => {
		mounted = true;
		const controller = new AbortController();
		void getUpdateStatus(controller.signal)
			.then((result) => {
				if (controller.signal.aborted) return;
				releaseState = result;
				if (result.can_apply && result.queued_version) {
					target = result.queued_version;
					void confirmRestart(true);
				}
			})
			.catch(() => {
				if (!controller.signal.aborted) phase = 'error';
			});
		return () => {
			mounted = false;
			controller.abort();
			cancellation?.abort();
		};
	});

	async function update(stage: boolean) {
		const controller = new AbortController();
		cancellation = controller;
		closeMigration();
		phase = stage ? 'downloading' : 'checking';
		try {
			const result = await runReleaseUpdate(stage, controller.signal);
			if (controller.signal.aborted) return;
			releaseState = result;
			checked = true;
			if (result.can_apply && result.queued_version) {
				target = result.queued_version;
				await confirmRestart(true);
			} else {
				phase = result.staged_file ? 'verified' : 'idle';
			}
		} catch {
			if (!controller.signal.aborted) phase = 'error';
		}
	}

	async function confirmRestart(queued = false) {
		const requested = target;
		if (!requested) return;
		const controller = new AbortController();
		cancellation = controller;
		phase = queued ? 'queued' : 'confirming';
		const result = await confirmInstalledUpdate(requested, getSystemInfo, controller.signal, {
			onProbe: () => {
				phase = 'confirming';
			}
		});
		if (result === 'cancelled') return;
		phase = result;
	}

	async function apply() {
		const version = releaseState?.version;
		if (
			busy ||
			!releaseState?.can_apply ||
			!releaseState.staged_file ||
			!version ||
			releaseState.queued_version
		)
			return;
		confirmingDialog = true;
		try {
			const approved = await askConfirm({
				title: tr('updates.apply'),
				message: tr('updates.applyConfirm', { version }),
				confirmLabel: tr('updates.apply')
			});
			if (!approved || !mounted) return;
			closeMigration();
			target = version;
			const controller = new AbortController();
			cancellation = controller;
			phase = 'requesting';
			try {
				const result = await requestManagedApply(version, controller.signal);
				if (controller.signal.aborted) return;
				releaseState = result;
				if (result.queued_version === version) await confirmRestart(true);
				else phase = 'requestError';
			} catch {
				if (controller.signal.aborted) return;
				phase = 'requestError';
			}
		} finally {
			confirmingDialog = false;
		}
	}
</script>

<section
	class="rounded-panel border border-line bg-surface p-4"
	aria-labelledby="server-release-updates"
>
	<h2 id="server-release-updates" class="font-display text-lg font-semibold text-ink">
		{tr('updates.heading')}
	</h2>
	<p class="mt-1 text-sm text-muted">{tr('updates.description')}</p>
	{#if releaseState?.configured && !managedResult}
		<div class="mt-3 flex flex-wrap items-center gap-2">
			<button
				class="min-h-10 rounded-lg border border-line px-3 text-sm text-ink disabled:opacity-50"
				type="button"
				disabled={busy}
				onclick={() => void update(false)}
			>
				{tr('updates.check')}
			</button>
			{#if releaseState.version && releaseState.can_stage && !releaseState.staged_file}
				<button
					class="min-h-10 rounded-lg bg-accent px-3 text-sm font-medium text-accent-ink disabled:opacity-50"
					type="button"
					disabled={busy}
					onclick={() => void update(true)}
				>
					{tr('updates.stage')}
				</button>
			{/if}
			{#if releaseState.can_apply && releaseState.staged_file && !releaseState.queued_version}
				<button
					class="min-h-10 rounded-lg border border-line-strong bg-surface-raised px-3 text-sm font-semibold text-ink hover:border-accent disabled:opacity-50"
					type="button"
					disabled={busy}
					onclick={() => void apply()}
				>
					{tr('updates.apply')}
				</button>
			{/if}
			{#if migrationAvailable && !migrationVersion}
				<button
					class="min-h-10 rounded-lg border border-line-strong px-3 text-sm text-ink"
					type="button"
					disabled={busy}
					onclick={() => (migrationVersion = releaseState?.version ?? '')}
				>
					{tr('updates.migration')}
				</button>
			{/if}
			{#if releaseState.release_url && releaseState.version}
				<a
					class="min-h-10 content-center px-2 text-sm text-accent underline"
					href={releaseState.release_url}
					target="_blank"
					rel="external noopener noreferrer"
				>
					{tr('updates.viewRelease', { version: releaseState.version })}
				</a>
			{/if}
		</div>
		{#if !releaseState.can_stage}<p class="mt-2 text-sm text-muted">
				{tr('updates.external')}
			</p>{/if}
	{:else if releaseState && !releaseState.configured}
		<p class="mt-3 text-sm text-muted">{tr('updates.unconfigured')}</p>
	{/if}
	{#if migrationAvailable && migrationVersion && !managedResult}
		<form
			class="mt-4 grid max-w-lg gap-3 rounded-lg border border-line p-4"
			onsubmit={migrate}
			aria-labelledby="migration-title"
		>
			<h3 id="migration-title" class="font-semibold">{tr('updates.migration')}</h3>
			<p class="text-sm text-muted">
				{tr('updates.migrationWarning', { version: migrationVersion })}
			</p>
			<label class="grid gap-1 text-sm">
				{tr('updates.migrationPassword')}
				<input
					class="rounded-lg border border-line bg-surface px-3 py-2"
					name="password"
					type="password"
					required
					autocomplete="current-password"
					disabled={busy}
				/>
			</label>
			<label class="grid gap-1 text-sm">
				{tr('updates.migrationTotp')}
				<input
					class="rounded-lg border border-line bg-surface px-3 py-2"
					name="totp_code"
					inputmode="numeric"
					autocomplete="one-time-code"
					disabled={busy}
				/>
			</label>
			<label class="flex items-start gap-2 text-sm">
				<input type="checkbox" required bind:checked={recoveryAcknowledged} disabled={busy} />
				{tr('updates.migrationAck')}
			</label>
			{#if migrationError}<p class="text-sm text-danger" role="alert">
					{tr('updates.migrationAuth')}
				</p>{/if}
			<div class="flex flex-wrap gap-2">
				<button
					type="submit"
					class="min-h-10 rounded-lg bg-accent px-3 text-sm text-accent-ink disabled:opacity-50"
					disabled={busy || !recoveryAcknowledged}
				>
					{tr('updates.migration')}
				</button>
				<button
					type="button"
					class="min-h-10 rounded-lg border border-line px-3 text-sm"
					disabled={busy}
					onclick={closeMigration}
				>
					{tr('updates.migrationCancel')}
				</button>
			</div>
		</form>
	{/if}
	<p class="text-sm text-ink not-empty:mt-2 empty:hidden" role="status">
		{#if phase === 'checking'}{tr('updates.checking')}
		{:else if phase === 'downloading'}{tr('updates.downloading')}
		{:else if phase === 'verified'}{tr('updates.prepared')}
		{:else if phase === 'requesting'}{tr('updates.requesting')}
		{:else if phase === 'queued'}{tr('updates.queued', { version: target })}
		{:else if phase === 'confirming'}{tr('updates.confirming', { version: target })}
		{:else if phase === 'installed'}{tr('updates.installed', { version: target })}
		{:else if phase === 'uncertain'}{tr('updates.uncertain', { version: target })}
		{:else if phase === 'idle' && checked && !releaseState?.version}{tr('updates.none')}
		{/if}
	</p>
	{#if phase === 'error'}<p class="mt-2 text-sm text-danger" role="alert">
			{tr('updates.error')}
		</p>{/if}
	{#if phase === 'requestError'}<p class="mt-2 text-sm text-danger" role="alert">
			{tr('updates.unknownRequest')}
		</p>{/if}
	{#if phase === 'requestError' || phase === 'uncertain'}
		<button
			class="mt-2 min-h-10 rounded-lg border border-line px-3 text-sm text-ink"
			type="button"
			onclick={() => void confirmRestart()}
		>
			{tr('updates.verifyAgain')}
		</button>
	{:else if phase === 'installed'}
		<button
			class="mt-2 min-h-10 rounded-lg border border-line px-3 text-sm text-ink"
			type="button"
			onclick={() => window.location.reload()}
		>
			{tr('updates.reload')}
		</button>
	{/if}
</section>
