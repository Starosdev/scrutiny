import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MatIconRegistry } from '@angular/material/icon';
import { provideRouter } from '@angular/router';
import { AppConfig } from 'app/core/config/app.config';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { ZFSPoolModel } from 'app/core/models/zfs-pool-model';
import { ZFSPoolDetailsResponseWrapper } from 'app/core/models/zfs-pool-summary-model';
import { BehaviorSubject, of } from 'rxjs';
import { ZFSPoolDetailComponent } from './zfs-pool-detail.component';
import { ZFSPoolDetailService } from './zfs-pool-detail.service';

describe('ZFSPoolDetailComponent', () => {
    let fixture: ComponentFixture<ZFSPoolDetailComponent>;
    let config: BehaviorSubject<AppConfig>;
    let poolData: BehaviorSubject<ZFSPoolDetailsResponseWrapper>;
    let setAcknowledged: jasmine.Spy;

    const pool = {
        guid: '1',
        name: 'tank',
        host_id: 'atlas',
        label: '',
        archived: false,
        muted: false,
        status: 'ONLINE',
        size: 100,
        allocated: 25,
        free: 75,
        fragmentation: 0,
        capacity_percent: 25,
        usable_used: 0,
        usable_free: 0,
        scrub_state: 'none',
        scrub_scanned_bytes: 0,
        scrub_issued_bytes: 0,
        scrub_total_bytes: 0,
        scrub_errors_count: 0,
        scrub_percent_complete: 0,
        total_read_errors: 0,
        total_write_errors: 0,
        total_checksum_errors: 0,
        created_at: '2026-08-01T00:00:00Z',
        updated_at: '2026-08-01T00:00:00Z',
    } satisfies ZFSPoolModel;

    beforeEach(async () => {
        config = new BehaviorSubject<AppConfig>({ zfs_pool_modifications_allowed: false });
        poolData = new BehaviorSubject<ZFSPoolDetailsResponseWrapper>({ success: true, data: { pool, metrics_history: [] } });
        setAcknowledged = jasmine.createSpy('setAcknowledged').and.returnValue(of({ success: true }));
        const iconRegistry = jasmine.createSpyObj<MatIconRegistry>('MatIconRegistry', ['getNamedSvgIcon']);
        iconRegistry.getNamedSvgIcon.and.returnValue(of(document.createElementNS('http://www.w3.org/2000/svg', 'svg')));

        await TestBed.configureTestingModule({
            imports: [ZFSPoolDetailComponent],
            providers: [
                provideRouter([]),
                { provide: MatIconRegistry, useValue: iconRegistry },
                { provide: ScrutinyConfigService, useValue: { config$: config.asObservable() } },
                {
                    provide: ZFSPoolDetailService,
                    useValue: {
                        data$: poolData.asObservable(),
                        setAcknowledged,
                        setMuted: jasmine.createSpy('setMuted').and.returnValue(of({ success: true })),
                    },
                },
            ],
        }).compileComponents();

        fixture = TestBed.createComponent(ZFSPoolDetailComponent);
        fixture.detectChanges();
    });

    it('hides mute control when server disables modifications', () => {
        expect(fixture.nativeElement.querySelector('[data-testid="zfs-pool-mute-toggle"]')).toBeNull();
    });

    it('shows mute control when server enables modifications', () => {
        config.next({ zfs_pool_modifications_allowed: true });
        fixture.detectChanges();

        expect(fixture.nativeElement.querySelector('[data-testid="zfs-pool-mute-toggle"]')).not.toBeNull();
    });

    it('shows missing inventory instead of historical online status', () => {
        poolData.next({ success: true, data: { pool: { ...pool, presence: 'missing' }, metrics_history: [] } });
        fixture.detectChanges();

        const text = fixture.nativeElement.textContent as string;
        expect(text).toContain('MISSING');
        expect(text).toContain('Missing from last inventory');
    });

    it('offers to acknowledge new errors and to undo an acknowledgment', () => {
        const button = (id: string): HTMLButtonElement => fixture.nativeElement.querySelector(`[data-testid="${id}"]`);
        const show = (changes: Partial<ZFSPoolModel>): void => {
            poolData.next({ success: true, data: { pool: { ...pool, ...changes }, metrics_history: [] } });
            fixture.detectChanges();
        };
        const acknowledged_errors = { at: '2026-12-01T00:00:00Z' };

        show({ unacknowledged_errors: true });
        expect(button('acknowledge-errors')).withContext('modifications disabled').toBeNull();

        config.next({ zfs_pool_modifications_allowed: true });
        fixture.detectChanges();
        button('acknowledge-errors').click();
        expect(setAcknowledged).toHaveBeenCalledWith('1', true);

        show({ acknowledged_errors });
        expect(button('acknowledge-errors')).toBeNull();
        button('undo-acknowledgment').click();
        expect(setAcknowledged).toHaveBeenCalledWith('1', false);

        show({ acknowledged_errors, unacknowledged_errors: true });
        expect(button('acknowledge-errors')).withContext('new errors after an acknowledgment').not.toBeNull();

        show({});
        expect(button('acknowledge-errors')).toBeNull();
        expect(button('undo-acknowledgment')).toBeNull();
    });

    it('fills the card with the capacity history chart', () => {
        const sample = { size: 100, allocated: 25, free: 75, capacity_percent: 25, fragmentation: 0, status: 'ONLINE' };
        poolData.next({
            success: true,
            data: {
                pool,
                metrics_history: [
                    { ...sample, date: '2026-08-01T00:00:00Z' },
                    { ...sample, date: '2026-08-02T00:00:00Z' },
                ],
            },
        });
        fixture.detectChanges();

        const chart: HTMLElement = fixture.nativeElement.querySelector('apx-chart');
        const card = chart.closest('treo-card');
        const padding = parseFloat(getComputedStyle(card).paddingLeft);
        expect(chart.offsetWidth).toBe(card.clientWidth - 2 * padding);
        expect(chart.offsetHeight).toBe(chart.parentElement.clientHeight);
    });
});
