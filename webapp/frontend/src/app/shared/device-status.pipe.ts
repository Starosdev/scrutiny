import { Pipe, PipeTransform } from '@angular/core';
import { MetricsStatusThreshold } from '../core/config/app.config';
import { DeviceModel } from '../core/models/device-model';

const DEVICE_STATUS_NAMES: { [key: number]: string } = {
    0: 'passed',
    1: 'failed',
    2: 'failed',
    3: 'failed',
};

const DEVICE_STATUS_NAMES_WITH_REASON: { [key: number]: string } = {
    0: 'passed',
    1: 'failed: smart',
    2: 'failed: scrutiny',
    3: 'failed: both',
};

@Pipe({ name: 'deviceStatus' })
export class DeviceStatusPipe implements PipeTransform {
    static deviceStatusForModelWithThreshold(
        deviceModel: DeviceModel,
        hasSmartResults: boolean = true,
        threshold: MetricsStatusThreshold = MetricsStatusThreshold.Both,
        includeReason: boolean = false
    ): string {
        if (deviceModel.has_forced_failure) {
            return includeReason ? 'failed: override' : 'failed';
        }
        const status = deviceModel.device_status & (threshold || MetricsStatusThreshold.Both);
        if (!hasSmartResults && !status) return 'unknown';
        return (includeReason ? DEVICE_STATUS_NAMES_WITH_REASON : DEVICE_STATUS_NAMES)[status];
    }

    transform(deviceModel: DeviceModel, hasSmartResults: boolean = true, threshold: MetricsStatusThreshold = MetricsStatusThreshold.Both, includeReason: boolean = false): string {
        return DeviceStatusPipe.deviceStatusForModelWithThreshold(deviceModel, hasSmartResults, threshold, includeReason);
    }
}
