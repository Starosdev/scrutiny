import { DeviceSummaryModel, SmartSummary } from 'app/core/models/device-summary-model';
import { MetricsStatusThreshold } from 'app/core/config/app.config';
import { DriveHealth } from 'app/core/models/device-summary-response-wrapper';
import { DeviceStatusPipe } from 'app/shared/device-status.pipe';

export const healthLabels: Record<DriveHealth, string> = { failed: 'Failed', passed: 'Passed', unknown: 'No data' };

const riskLabels: Partial<Record<SmartSummary['risk_category'], string>> = {
    monitor: 'Monitor',
    plan_replacement: 'Plan Replacement',
    replace_soon: 'Replace Soon',
};

export const counters = [
    ['reallocated', 'Reallocated sectors'],
    ['pending', 'Pending sectors'],
    ['uncorrectable', 'Offline uncorrectable'],
    ['media_errors', 'Media errors'],
    ['grown_defects', 'Grown defects'],
] as const;

export function hasReading(smart?: SmartSummary): boolean {
    return !!smart && Object.values(smart).some((value) => value != null && value !== '');
}

// Use the same two-week freshness boundary as the existing cards.
export function staleReading(date?: string): boolean {
    return Date.parse(date) < Date.now() - 14 * 86400000;
}

export function driveHealth({ device, smart, stale }: DeviceSummaryModel, threshold: MetricsStatusThreshold) {
    const measured = hasReading(smart);
    const health = DeviceStatusPipe.deviceStatusForModelWithThreshold(device, measured, threshold) as DriveHealth;
    const status = device.device_status & (threshold || MetricsStatusThreshold.Both);
    const source = device.has_forced_failure ? 'Forced failure' : ['', 'SMART', 'Scrutiny', 'SMART + Scrutiny'][status];
    const count = counters.find(([key]) => smart?.[key] > 0);
    let evidence = health === 'passed' ? 'Checks passed' : 'Open evidence for reason';
    if (count && !device.has_forced_failure) evidence = count[1] + ' · ' + smart[count[0]];
    if (!measured) {
        evidence = source ? 'Last known failure · No reading' : 'No SMART reading';
        if (device.has_forced_failure) evidence = 'Forced failure · No reading';
    }
    return {
        health,
        evidence,
        risk: riskLabels[smart?.risk_category],
        stale: stale ? 'Not reporting' : staleReading(smart?.collector_date) ? 'Over 2 weeks old' : '',
        source: source || (measured ? device.device_protocol : 'Check collector'),
    };
}
