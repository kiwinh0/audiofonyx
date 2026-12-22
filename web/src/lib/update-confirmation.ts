export type UpdateConfirmation = 'installed' | 'uncertain' | 'cancelled';

export function waitForUpdatePoll(ms: number, signal: AbortSignal): Promise<void> {
	return new Promise((resolve) => {
		if (signal.aborted) {
			resolve();
			return;
		}
		const finish = () => {
			clearTimeout(timer);
			signal.removeEventListener('abort', finish);
			resolve();
		};
		const timer = setTimeout(finish, ms);
		signal.addEventListener('abort', finish, { once: true });
	});
}

export async function confirmInstalledUpdate(
	expectedVersion: string,
	read: (signal: AbortSignal) => Promise<{ version: string }>,
	signal: AbortSignal,
	{
		attempts = 20,
		interval = 3_000,
		requestTimeout = 2_500,
		onProbe = () => {},
		onVersion = (_version: string) => {
			void _version;
		}
	} = {}
): Promise<UpdateConfirmation> {
	for (let attempt = 0; attempt < attempts; attempt++) {
		await waitForUpdatePoll(interval, signal);
		if (signal.aborted) return 'cancelled';
		onProbe();
		const probe = new AbortController();
		const abort = () => probe.abort();
		signal.addEventListener('abort', abort, { once: true });
		try {
			const result = await Promise.race([
				read(probe.signal),
				waitForUpdatePoll(requestTimeout, probe.signal).then(() => null)
			]);
			if (signal.aborted) return 'cancelled';
			if (result?.version === expectedVersion) return 'installed';
			if (result?.version) onVersion(result.version);
		} catch {
			// A temporary outage is expected while a managed service restarts.
		} finally {
			probe.abort();
			signal.removeEventListener('abort', abort);
		}
	}
	return signal.aborted ? 'cancelled' : 'uncertain';
}

export function stagedUpdateActions(
	status:
		| {
				can_apply: boolean;
				can_migrate?: boolean;
				version?: string;
				staged_file?: string;
				queued_version?: string;
				apply_readiness?: string;
		  }
		| undefined,
	readiness = status?.apply_readiness
) {
	const staged = !!status?.version && status.staged_file?.startsWith(status.version + '/') === true;
	const available = status?.can_apply === true && staged && !status.queued_version;
	return {
		staged,
		apply: available && (readiness === undefined || readiness === 'same_schema'),
		migrate:
			available &&
			status?.can_migrate === true &&
			(readiness === undefined || readiness === 'schema_migration')
	};
}
