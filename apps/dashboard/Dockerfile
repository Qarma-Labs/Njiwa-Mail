FROM node:24-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
# Optional public origin of the documentation site. Empty: the production
# dashboard links to /docs on the same origin (the Compose docs service).
ARG VITE_DOCS_URL=
ENV VITE_DOCS_URL=$VITE_DOCS_URL
RUN npm run build
FROM nginx:alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
