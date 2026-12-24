import { Component, ChangeDetectionStrategy, computed, input } from '@angular/core';
import { DatePipe } from '@angular/common';

@Component({
    selector: 'reading-trace',
    imports: [DatePipe],
    changeDetection: ChangeDetectionStrategy.OnPush,
    template: `
        @let trace = graph();
        @if (trace.points.length) {
            <figure>
                <figcaption>{{ label() }} · {{ trace.points.length }} measurements</figcaption>
                <div class="chart">
                    <div class="scale">
                        <span>{{ trace.max }}</span>
                        <span>{{ trace.min }}</span>
                    </div>
                    <div class="plot">
                        <svg viewBox="0 0 600 140" preserveAspectRatio="none" aria-hidden="true">
                            <path d="M0 4H600 M0 70H600 M0 136H600" stroke="var(--rg-rule)" />
                            <path [attr.d]="trace.path" fill="none" stroke="currentColor" stroke-width="2" vector-effect="non-scaling-stroke" />
                        </svg>
                        @for (point of trace.points; track $index) {
                            <i [style.left.%]="point.x / 6" [style.top.%]="point.y / 1.4"></i>
                        }
                    </div>
                </div>
                <div class="dates">
                    <small>{{ trace.points[0].date | date: 'short' }}</small>
                    <small>{{ trace.points.at(-1).date | date: 'short' }}</small>
                </div>
                <details>
                    <summary>View readings</summary>
                    @for (point of trace.points; track $index) {
                        <div class="dates">
                            {{ point.date | date: 'medium' }} <code>{{ point.value }}</code>
                        </div>
                    }
                </details>
            </figure>
        } @else {
            <p>No readings available for this period.</p>
        }
    `,
    styles: [
        `
            figure {
                margin: 18px 0;
            }
            figcaption {
                font-weight: 600;
            }
            .chart {
                display: grid;
                grid-template-columns: max-content minmax(0, 1fr);
                gap: 9px;
                margin: 16px 9px 8px 0;
                color: var(--rg-link);
            }
            .scale {
                display: flex;
                flex-direction: column;
                justify-content: space-between;
                text-align: right;
                font-size: 12px;
            }
            .plot {
                position: relative;
                height: 145px;
            }
            svg {
                width: 100%;
                height: 100%;
            }
            i {
                position: absolute;
                width: 6px;
                height: 6px;
                border-radius: 50%;
                background: currentColor;
                transform: translate(-50%, -50%);
            }
            .dates {
                display: flex;
                justify-content: space-between;
                gap: 8px;
                padding-block: 4px;
            }
            summary {
                cursor: pointer;
                padding: 12px 0;
                color: var(--rg-link);
                font-weight: 600;
            }
        `,
    ],
})
export class ReadingTraceComponent {
    readonly samples = input.required<{ date: string; value: number }[]>();
    readonly label = input.required<string>();
    readonly stepped = input(false);
    readonly graph = computed(() => {
        const samples = this.samples().slice(0, 100).reverse();
        const valid = samples.filter((s) => Number.isFinite(s.value) && Number.isFinite(Date.parse(s.date)));
        const values = valid.map((s) => s.value);
        const min = Math.min(...values);
        const max = Math.max(...values);
        const start = Date.parse(valid[0]?.date);
        const span = Date.parse(valid.at(-1)?.date) - start;
        const points = [];
        let path = '';
        let gap = true;
        for (const s of samples) {
            if (!Number.isFinite(s.value) || !Number.isFinite(Date.parse(s.date))) {
                gap = true;
                continue;
            }
            const x = span ? (600 * (Date.parse(s.date) - start)) / span : 300;
            const y = max === min ? 70 : 136 - (132 * (s.value - min)) / (max - min);
            points.push({ ...s, x, y });
            if (!gap && this.stepped()) path += 'H' + x + 'V' + y;
            else path += (gap ? 'M' : 'L') + x + ' ' + y;
            gap = false;
        }
        return { points, path, min, max };
    });
}
