package io.github.chumelramirez.stockroom.orders.inventory;

import java.util.Map;
import org.springframework.http.HttpStatus;
import org.springframework.http.client.SimpleClientHttpRequestFactory;
import org.springframework.stereotype.Component;
import org.springframework.web.client.RestClient;
import org.springframework.web.client.RestClientException;
import org.springframework.web.client.RestClientResponseException;

/** Talks to the Go inventory service over HTTP. */
@Component
public class InventoryClient {
    private final RestClient http;

    public InventoryClient(RestClient.Builder builder, InventoryProperties props) {
        var factory = new SimpleClientHttpRequestFactory();
        factory.setConnectTimeout(props.timeout());
        factory.setReadTimeout(props.timeout());
        this.http = builder.baseUrl(props.baseUrl()).requestFactory(factory).build();
    }

    public Product get(String productId) {
        return call(() -> http.get().uri("/api/products/{id}", productId).retrieve().body(Product.class));
    }

    public Product reserve(String productId, int quantity) {
        return adjust(productId, "reserve", quantity);
    }

    public Product release(String productId, int quantity) {
        return adjust(productId, "release", quantity);
    }

    private Product adjust(String productId, String action, int quantity) {
        return call(() -> http.post()
                .uri("/api/products/{id}/{action}", productId, action)
                .body(Map.of("quantity", quantity))
                .retrieve()
                .body(Product.class));
    }

    private interface Call {
        Product run();
    }

    private Product call(Call call) {
        try {
            return call.run();
        } catch (RestClientResponseException e) {
            throw new InventoryException(e.getResponseBodyAsString().strip(), e.getStatusCode());
        } catch (RestClientException e) {
            throw new InventoryException("inventory service unavailable", HttpStatus.SERVICE_UNAVAILABLE);
        }
    }
}
