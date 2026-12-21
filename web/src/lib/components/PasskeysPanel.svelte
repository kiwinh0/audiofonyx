<script lang="ts">
	import { onMount } from 'svelte';
	import { formatLocalDate, tr } from '#lib/i18n.svelte.js';
	import {
		listPasskeys,
		passkeyProblem,
		registerPasskey,
		removePasskey,
		type PasskeyEntry
	} from '#lib/passkeys.js';
	let { totpEnabled }: { totpEnabled: boolean } = $props();

	let entries = $state<PasskeyEntry[] | null>(null);
	let action = $state<{ type: 'add' } | { type: 'remove'; entry: PasskeyEntry } | null>(null);
	let label = $state('');
	let password = $state('');
	let code = $state('');
	let busy = $state(false);
	let error = $state('');
	let notice = $state<'passkeys.added' | 'passkeys.removed' | ''>('');

	onMount(() => {
		void reload();
	});
	async function reload() {
		try {
			entries = await listPasskeys();
		} catch (cause) {
			error = passkeyProblem(cause);
		}
	}

	function choose(next: typeof action) {
		password = '';
		code = '';
		label = '';
		error = '';
		notice = '';
		action = next;
	}

	async function confirm() {
		if (!action || busy) return;
		busy = true;
		error = '';
		try {
			if (action.type === 'add') {
				await registerPasskey(label.trim(), password, code);
				choose(null);
				notice = 'passkeys.added';
			} else {
				await removePasskey(action.entry.id, password, code);
				choose(null);
				notice = 'passkeys.removed';
			}
			await reload();
		} catch (cause) {
			error = passkeyProblem(cause);
		} finally {
			password = '';
			code = '';
			busy = false;
		}
	}

	const inputClass =
		'h-10 w-full min-w-0 rounded-[.58rem] border border-line bg-canvas px-3 text-sm text-ink focus:border-accent focus:outline-none';
	const buttonClass =
		'rounded-[.58rem] border border-line px-3 py-2 text-sm text-ink hover:border-accent/40 disabled:opacity-50';
</script>

<section class="rounded-panel border border-line bg-surface p-3 sm:p-4">
	<h2 class="font-display text-xl font-medium text-ink">{tr('passkeys.title')}</h2>
	<p class="mt-1 text-sm text-muted">
		{tr('passkeys.description')}
	</p>
	{#if entries && entries.length > 0}
		<ul class="mt-3 divide-y divide-line border-y border-line">
			{#each entries as entry (entry.id)}
				<li class="flex items-center justify-between gap-3 py-2">
					<div class="min-w-0">
						<p class="text-sm font-medium break-words text-ink">{entry.label}</p>
						<p class="text-xs text-muted">
							{tr('passkeys.addedOn', {
								date: formatLocalDate(entry.created_at, { dateStyle: 'medium' })
							})}{entry.last_used_at
								? ' · ' +
									tr('passkeys.lastUsed', {
										date: formatLocalDate(entry.last_used_at, { dateStyle: 'medium' })
									})
								: ''}
						</p>
					</div>
					<button
						type="button"
						class={buttonClass}
						disabled={busy}
						aria-label={tr('passkeys.removeNamed', { label: entry.label })}
						onclick={() => choose({ type: 'remove', entry })}
					>
						{tr('passkeys.remove')}
					</button>
				</li>
			{/each}
		</ul>
	{:else if entries}
		<p class="mt-3 text-sm text-muted">{tr('passkeys.empty')}</p>
	{:else if !error}
		<p class="mt-3 text-sm text-muted">{tr('passkeys.loading')}</p>
	{/if}
	{#if action}
		<form
			class="mt-4 max-w-md space-y-3"
			onsubmit={(e) => {
				e.preventDefault();
				void confirm();
			}}
		>
			{#if action.type === 'add'}
				<label class="block text-xs text-muted">
					{tr('passkeys.name')}<input
						class={inputClass}
						bind:value={label}
						maxlength={80}
						required
						placeholder={tr('passkeys.nameExample')}
					/>
				</label>
			{:else}
				<p class="text-sm text-ink">
					{tr('passkeys.confirmRemove', { label: action.entry.label })}
				</p>
			{/if}
			<label class="block text-xs text-muted">
				{tr('passkeys.currentPassword')}<input
					class={inputClass}
					bind:value={password}
					type="password"
					autocomplete="current-password"
					required
				/>
			</label>
			{#if totpEnabled}
				<label class="block text-xs text-muted">
					{tr('auth.code')}<input
						class={inputClass}
						bind:value={code}
						inputmode="numeric"
						autocomplete="one-time-code"
						maxlength={6}
						required
					/>
				</label>
			{/if}
			<div class="flex flex-wrap gap-2">
				<button class={buttonClass} type="submit" disabled={busy}>
					{action.type === 'add' ? tr('passkeys.save') : tr('passkeys.removeConfirmButton')}
				</button>
				<button class={buttonClass} type="button" disabled={busy} onclick={() => choose(null)}>
					{tr('passkeys.cancel')}
				</button>
			</div>
		</form>
	{:else if entries}
		<button class={buttonClass + ' mt-3'} type="button" onclick={() => choose({ type: 'add' })}>
			{tr('passkeys.add')}
		</button>
	{/if}
	{#if error}<p class="mt-2 text-sm text-danger" role="alert">{error}</p>{/if}
	{#if notice}<p class="mt-2 text-sm text-ink" role="status">{tr(notice)}</p>{/if}
</section>
