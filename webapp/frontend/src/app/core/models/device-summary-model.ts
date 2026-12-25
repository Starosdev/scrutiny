import { DeviceModel } from 'app/core/models/device-model';
import { SmartTemperatureModel } from 'app/core/models/measurements/smart-temperature-model';
import { FilesystemCapacityModel } from 'app/core/models/filesystem-summary-model';

// maps to webapp/backend/pkg/models/device_summary.go
export interface DeviceSummaryModel {
    device: DeviceModel;
    smart?: SmartSummary;
    temp_history?: SmartTemperatureModel[];
    filesystems?: FilesystemCapacityModel[];
    // Silent longer than its missed ping timeout. Absent while missed ping alerts are off.
    stale?: boolean;
}

export interface SmartSummary {
    reallocated?: number;
    pending?: number;
    uncorrectable?: number;
    media_errors?: number;
    grown_defects?: number;
    collector_date?: string;
    temp?: number;
    power_on_hours?: number;
    // SSD Health Metrics (only present for SSDs)
    // percentage_used: NVMe percentage_used or ATA devstat_7_8 (0-100%, higher = more worn)
    percentage_used?: number;
    // wearout_value: ATA attributes 177, 233, 231, 232 (0-100%, higher = healthier)
    wearout_value?: number;
    // Replacement risk stored at the last upload; breakdown at /api/device/:id/replacement-risk
    risk_score?: number;
    risk_category?: 'healthy' | 'monitor' | 'plan_replacement' | 'replace_soon';
}
