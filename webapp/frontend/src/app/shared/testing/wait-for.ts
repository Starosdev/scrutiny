// ApexCharts renders asynchronously. Stop polling even when the chart never appears.
export function waitFor(condition: () => boolean): Promise<void> {
    const deadline = Date.now() + 4000;
    return new Promise((resolve, reject) => {
        function check(): void {
            try {
                if (condition()) resolve();
                else if (Date.now() >= deadline) reject(new Error('Timed out waiting for chart output'));
                else setTimeout(check, 20);
            } catch (error) {
                reject(error);
            }
        }
        check();
    });
}
