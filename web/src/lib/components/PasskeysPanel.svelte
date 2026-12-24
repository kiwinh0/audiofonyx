<script lang="ts">
	import { onMount } from 'svelte';
	import { Fingerprint, Trash2 } from '@lucide/svelte';
	import Modal from './Modal.svelte';
	import { formatLocalDate, locale, tr } from '#lib/i18n.svelte.js';
	import {
		listPasskeys,
		passkeyProblem,
		registerPasskey,
		removePasskey,
		type PasskeyEntry
	} from '#lib/passkeys.js';
	let {
		totpEnabled,
		available,
		count = $bindable(0)
	}: {
		totpEnabled: boolean;
		/** Passkeys need a secure address and a browser that knows them. */
		available: boolean;
		count?: number;
	} = $props();

	let entries = $state<PasskeyEntry[] | null>(null);
	let action = $state<{ type: 'add' } | { type: 'remove'; entry: PasskeyEntry } | null>(null);
	let label = $state('');
	let password = $state('');
	let code = $state('');
	let busy = $state(false);
	let error = $state('');
	let notice = $state<'passkeys.added' | 'passkeys.removed' | ''>('');

	onMount(() => {
		if (available) void reload();
	});
	async function reload() {
		try {
			entries = await listPasskeys();
			count = entries.length;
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
</script>

<section class="ui-panel" aria-labelledby="passkeys-heading">
	<div class="ui-panel__top">
		<span class="ui-tile"><Fingerprint size={21} aria-hidden="true" /></span>
		{#if entries}
			<span class={['ui-tag', count > 0 && 'ui-tag--ok']}>
				{count > 0 ? new Intl.NumberFormat(locale.language).format(count) : tr('twoFactor.off')}
			</span>
		{/if}
	</div>
	<h3 id="passkeys-heading">{tr('passkeys.title')}</h3>
	<p title={tr('passkeys.description')}>{tr('passkeys.otherHelp')}</p>
	{#if !available}<p>{tr('passkeys.error.origin')}</p>{/if}
	<ul class="ui-list">
		{#each entries ?? [] as entry (entry.id)}
			<li>
				<span class="ui-text">
					<b dir="auto" title={entry.label}>{entry.label}</b>
					<small>
						{entry.last_used_at
							? tr('passkeys.lastUsed', {
									date: formatLocalDate(entry.last_used_at, { dateStyle: 'medium' })
								})
							: tr('passkeys.addedOn', {
									date: formatLocalDate(entry.created_at, { dateStyle: 'medium' })
								})}
					</small>
				</span>
				<button
					type="button"
					class="ui-icon-button ui-icon-button--danger"
					disabled={busy}
					aria-label={tr('passkeys.removeNamed', { label: entry.label })}
					title={tr('passkeys.removeNamed', { label: entry.label })}
					onclick={() => choose({ type: 'remove', entry })}
				>
					<Trash2 size={16} aria-hidden="true" />
				</button>
			</li>
		{/each}
	</ul>
	{#if notice || (error && !action)}
		<p class={error ? 'bad' : 'good'} role={error ? 'alert' : 'status'}>
			{error || (notice && tr(notice))}
		</p>
	{/if}
	{#if available}
		<div class="ui-panel__foot">
			<button
				type="button"
				class="ui-button ui-button--small"
				disabled={!entries}
				onclick={() => choose({ type: 'add' })}
			>
				{tr('passkeys.add')}
			</button>
		</div>
	{/if}
</section>

{#if action}
	<Modal
		size="sm"
		title={action.type === 'add'
			? tr('passkeys.add')
			: tr('passkeys.removeNamed', { label: action.entry.label })}
		description={action.type === 'add'
			? tr('passkeys.description')
			: tr('passkeys.confirmRemove', { label: action.entry.label })}
		onclose={() => {
			if (!busy) choose(null);
		}}
	>
		{#snippet footer()}
			<button type="button" class="ui-button" disabled={busy} onclick={() => choose(null)}>
				{tr('passkeys.cancel')}
			</button>
			<button
				type="submit"
				form="passkey-form"
				class={['ui-button', action?.type === 'remove' ? 'ui-button--danger' : 'ui-button--main']}
				disabled={busy}
			>
				{action?.type === 'add' ? tr('passkeys.save') : tr('passkeys.removeConfirmButton')}
			</button>
		{/snippet}
		<form
			id="passkey-form"
			class="space-y-3"
			onsubmit={(event) => {
				event.preventDefault();
				void confirm();
			}}
		>
			{#if action.type === 'add'}
				<label class="ui-field">
					{tr('passkeys.name')}
					<input
						bind:value={label}
						maxlength={80}
						required
						placeholder={tr('passkeys.nameExample')}
					/>
				</label>
			{/if}
			<label class="ui-field">
				{tr('passkeys.currentPassword')}
				<input bind:value={password} type="password" autocomplete="current-password" required />
			</label>
			{#if totpEnabled}
				<label class="ui-field">
					{tr('auth.code')}
					<input
						bind:value={code}
						inputmode="numeric"
						autocomplete="one-time-code"
						maxlength={6}
						required
					/>
				</label>
			{/if}
			{#if error}<p class="text-sm text-danger" role="alert">{error}</p>{/if}
		</form>
	</Modal>
{/if}

<style>
	p.good {
		color: var(--native-mint);
	}
	p.bad {
		color: var(--danger);
	}
	.ui-list:empty {
		margin: 0;
	}
</style>
