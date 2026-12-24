<script lang="ts">
	import { onMount } from 'svelte';
	import { ArrowUp, FlaskConical, LoaderCircle } from '@lucide/svelte';
	import UpdateDialog from '#lib/components/UpdateDialog.svelte';
	import {
		ApiError,
		getUpdateStatus,
		runReleaseUpdate,
		setUpdateBetas,
		type UpdateStatus
	} from '#lib/api/client.js';
	import { formatLocalDate, tr } from '#lib/i18n.svelte.js';
	import { useInboxSummary } from '#lib/notifications.js';
	import { parseReleaseNotes } from '#lib/release-notes.js';

	const inbox = useInboxSummary();
	let release = $state<UpdateStatus>();
	let checking = $state(false);
	let failure = $state('');
	let savingBetas = $state(false);
	let betasError = $state(false);
	let open = $state(false);
	/** The kind of change the window opens on, or none for its first view. */
	let kind = $state<number>();
	const controller = new AbortController();
	const busy = $derived(checking || savingBetas);
	const notes = $derived(parseReleaseNotes(release?.notes));
	const checkedAt = $derived(
		release?.checked_at
			? formatLocalDate(new Date(release.checked_at), { dateStyle: 'medium', timeStyle: 'short' })
			: ''
	);
	const available = $derived(checking || failure ? '' : (release?.version ?? ''));
	const detail = $derived.by(() => {
		if (checking) return tr('updates.checking');
		if (failure) return failure;
		if (!release) return '';
		if (!release.configured) return tr('updates.unconfigured');
		if (available) return tr('updates.have', { version: release.current });
		if (!release.checked_at) return '';
		return `${tr('updates.upToDate')} · ${tr('updates.lastChecked', { time: checkedAt })}`;
	});

	onMount(() => {
		getUpdateStatus(controller.signal)
			.then((result) => {
				release = result;
				// The page was loaded again while the server was changing.
				open = !!result.can_install && !!result.queued_version;
				if (result.configured && !result.version && !result.checked_at && !open) void check();
			})
			.catch(() => {
				if (!controller.signal.aborted) failure = tr('updates.checkFailed');
			});
		return () => controller.abort();
	});

	async function check() {
		checking = true;
		failure = '';
		try {
			release = await runReleaseUpdate(false, controller.signal);
			inbox.refresh();
		} catch (cause) {
			if (controller.signal.aborted) return;
			failure =
				cause instanceof ApiError &&
				['updates_verification_failed', 'updates_busy'].includes(cause.code)
					? cause.message
					: tr('updates.checkFailed');
		} finally {
			checking = false;
		}
	}

	function show(tab?: number) {
		kind = tab;
		open = true;
	}

	async function changeBetas(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		savingBetas = true;
		betasError = false;
		try {
			// What was found with the other choice is no longer on offer.
			release = await setUpdateBetas(input.checked, controller.signal);
			void check();
		} catch {
			if (controller.signal.aborted) return;
			input.checked = release?.betas ?? false;
			betasError = true;
		} finally {
			savingBetas = false;
		}
	}
</script>

<section class="ui-sheet" aria-label={tr('updates.heading')}>
	<ul>
		<li class="ui-row">
			<span class="ui-row__icon">
				{#if checking}
					<LoaderCircle class="motion-safe:animate-spin" size={18} aria-hidden="true" />
				{:else}
					<ArrowUp size={18} aria-hidden="true" />
				{/if}
			</span>
			<span class="ui-text" aria-live="polite">
				<b>
					{#if available}{tr('updates.ready', { version: available })}
					{:else}<bdi>Audiofonyx {release?.current ?? '…'}</bdi>{/if}
				</b>
				<small class:text-danger={failure && !checking} title={detail}>{detail}</small>
			</span>
			{#if release?.configured}
				<span class="ui-row__actions">
					<a
						class="ui-link history"
						href="https://github.com/kiwinh0/audiofonyx/releases"
						target="_blank"
						rel="external noopener"
					>
						{tr('updates.history')}
					</a>
					<button
						type="button"
						class="ui-button ui-button--small"
						disabled={busy}
						onclick={() => void check()}
					>
						{tr('updates.check')}
					</button>
					{#if available}
						{#if notes.kinds.length > 0}
							<button
								type="button"
								class="ui-button ui-button--small"
								disabled={busy}
								onclick={() => show(0)}
							>
								{tr('updates.noticeText')}
							</button>
						{/if}
						<button
							type="button"
							class="ui-button ui-button--small ui-button--main"
							disabled={busy}
							onclick={() => show()}
						>
							{tr('updates.install')}
						</button>
					{/if}
				</span>
			{/if}
		</li>
		{#if release?.configured}
			<li class="ui-row">
				<span class="ui-row__icon"><FlaskConical size={18} aria-hidden="true" /></span>
				<label class="ui-text" for="beta-channel">
					<b>{tr('updates.betas')}</b>
					<small class:text-danger={betasError} role={betasError ? 'alert' : undefined}>
						{tr(betasError ? 'updates.betasError' : 'updates.betasHelp')}
					</small>
				</label>
				<input
					id="beta-channel"
					type="checkbox"
					role="switch"
					class="ui-switch"
					checked={release.betas}
					disabled={busy}
					onchange={(event) => void changeBetas(event)}
				/>
			</li>
		{/if}
	</ul>
</section>

{#if open && release}
	<UpdateDialog {release} {kind} onclose={() => (open = false)} />
{/if}

<style>
	.history {
		margin-inline-end: 0.5rem;
	}
</style>
