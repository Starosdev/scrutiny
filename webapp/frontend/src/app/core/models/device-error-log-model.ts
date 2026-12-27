export interface DeviceErrorLogEntryModel {
    number: number;
    description: string;
    /** Null on NVMe, which does not record when an error happened. */
    lifetime_hours: number | null;
    effective_lifetime_hours: number | null;
}

export interface DeviceErrorLogModel {
    device_id: string;
    source: 'ata_extended' | 'ata_summary' | 'nvme';
    count: number;
    /** Unix seconds. */
    observed_at: number;
    /** Unix seconds, null when no rise was seen. */
    last_increase_at: number | null;
    last_increase_by: number;
    entries: DeviceErrorLogEntryModel[];
}

export interface DeviceErrorLogResponseWrapper {
    success: boolean;
    data: {
        /** Null when the drive never reported an error log. */
        error_log: DeviceErrorLogModel | null;
    };
}
