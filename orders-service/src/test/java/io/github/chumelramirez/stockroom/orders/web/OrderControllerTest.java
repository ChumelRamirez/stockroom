package io.github.chumelramirez.stockroom.orders.web;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyList;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import io.github.chumelramirez.stockroom.orders.inventory.InventoryException;
import io.github.chumelramirez.stockroom.orders.order.OrderReports;
import io.github.chumelramirez.stockroom.orders.order.OrderService;
import java.util.NoSuchElementException;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;

@WebMvcTest(OrderController.class)
class OrderControllerTest {
    @Autowired MockMvc mvc;
    @MockitoBean OrderService service;
    @MockitoBean OrderReports reports;

    @Test
    void rejectsInvalidBody() throws Exception {
        mvc.perform(post("/api/orders").contentType(MediaType.APPLICATION_JSON)
                        .content("{\"customerName\":\"\",\"lines\":[]}"))
                .andExpect(status().isBadRequest());
        mvc.perform(post("/api/orders").contentType(MediaType.APPLICATION_JSON)
                        .content("{\"customerName\":\"Ada\",\"lines\":[{\"productId\":\"p1\",\"quantity\":0}]}"))
                .andExpect(status().isBadRequest());
    }

    @Test
    void passesThroughOutOfStockAsConflict() throws Exception {
        when(service.place(any(), anyList()))
                .thenThrow(new InventoryException("insufficient stock", HttpStatus.CONFLICT));
        mvc.perform(post("/api/orders").contentType(MediaType.APPLICATION_JSON)
                        .content("{\"customerName\":\"Ada\",\"lines\":[{\"productId\":\"p1\",\"quantity\":3}]}"))
                .andExpect(status().isConflict())
                .andExpect(jsonPath("$.detail").value("insufficient stock"));
    }

    @Test
    void mapsInventoryOutageToBadGateway() throws Exception {
        when(service.place(any(), anyList()))
                .thenThrow(new InventoryException("inventory service unavailable", HttpStatus.SERVICE_UNAVAILABLE));
        mvc.perform(post("/api/orders").contentType(MediaType.APPLICATION_JSON)
                        .content("{\"customerName\":\"Ada\",\"lines\":[{\"productId\":\"p1\",\"quantity\":1}]}"))
                .andExpect(status().isBadGateway());
    }

    @Test
    void unknownOrderIs404() throws Exception {
        when(service.get("nope")).thenThrow(new NoSuchElementException("order not found"));
        mvc.perform(get("/api/orders/nope")).andExpect(status().isNotFound());
    }
}
