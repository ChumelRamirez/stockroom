package io.github.chumelramirez.stockroom.orders.order;

import java.util.List;

public record OrderStats(long placedOrders, long revenueCents, List<ProductSales> topProducts) {}
