/** Cancels the previous request when a newer one starts, so a slow old answer cannot win. */
export class LatestRequest {
	#controller: AbortController | undefined;

	start(): AbortSignal {
		this.cancel();
		this.#controller = new AbortController();
		return this.#controller.signal;
	}

	cancel() {
		this.#controller?.abort();
	}
}

/** Numbers requests that must all reach the server, and rejects answers older than the one shown. */
export class AnswerOrder {
	#sent = 0;
	#shown = 0;

	send(): number {
		return ++this.#sent;
	}

	accept(turn: number): boolean {
		if (turn < this.#shown) return false;
		this.#shown = turn;
		return true;
	}
}
