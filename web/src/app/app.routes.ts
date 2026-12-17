import { Routes } from '@angular/router';

// Each page is lazy-loaded, so the initial bundle only holds the shell.
export const routes: Routes = [
  { path: '', pathMatch: 'full', redirectTo: 'dashboard' },
  { path: 'dashboard', title: 'Dashboard · Stockroom', loadComponent: () => import('./pages/dashboard').then((m) => m.DashboardPage) },
  { path: 'products', title: 'Inventory · Stockroom', loadComponent: () => import('./pages/products').then((m) => m.ProductsPage) },
  { path: 'orders', title: 'Orders · Stockroom', loadComponent: () => import('./pages/orders').then((m) => m.OrdersPage) },
  { path: '**', redirectTo: 'dashboard' },
];
