package io.github.chumelramirez.stockroom.orders.order;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

import io.github.chumelramirez.stockroom.orders.inventory.InventoryClient;
import io.github.chumelramirez.stockroom.orders.inventory.InventoryException;
import io.github.chumelramirez.stockroom.orders.inventory.Product;
import io.github.chumelramirez.stockroom.orders.order.OrderService.LineRequest;
import java.time.Clock;
import java.time.Instant;
import java.time.ZoneOffset;
import java.util.List;
import java.util.Optional;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.http.HttpStatus;

class OrderServiceTest {
    OrderRepository repo = mock(OrderRepository.class);
    InventoryClient inventory = mock(InventoryClient.class);
    Clock clock = Clock.fixed(Instant.parse("2026-12-01T10:00:00Z"), ZoneOffset.UTC);
    OrderService service = new OrderService(repo, inventory, clock);

    @BeforeEach
    void saveReturnsArgument() {
        when(repo.save(any())).thenAnswer(inv -> inv.getArgument(0));
    }

    @Test
    void placesOrderAndComputesTotal() {
        when(inventory.reserve("p1", 2)).thenReturn(new Product("p1", "KB-1", "Keyboard", 4_999, 8));
        when(inventory.reserve("p2", 1)).thenReturn(new Product("p2", "MS-1", "Mouse", 1_500, 3));

        Order order = service.place("  Ada  ", List.of(new LineRequest("p1", 2), new LineRequest("p2", 1)));

        assertThat(order.customerName()).isEqualTo("Ada");
        assertThat(order.totalCents()).isEqualTo(2 * 4_999 + 1_500);
        assertThat(order.status()).isEqualTo(OrderStatus.PLACED);
        assertThat(order.createdAt()).isEqualTo(clock.instant());
    }

    @Test
    void releasesEarlierLinesWhenALaterLineFails() {
        when(inventory.reserve("p1", 2)).thenReturn(new Product("p1", "KB-1", "Keyboard", 4_999, 8));
        when(inventory.reserve("p2", 5)).thenThrow(new InventoryException("insufficient stock", HttpStatus.CONFLICT));

        assertThatThrownBy(() -> service.place("Ada", List.of(new LineRequest("p1", 2), new LineRequest("p2", 5))))
                .isInstanceOf(InventoryException.class);

        verify(inventory).release("p1", 2);
        verify(repo, never()).save(any());
    }

    @Test
    void cancelReleasesStockOnce() {
        var line = new OrderLine("p1", "KB-1", "Keyboard", 2, 4_999);
        var order = new Order("o1", "Ada", List.of(line), 9_998, OrderStatus.PLACED, clock.instant());
        when(repo.findById("o1")).thenReturn(Optional.of(order));

        Order cancelled = service.cancel("o1");
        assertThat(cancelled.status()).isEqualTo(OrderStatus.CANCELLED);
        verify(inventory).release("p1", 2);

        when(repo.findById("o1")).thenReturn(Optional.of(cancelled));
        service.cancel("o1");
        verify(inventory).release("p1", 2); // still exactly once
    }
}
