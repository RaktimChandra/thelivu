# syntax=docker/dockerfile:1.7
# Clinic portal built for the production API, served by Caddy with HTTPS.
FROM node:26-alpine AS portal
WORKDIR /src
COPY apps/clinic-portal/package.json apps/clinic-portal/package-lock.json ./
RUN npm ci
COPY apps/clinic-portal/ ./
ARG API_BASE
# Optional line under the sign-in form for one study's own server (empty for the
# service sold to many clinics), e.g. "Research use in the SRM MCH&RC / SCARF study."
ARG SIGNIN_NOTE=""
ENV VITE_API_BASE=$API_BASE VITE_NO_DEMO=1 VITE_SIGNIN_NOTE=$SIGNIN_NOTE
RUN npm run build

FROM caddy:2-alpine
COPY infra/production/Caddyfile /etc/caddy/Caddyfile
COPY --from=portal /src/dist /srv/portal
