# --- Build stage ---
# Compiles the Vite app into static assets. Needs Node only for this step —
# the final image won't include Node at all.
FROM node:20-alpine AS build

WORKDIR /app

# Copy package files first so this layer is cached separately from source
# changes — `npm ci` only re-runs when package*.json actually changes.
COPY package*.json ./
RUN npm ci

COPY . .

# Vite inlines VITE_-prefixed env vars into the compiled JS bundle at BUILD
# time, not at container start — so this has to be a build ARG, passed via
# `docker build --build-arg` or docker-compose's `args:`, not a runtime ENV.
ARG VITE_API_BASE_URL=http://localhost:8080
ENV VITE_API_BASE_URL=$VITE_API_BASE_URL

RUN npm run build

# --- Serve stage ---
# nginx serves the static output. No Node, no npm, no source code in the
# final image — just the compiled dist/ folder and a tiny web server.
FROM nginx:1.27-alpine

COPY --from=build /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]