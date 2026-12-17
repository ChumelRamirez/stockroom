package io.github.chumelramirez.stockroom.orders.web;

import io.github.chumelramirez.stockroom.orders.order.Order;
import io.github.chumelramirez.stockroom.orders.order.OrderReports;
import io.github.chumelramirez.stockroom.orders.order.OrderService;
import io.github.chumelramirez.stockroom.orders.order.OrderStats;
import io.github.chumelramirez.stockroom.orders.order.OrderStatus;
import jakarta.validation.Valid;
import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotEmpty;
import jakarta.validation.constraints.Size;
import java.net.URI;
import java.util.List;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/orders")
public class OrderController {
    private final OrderService service;
    private final OrderReports reports;

    public OrderController(OrderService service, OrderReports reports) {
        this.service = service;
        this.reports = reports;
    }

    public record LineDto(@NotBlank String productId, @Min(1) @Max(1000) int quantity) {}

    public record PlaceOrderDto(
            @NotBlank @Size(max = 100) String customerName,
            @NotEmpty @Size(max = 50) List<@Valid LineDto> lines) {}

    @PostMapping
    public ResponseEntity<Order> place(@Valid @RequestBody PlaceOrderDto body) {
        var lines = body.lines().stream()
                .map(l -> new OrderService.LineRequest(l.productId(), l.quantity()))
                .toList();
        Order order = service.place(body.customerName(), lines);
        return ResponseEntity.created(URI.create("/api/orders/" + order.id())).body(order);
    }

    @GetMapping
    public List<Order> list(@RequestParam(required = false) OrderStatus status) {
        return service.list(status);
    }

    @GetMapping("/{id}")
    public Order get(@PathVariable String id) {
        return service.get(id);
    }

    @PostMapping("/{id}/cancel")
    public Order cancel(@PathVariable String id) {
        return service.cancel(id);
    }

    @GetMapping("/stats")
    public OrderStats stats(@RequestParam(defaultValue = "5") @Min(1) @Max(50) int top) {
        return reports.stats(top);
    }
}
