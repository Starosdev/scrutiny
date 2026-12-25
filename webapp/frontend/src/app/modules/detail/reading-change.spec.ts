import { SmartModel } from 'app/core/models/measurements/smart-model';
import { readingChange } from './reading-change';

describe('Reading changes', () => {
    const sample = (date: string, value: number) =>
        ({
            date,
            device_protocol: 'ATA',
            device_wwn: 'one',
            attrs: { '5': { attribute_id: 5, raw_value: value, value: 100 } },
        }) as unknown as SmartModel;
    it('keeps real zeroes and compares raw ATA counters rather than normalized values', () => {
        const reports = [sample('2026-12-22', 12), sample('2026-12-21', 4)];
        expect(readingChange(reports, '5', true).change).toBe(8);
        expect(readingChange(reports, '5', false).change).toBe(0);
        reports[1].attrs[5].raw_value = 0;
        expect(readingChange(reports, '5', true).change).toBe(12);
    });
    it('never invents a prior reading or compares incompatible reports', () => {
        const first = sample('2026-12-22', 12);
        const older = sample('2026-12-21', 4);
        for (const prior of [first, { ...older, attrs: {} }, { ...older, device_wwn: 'other' }, { ...older, device_protocol: 'NVMe' }]) {
            expect(readingChange([first, prior], '5', true).change).toBeNull();
        }
        expect(readingChange([first], '5', true).change).toBeNull();
    });
});
