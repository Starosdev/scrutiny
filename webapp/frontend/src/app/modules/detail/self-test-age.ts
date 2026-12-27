import { DeviceSelfTestModel } from 'app/core/models/device-selftest-model';

// Short and long tests by smartctl type value. ATA adds the captive forms, SCSI the foreground ones.
const ataTypes = [1, 2, 129, 130];
const scsiTypes = [1, 2, 5, 6];

/** False for a test that was aborted, interrupted, could not finish, or is still running. */
function completed(test: DeviceSelfTestModel, scsi: boolean): boolean {
    // ATA keeps the result in the high four bits, above the remaining tenths.
    const result = scsi ? test.status_value : test.status_value >> 4;
    return result === 0 || (result >= 4 && result <= 8);
}

/**
 * Power-on hours since the last completed short or long test, or null when that is unknown.
 * Tests are ordered newest first.
 */
export function selfTestAgeHours(tests: DeviceSelfTestModel[], powerOnHours: number | null | undefined, scsi: boolean): number | null {
    const latest = tests.find((test) => (scsi ? scsiTypes : ataTypes).includes(test.type_value) && completed(test, scsi));
    const testedAt = latest?.effective_lifetime_hours;
    // Some drives log 0 hours for every test, so 0 is no evidence of an old one.
    if (!testedAt || !powerOnHours || testedAt > powerOnHours) return null;
    // The 16-bit SCSI counter stops at 65535 hours.
    if (scsi && testedAt >= 65535) return null;
    return powerOnHours - testedAt;
}
