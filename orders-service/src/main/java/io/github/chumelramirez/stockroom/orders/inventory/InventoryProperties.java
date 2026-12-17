package io.github.chumelramirez.stockroom.orders.inventory;

import java.time.Duration;
import org.springframework.boot.context.properties.ConfigurationProperties;

@ConfigurationProperties("stockroom.inventory")
public record InventoryProperties(String baseUrl, Duration timeout) {}
