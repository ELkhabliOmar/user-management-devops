FROM node:22-alpine AS build
WORKDIR /app
COPY package*.json ./
# The first local npm install creates the lockfile. Subsequent builds use npm ci.
RUN if [ -f package-lock.json ]; then npm ci --no-audit --no-fund; else npm install --no-audit --no-fund; fi
COPY . .
RUN npm run build

FROM nginx:alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist/users/browser /usr/share/nginx/html
EXPOSE 80
