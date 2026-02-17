FROM node:22-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM nginx:alpine
COPY --from=build /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf

RUN mkdir -p /usr/share/nginx/html/apk \
  && echo "AREA Mobile Client APK - Placeholder" > /usr/share/nginx/html/client.apk

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
