import { expect, it, vi } from 'vitest';
import { getLibrarySettings, getScanStatus } from './api/client.js';
import { loadLibraryMaintenance } from './library-maintenance.js';

vi.mock('./api/client.js', () => ({ getLibrarySettings: vi.fn(), getScanStatus: vi.fn() }));

it('never asks for admin maintenance information when browsing as Usuario', async () => {
	const signal = new AbortController().signal;
	expect(await loadLibraryMaintenance(false, signal)).toBeNull();
	expect(getLibrarySettings).not.toHaveBeenCalled();
	expect(getScanStatus).not.toHaveBeenCalled();
});

it('preserves usable scan state if independent settings information fails', async () => {
	const signal = new AbortController().signal;
	const scan = { state: 'running' } as Awaited<ReturnType<typeof getScanStatus>>;
	vi.mocked(getLibrarySettings).mockRejectedValueOnce(new Error('Unavailable'));
	vi.mocked(getScanStatus).mockResolvedValueOnce(scan);
	expect(await loadLibraryMaintenance(true, signal)).toEqual({ settings: null, scan });
	expect(getLibrarySettings).toHaveBeenCalledWith(signal);
	expect(getScanStatus).toHaveBeenCalledWith(signal);
});
