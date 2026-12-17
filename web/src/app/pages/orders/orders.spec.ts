import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { Order } from '../../api/models';
import { OrdersPage } from './orders';

const orders: Order[] = [
  { id: 'a', customerName: 'Ada', lines: [], totalCents: 1000, status: 'PLACED', createdAt: '2026-12-01T10:00:00Z' },
  { id: 'b', customerName: 'Linus', lines: [], totalCents: 500, status: 'CANCELLED', createdAt: '2026-12-01T09:00:00Z' },
];

describe('OrdersPage', () => {
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [OrdersPage],
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    http = TestBed.inject(HttpTestingController);
  });

  async function render() {
    const fixture = TestBed.createComponent(OrdersPage);
    // Run change detection so httpResource sends its request. Awaiting
    // whenStable() here would hang: the pending request keeps the app unstable.
    TestBed.tick();
    http.expectOne('/api/orders').flush(orders);
    http.expectOne('/api/products').flush([]);
    await fixture.whenStable();
    fixture.detectChanges();
    return fixture;
  }

  it('filters orders by status', async () => {
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelectorAll('tbody tr').length).toBe(2);

    fixture.componentInstance['filter'].set('CANCELLED');
    fixture.detectChanges();
    const rows = el.querySelectorAll('tbody tr');
    expect(rows.length).toBe(1);
    expect(rows[0].textContent).toContain('Linus');
  });

  it('only offers cancel on placed orders and refreshes stock after cancelling', async () => {
    const fixture = await render();
    const buttons = (fixture.nativeElement as HTMLElement).querySelectorAll<HTMLButtonElement>('tbody button');
    expect(buttons.length).toBe(1);

    buttons[0].click();
    http.expectOne({ method: 'POST', url: '/api/orders/a/cancel' }).flush({ ...orders[0], status: 'CANCELLED' });
    TestBed.tick();
    http.expectOne('/api/orders').flush([]);
    http.expectOne('/api/products').flush([]);
    http.verify();
  });
});
