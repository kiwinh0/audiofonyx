<script lang="ts">
	import { onMount } from 'svelte';
	import { KeyRound, Plus, Trash2 } from '@lucide/svelte';
	import Modal from './Modal.svelte';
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
</script>

{#each entries ?? [] as entry (entry.id)}
	<li class="ui-row">
		<span class="ui-row__icon"><KeyRound size={18} aria-hidden="true" /></span>
		<span class="ui-text">
			<b dir="auto" title={entry.label}>{entry.label}</b>
			<small>
				{tr('passkeys.addedOn', {
					date: formatLocalDate(entry.created_at, { dateStyle: 'medium' })
				})}{entry.last_used_at
					? ' · ' +
						tr('passkeys.lastUsed', {
							date: formatLocalDate(entry.last_used_at, { dateStyle: 'medium' })
						})
					: ''}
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
<li class="ui-row">
	<span class="ui-row__icon"><Plus size={18} aria-hidden="true" /></span>
	<span class="ui-text">
		<b>{tr('passkeys.otherDevice')}</b>
		<small title={tr('passkeys.description')}>{tr('passkeys.otherHelp')}</small>
	</span>
	<button
		type="button"
		class="ui-button ui-button--small"
		disabled={!entries}
		aria-label={tr('passkeys.add')}
		onclick={() => choose({ type: 'add' })}
	>
		{tr('action.add')}
	</button>
</li>
{#if notice || (error && !action)}
	<li class="message" class:message--bad={error} role={error ? 'alert' : 'status'}>
		{error || (notice && tr(notice))}
	</li>
{/if}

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
	.message {
		padding: 0 1.125rem 0.9rem;
		color: var(--native-mint);
		font-size: 0.8125rem;
	}
	.message--bad {
		color: var(--danger);
	}
</style>
