import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MatIconRegistry } from '@angular/material/icon';
import { provideRouter } from '@angular/router';
import { AppConfig } from 'app/core/config/app.config';
import { ScrutinyConfigService } from 'app/core/config/scrutiny-config.service';
import { ZFSPoolModel } from 'app/core/models/zfs-pool-model';
import { ZFSPoolDetailsResponseWrapper } from 'app/core/models/zfs-pool-summary-model';
import { BehaviorSubject, of, Subject, throwError } from 'rxjs';
import { ZFSPoolDetailComponent } from './zfs-pool-detail.component';
import { ZFSPoolDetailService } from './zfs-pool-detail.service';

describe('ZFSPoolDetailComponent', () => {
    let fixture: ComponentFixture<ZFSPoolDetailComponent>;
    let config: BehaviorSubject<AppConfig>;
    let poolData: BehaviorSubject<ZFSPoolDetailsResponseWrapper>;
    let setAcknowledged: jasmine.Spy;
    let setMuted: jasmine.Spy;
    let getData: jasmine.Spy;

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
        setMuted = jasmine.createSpy('setMuted').and.returnValue(of({ success: true }));
        getData = jasmine.createSpy('getData').and.returnValue(of({ success: true }));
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
                        getData,
                        setAcknowledged,
                        setMuted,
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

    it('says when a mute cannot be saved, and updates the button when it is', () => {
        config.next({ zfs_pool_modifications_allowed: true });
        poolData.next({ success: true, data: { pool: { ...pool }, metrics_history: [] } });
        fixture.detectChanges();
        const button: HTMLButtonElement = fixture.nativeElement.querySelector('[data-testid="zfs-pool-mute-toggle"]');
        const alert = () => fixture.nativeElement.querySelector('[role="alert"]')?.textContent;
        // the answer arrives after the click has been drawn, as it does over the network
        const click = (): Subject<unknown> => {
            const answer = new Subject<unknown>();
            setMuted.and.returnValue(answer);
            button.click();
            fixture.detectChanges();
            return answer;
        };

        click().error(new Error('offline'));
        fixture.detectChanges();
        expect(alert()).toContain('Could not save the change');
        expect(button.textContent.trim()).toBe('Mute');

        const retry = click();
        expect(alert()).toBeUndefined();
        retry.next({ success: true });
        fixture.detectChanges();
        expect(setMuted).toHaveBeenCalledWith('1', true);
        expect(button.textContent.trim()).toBe('Unmute');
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

    describe('history period', () => {
        const text = () => fixture.nativeElement.textContent;
        const pick = (label: string) => {
            const buttons: HTMLButtonElement[] = Array.from(fixture.nativeElement.querySelectorAll('mat-button-toggle button'));
            buttons.find((b) => b.textContent.trim() === label).click();
            fixture.detectChanges();
        };

        it('loads the chosen period', () => {
            pick('Year');
            expect(getData).toHaveBeenCalledOnceWith('1', 'year');
        });

        it('says when an acknowledgment cannot be saved', () => {
            config.next({ zfs_pool_modifications_allowed: true });
            poolData.next({ success: true, data: { pool: { ...pool, unacknowledged_errors: true }, metrics_history: [] } });
            fixture.detectChanges();
            const acknowledge = (): void => {
                fixture.nativeElement.querySelector('[data-testid="acknowledge-errors"]').click();
                fixture.detectChanges();
            };

            getData.calls.reset();
            setAcknowledged.and.returnValue(throwError(() => new Error('offline')));
            acknowledge();
            expect(text()).toContain('Could not save the change.');
            expect(getData).not.toHaveBeenCalled();

            setAcknowledged.and.returnValue(of({ success: true }));
            acknowledge();
            expect(text()).not.toContain('Could not save the change.');
        });

        it('reloads the period shown when an acknowledgment finishes', () => {
            const saved = new Subject<void>();
            setAcknowledged.and.returnValue(saved);
            fixture.componentInstance.setAcknowledged(true);
            pick('Year');
            getData.calls.reset();

            saved.next();
            expect(getData).toHaveBeenCalledOnceWith('1', 'year');
        });

        it('replaces the chart when a period has no data', () => {
            const sample = { size: 100, allocated: 25, free: 75, capacity_percent: 25, fragmentation: 0, status: 'ONLINE' };
            poolData.next({ success: true, data: { pool, metrics_history: [{ ...sample, date: '2026-08-01T00:00:00Z' }] } });
            fixture.detectChanges();
            expect(fixture.nativeElement.querySelector('apx-chart')).not.toBeNull();

            poolData.next({ success: true, data: { pool, metrics_history: null } });
            fixture.detectChanges();
            expect(fixture.nativeElement.querySelector('apx-chart')).toBeNull();
            expect(text()).toContain('No history for this period.');
        });

        it('drops the request for the previous period', () => {
            const slow = new Subject();
            getData.and.returnValue(slow);
            pick('Year');
            expect(slow.observed).toBeTrue();

            getData.and.returnValue(of({ success: true }));
            pick('Day');
            expect(slow.observed).toBeFalse();
        });

        it('offers a retry when the request fails', () => {
            getData.and.returnValue(throwError(() => new Error('offline')));
            pick('Month');
            expect(text()).toContain('History unavailable for this period.');

            getData.and.returnValue(of({ success: true }));
            fixture.nativeElement.querySelector('[role="alert"] button').click();
            fixture.detectChanges();
            expect(getData).toHaveBeenCalledWith('1', 'month');
            expect(text()).not.toContain('History unavailable');
        });
    });
});
