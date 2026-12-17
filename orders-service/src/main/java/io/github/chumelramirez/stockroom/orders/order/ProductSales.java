package io.github.chumelramirez.stockroom.orders.order;

/** One row of the "top products" report. */
public record ProductSales(String sku, String name, long unitsSold, long revenueCents) {}
