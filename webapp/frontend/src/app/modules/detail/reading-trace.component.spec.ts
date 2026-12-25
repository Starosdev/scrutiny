import { TestBed } from '@angular/core/testing';
import { ReadingTraceComponent } from './reading-trace.component';

describe('SMART reading trace', () => {
    it('preserves zeroes, handles gaps, and steps only between adjacent readings', () => {
        const fixture = TestBed.createComponent(ReadingTraceComponent);
        const set = (values: number[]) => {
            fixture.componentRef.setInput('samples', values.map((value, i) => ({ date: new Date(i * 86400000).toISOString(), value })).reverse());
            fixture.detectChanges();
            return fixture.componentInstance.graph();
        };
        fixture.componentRef.setInput('label', 'Errors');
        expect(set([]).points).toHaveSize(0);
        expect(fixture.nativeElement.textContent).toContain('No readings');
        expect(set([0]).path).toBe('M300 70');
        expect(set([0, 2]).path).toBe('M0 136L600 4');
        fixture.componentRef.setInput('stepped', true);
        const trace = set([0, 2, NaN, 1]);
        expect(trace.path).toBe('M0 136H200V4M600 70');
        expect(trace.points).toHaveSize(3);
        expect(set([0, 12345678901]).max).toBe(12345678901);
        expect(fixture.nativeElement.textContent).toContain('12345678901');
    });
});
