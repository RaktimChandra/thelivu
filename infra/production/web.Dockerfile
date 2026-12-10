# syntax=docker/dockerfile:1.7
# Clinic portal built for the production API, served by Caddy with HTTPS.
FROM node:22-alpine AS portal
WORKDIR /src
COPY apps/clinic-portal/package.json apps/clinic-portal/package-lock.json ./
RUN npm ci
COPY apps/clinic-portal/ ./
ARG API_BASE
ENV VITE_API_BASE=$API_BASE VITE_NO_DEMO=1
RUN npm run build

FROM caddy:2-alpine
COPY infra/production/Caddyfile /etc/caddy/Caddyfile
COPY --from=portal /src/dist /srv/portal
