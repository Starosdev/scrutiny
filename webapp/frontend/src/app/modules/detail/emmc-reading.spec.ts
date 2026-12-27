import { emmcReading } from './emmc-reading';

describe('emmcReading', () => {
    it('shows the life used as a range', () => {
        expect(emmcReading('life_time_a', 1)).toBe('0-10% used');
        expect(emmcReading('life_time_b', 10)).toBe('90-100% used');
        expect(emmcReading('life_time_a', 11)).toBe('Over 100% used');
    });

    it('names the reserved block states', () => {
        expect([1, 2, 3].map((value) => emmcReading('pre_eol_info', value))).toEqual(['Normal', 'Warning', 'Urgent']);
    });

    it('keeps a missing reading missing', () => {
        expect(emmcReading('life_time_a', undefined)).toBeNull();
    });
});
