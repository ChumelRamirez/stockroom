# syntax=docker/dockerfile:1
# --- Stage 1: build the static bundle with Node ---
FROM node:22-alpine AS build
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npx ng build --configuration production

# --- Stage 2: serve it with nginx (no Node at runtime) ---
FROM nginxinc/nginx-unprivileged:1.29-alpine
ENV INVENTORY_URL=http://inventory:8081 \
    ORDERS_URL=http://orders:8082
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /src/dist/web/browser /usr/share/nginx/html
EXPOSE 8080
