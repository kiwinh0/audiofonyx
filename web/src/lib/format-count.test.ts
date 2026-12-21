import { describe, expect, it } from 'vitest';
import { formatCount } from './format.js';

describe('formatCount', () => {
	it('uses singular only for one item', () => {
		expect(formatCount(0, 'álbum', 'álbumes')).toBe('0 álbumes');
		expect(formatCount(1, 'álbum', 'álbumes')).toBe('1 álbum');
		expect(formatCount(2, 'álbum', 'álbumes')).toBe('2 álbumes');
		expect(formatCount(1, 'pista', 'pistas')).toBe('1 pista');
	});
});
