import { TestBed } from '@angular/core/testing';
import { ReadingTraceComponent } from './reading-trace.component';

describe('ReadingTraceComponent', () => {
    it('keeps large axis values inside a phone-width chart', () => {
        const fixture = TestBed.createComponent(ReadingTraceComponent);
        const host: HTMLElement = fixture.nativeElement;
        host.style.cssText = 'display:block;width:328px';
        fixture.componentRef.setInput('label', 'Command Timeout');
        fixture.componentRef.setInput('samples', [
            { date: '2026-12-23T00:00:00Z', value: 12885295223 },
            { date: '2026-12-22T00:00:00Z', value: 12885295100 },
        ]);
        fixture.detectChanges();

        const box = host.getBoundingClientRect();
        const labels = Array.from(host.querySelectorAll('.plot span'));
        expect(labels.map((label) => label.textContent)).toEqual(['12885295223', '12885295100']);
        for (const label of labels) {
            expect(label.getBoundingClientRect().left).toBeGreaterThanOrEqual(box.left);
        }
    });
});
