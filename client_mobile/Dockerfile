FROM node:20-alpine

RUN apk add --no-cache bash git libc6-compat python3 make g++

WORKDIR /app

COPY package*.json ./
RUN npm install --no-audit --prefer-offline

COPY . .

CMD ["npx", "expo", "start", "--tunnel"]
