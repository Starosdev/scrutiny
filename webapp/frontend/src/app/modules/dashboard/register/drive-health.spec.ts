import { DeviceSummaryModel } from 'app/core/models/device-summary-model';
import { MetricsStatusThreshold as Threshold } from 'app/core/config/app.config';
import { driveHealth, hasReading, staleReading } from './drive-health';

describe('Drive register status', () => {
    const row = (device_status: number, forced = false) => ({ device: { device_status, has_forced_failure: forced } }) as DeviceSummaryModel;

    it('distinguishes empty readings from measured zeroes', () => {
        expect(hasReading({})).toBeFalse();
        expect(hasReading({ temp: 0 })).toBeTrue();
        expect(driveHealth(row(0), Threshold.Both).health).toBe('unknown');
        expect(driveHealth({ ...row(0), smart: { pending: 0 } }, Threshold.Both).health).toBe('passed');
    });

    it('keeps retained failures and uses the configured threshold and overrides', () => {
        expect(driveHealth(row(2), Threshold.Smart).health).toBe('unknown');
        expect(driveHealth(row(2), Threshold.Scrutiny).health).toBe('failed');
        expect(driveHealth(row(0, true), Threshold.Smart).health).toBe('failed');
        expect(driveHealth({ ...row(3), smart: { media_errors: 11 } }, Threshold.Both).evidence).toBe('Media errors · 11');
    });

    it('directs users to evidence when a failed reading has no summary counter', () => {
        const result = driveHealth({ ...row(2), smart: { temp: 31 } }, Threshold.Both);
        expect(result.source).toBe('Scrutiny');
        expect(result.evidence).toBe('Open evidence for reason');
    });

    it('flags old evidence separately from the health classification', () => {
        expect(staleReading(new Date(Date.now() - 15 * 86400000).toISOString())).toBeTrue();
        expect(staleReading(new Date().toISOString())).toBeFalse();
        expect(staleReading()).toBeFalse();
        const now = Date.now();
        spyOn(Date, 'now').and.returnValue(now);
        const boundary = now - 14 * 86400000;
        expect(staleReading(new Date(boundary).toISOString())).toBeFalse();
        expect(staleReading(new Date(boundary - 1).toISOString())).toBeTrue();
    });

    it('prefers the server not-reporting signal over the age of the reading', () => {
        const read = (days: number) => ({ temp: 30, collector_date: new Date(Date.now() - days * 86400000).toISOString() });
        expect(driveHealth({ ...row(0), smart: read(1), stale: true }, Threshold.Both).stale).toBe('Not reporting');
        expect(driveHealth({ ...row(0), smart: read(15), stale: true }, Threshold.Both).stale).toBe('Not reporting');
        expect(driveHealth({ ...row(0), smart: read(15) }, Threshold.Both).stale).toBe('Over 2 weeks old');
        expect(driveHealth({ ...row(0), smart: read(1), stale: false }, Threshold.Both).stale).toBe('');
    });
});
