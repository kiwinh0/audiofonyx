export function nextMetricSampleTime(
	sampledAt: string | null | undefined,
	previous: string | null
) {
	if (!sampledAt || sampledAt === previous) return null;
	const at = Date.parse(sampledAt);
	return Number.isFinite(at) ? { id: sampledAt, at } : null;
}
