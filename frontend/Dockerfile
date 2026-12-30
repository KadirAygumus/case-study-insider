FROM node:24-alpine AS source
WORKDIR /app
# Copied first so packages are downloaded again only when they change.
COPY package.json package-lock.json ./
RUN npm ci
COPY . .

FROM source AS build
RUN npm run build

FROM nginx:1.31-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
