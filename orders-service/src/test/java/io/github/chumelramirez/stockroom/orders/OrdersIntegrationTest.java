package io.github.chumelramirez.stockroom.orders;

import static org.assertj.core.api.Assertions.assertThat;
import static org.mockito.ArgumentMatchers.anyInt;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.when;

import io.github.chumelramirez.stockroom.orders.inventory.InventoryClient;
import io.github.chumelramirez.stockroom.orders.inventory.Product;
import io.github.chumelramirez.stockroom.orders.order.OrderReports;
import io.github.chumelramirez.stockroom.orders.order.OrderRepository;
import io.github.chumelramirez.stockroom.orders.order.OrderService;
import io.github.chumelramirez.stockroom.orders.order.OrderService.LineRequest;
import io.github.chumelramirez.stockroom.orders.order.OrderStatus;
import java.util.List;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.testcontainers.service.connection.ServiceConnection;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.testcontainers.junit.jupiter.Container;
import org.testcontainers.junit.jupiter.Testcontainers;
import org.testcontainers.mongodb.MongoDBContainer;

/**
 * Runs against a real MongoDB in a throwaway Docker container (Testcontainers),
 * so the aggregation pipelines are tested for real. Skipped when Docker is not available.
 */
@SpringBootTest
@Testcontainers(disabledWithoutDocker = true)
class OrdersIntegrationTest {
    @Container
    @ServiceConnection
    static MongoDBContainer mongo = new MongoDBContainer("mongo:8.0");

    @MockitoBean InventoryClient inventory;
    @Autowired OrderService service;
    @Autowired OrderReports reports;
    @Autowired OrderRepository repo;

    @BeforeEach
    void setUp() {
        repo.deleteAll();
        when(inventory.reserve(eq("kb"), anyInt())).thenReturn(new Product("kb", "KB-1", "Keyboard", 5_000, 10));
        when(inventory.reserve(eq("ms"), anyInt())).thenReturn(new Product("ms", "MS-1", "Mouse", 1_000, 10));
    }

    @Test
    void storesOrdersAndFiltersByStatus() {
        var a = service.place("Ada", List.of(new LineRequest("kb", 1)));
        service.place("Linus", List.of(new LineRequest("ms", 2)));
        service.cancel(a.id());

        assertThat(service.list(null)).hasSize(2);
        assertThat(service.list(OrderStatus.CANCELLED)).extracting("customerName").containsExactly("Ada");
    }

    @Test
    void statsAggregateOnlyPlacedOrders() {
        service.place("Ada", List.of(new LineRequest("kb", 2), new LineRequest("ms", 1)));
        service.place("Grace", List.of(new LineRequest("ms", 3)));
        var cancelled = service.place("Linus", List.of(new LineRequest("kb", 5)));
        service.cancel(cancelled.id());

        var stats = reports.stats(5);
        assertThat(stats.placedOrders()).isEqualTo(2);
        assertThat(stats.revenueCents()).isEqualTo(2 * 5_000 + 1_000 + 3 * 1_000);
        assertThat(stats.topProducts()).first().satisfies(top -> {
            assertThat(top.sku()).isEqualTo("KB-1");
            assertThat(top.unitsSold()).isEqualTo(2);
            assertThat(top.revenueCents()).isEqualTo(10_000);
        });
        assertThat(stats.topProducts().get(1).unitsSold()).isEqualTo(4);
    }
}
