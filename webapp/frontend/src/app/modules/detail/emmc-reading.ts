const reservedBlocks: Record<number, string> = { 1: 'Normal', 2: 'Warning', 3: 'Urgent' };

// An eMMC chip reports its life used in 10% steps, so show the range and not the step number.
export function emmcReading(id: string | number, value: number | null | undefined): string | null {
    if (value == null) return null;
    if (id === 'pre_eol_info') return reservedBlocks[value] ?? String(value);
    if (value > 10) return 'Over 100% used';
    return `${(value - 1) * 10}-${value * 10}% used`;
}
