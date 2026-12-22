import {
	ApiError,
	getHistory,
	recordQualifiedListen,
	type QualifiedListen
} from '#lib/api/client.js';

const maxEvents = 256;
const maxAge = 7 * 24 * 60 * 60 * 1000;

function eventId(): string | undefined {
	if (typeof globalThis.crypto?.getRandomValues !== 'function') return;
	const bytes = crypto.getRandomValues(new Uint8Array(16));
	bytes[6] = (bytes[6] & 0x0f) | 0x40;
	bytes[8] = (bytes[8] & 0x3f) | 0x80;
	const hex = [...bytes].map((byte) => byte.toString(16).padStart(2, '0')).join('');
	return [
		hex.slice(0, 8),
		hex.slice(8, 12),
		hex.slice(12, 16),
		hex.slice(16, 20),
		hex.slice(20)
	].join('-');
}

type Sample = { media: number; clock: number; rate: number };

export class ListenMeter {
	private playedMs = 0;
	private previous?: Sample;
	private recorded = false;

	breakSegment() {
		this.previous = undefined;
	}

	sample(media: number, clock: number, rate: number, durationMs: number): number | undefined {
		if (
			this.recorded ||
			!Number.isFinite(media) ||
			media < 0 ||
			!Number.isFinite(clock) ||
			!Number.isFinite(rate) ||
			rate <= 0
		)
			return;
		const last = this.previous;
		this.previous = { media, clock, rate };
		if (!last || last.rate !== rate) return;
		const elapsed = clock - last.clock;
		const advanced = (media - last.media) * 1000;
		// Reject jumps independently of seeking events; media can pause while the clock advances.
		if (elapsed <= 0 || advanced <= 0 || advanced > elapsed * rate + 250) return;
		this.playedMs += Math.min(advanced / rate, elapsed);
		const threshold = durationMs > 0 ? Math.min(30_000, Math.ceil(durationMs / 2)) : 30_000;
		if (this.playedMs < threshold) return;
		this.recorded = true;
		return Math.floor(this.playedMs);
	}
}

function valid(
	value: unknown,
	account: string,
	instance: string,
	id: string
): value is QualifiedListen {
	if (!value || typeof value !== 'object') return false;
	const event = value as Partial<QualifiedListen>;
	return (
		event.account_id === account &&
		event.instance_id === instance &&
		event.event_id === id &&
		typeof event.track_id === 'string' &&
		event.track_id.length > 0 &&
		Number.isSafeInteger(event.played_ms) &&
		event.played_ms! > 0 &&
		typeof event.occurred_at === 'string' &&
		Number.isFinite(Date.parse(event.occurred_at))
	);
}

export class ListenOutbox {
	private pending = new Map<string, QualifiedListen>();
	private controller = new AbortController();
	private busy = false;
	private retry?: ReturnType<typeof setTimeout>;
	private delay = 2_000;
	private unsupported = false;
	private capabilityVerified = false;

	constructor(
		readonly account: string,
		readonly instance: string,
		private readonly isCurrent: () => boolean,
		private readonly submit = recordQualifiedListen,
		private readonly storage: () => Storage = () => localStorage,
		private readonly probe = (signal: AbortSignal) => getHistory(1, signal)
	) {}

	private get prefix() {
		return `audiofonyx.listens.v2.${encodeURIComponent(this.instance)}:${encodeURIComponent(this.account)}:`;
	}

	private remove(id: string) {
		this.pending.delete(id);
		try {
			this.storage().removeItem(this.prefix + id);
		} catch {
			/* Memory-only fallback. */
		}
	}

	private load() {
		try {
			const store = this.storage();
			const keys = Array.from({ length: store.length }, (_, i) => store.key(i));
			for (const key of keys) {
				if (!key?.startsWith(this.prefix)) continue;
				const id = key.slice(this.prefix.length);
				try {
					const event: unknown = JSON.parse(store.getItem(key) ?? 'null');
					if (valid(event, this.account, this.instance, id)) this.pending.set(id, event);
					else this.remove(id);
				} catch {
					this.remove(id);
				}
			}
		} catch {
			/* Storage is optional; current-session delivery still works. */
		}
		const ordered = [...this.pending.values()].sort((a, b) =>
			a.occurred_at.localeCompare(b.occurred_at)
		);
		for (const event of ordered) {
			if (Date.now() - Date.parse(event.occurred_at) > maxAge) this.remove(event.event_id);
		}
		for (const event of [...this.pending.values()]
			.sort((a, b) => a.occurred_at.localeCompare(b.occurred_at))
			.slice(0, Math.max(0, this.pending.size - maxEvents))) {
			this.remove(event.event_id);
		}
	}

	add(trackId: string, playedMs: number) {
		if (!this.isCurrent() || this.controller.signal.aborted || this.unsupported) return;
		const id = eventId();
		if (!id) return;
		const event: QualifiedListen = {
			account_id: this.account,
			instance_id: this.instance,
			track_id: trackId,
			event_id: id,
			played_ms: playedMs,
			occurred_at: new Date().toISOString()
		};
		this.pending.set(event.event_id, event);
		try {
			this.storage().setItem(this.prefix + event.event_id, JSON.stringify(event));
		} catch {
			/* Memory-only fallback. */
		}
		if (typeof navigator !== 'undefined' && !navigator.onLine) this.load();
		void this.flush();
	}

	async flush() {
		if (
			this.busy ||
			this.unsupported ||
			!this.isCurrent() ||
			this.controller.signal.aborted ||
			(typeof navigator !== 'undefined' && !navigator.onLine)
		)
			return;
		clearTimeout(this.retry);
		this.busy = true;
		try {
			this.load();
			while (this.pending.size) {
				const event = [...this.pending.values()].sort((a, b) =>
					a.occurred_at.localeCompare(b.occurred_at)
				)[0];
				if (!this.isCurrent() || this.controller.signal.aborted) return;
				try {
					if (!this.capabilityVerified) {
						const capability = await this.probe(this.controller.signal);
						if (!this.isCurrent() || this.controller.signal.aborted) return;
						if (capability.qualified_events !== true) {
							this.unsupported = true;
							return;
						}
						this.capabilityVerified = true;
					}
					await this.submit(event, this.controller.signal);
					this.remove(event.event_id);
					this.delay = 2_000;
				} catch (error) {
					if (!this.isCurrent() || this.controller.signal.aborted) return;
					if (error instanceof ApiError) {
						if (error.status === 401 || error.status === 403 || error.status === 409) return;
						if (error.status === 405 || error.status === 501) {
							this.unsupported = true;
							return;
						}
						if ([400, 404, 410, 422].includes(error.status)) {
							this.remove(event.event_id);
							continue;
						}
					}
					this.retry = setTimeout(() => void this.flush(), this.delay);
					this.delay = Math.min(this.delay * 2, 60_000);
					return;
				}
			}
		} finally {
			this.busy = false;
		}
	}

	close() {
		clearTimeout(this.retry);
		this.controller.abort();
		this.pending.clear();
	}
}
