// Polls for output that ApexCharts draws asynchronously. The Jasmine timeout ends a wait that never succeeds.
export async function waitFor(condition: () => boolean): Promise<void> {
    while (!condition()) {
        await new Promise((resolve) => setTimeout(resolve, 20));
    }
}
