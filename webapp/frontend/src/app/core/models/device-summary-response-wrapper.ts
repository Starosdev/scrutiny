import { DeviceSummaryModel } from 'app/core/models/device-summary-model';

export type DriveHealth = 'failed' | 'unknown' | 'passed';

export type DriveCounts = Record<DriveHealth, number>;

export interface RegisterHost extends DriveCounts {
    host: string;
    marks?: DriveHealth[];
}

export interface RegisterMetadata extends DriveCounts {
    /** Absent when the server cannot tell, for example with missed ping alerts off. */
    not_reporting?: number;
    hosts: RegisterHost[];
    order: string[];
}

export interface DeviceSummaryPagination {
    register?: RegisterMetadata;
    page: number;
    page_size: number;
    total_items: number;
    unfiltered_host_count?: number;
    total_pages: number;
    attention_count: number;
}

export interface DeviceSummaryPage {
    summary: { [key: string]: DeviceSummaryModel };
    pagination: DeviceSummaryPagination;
}

// maps to webapp/backend/pkg/models/device_summary.go
export interface DeviceSummaryResponseWrapper {
    success: boolean;
    errors: any[];
    data: {
        summary: { [key: string]: DeviceSummaryModel };
        pagination?: DeviceSummaryPagination;
    };
}
