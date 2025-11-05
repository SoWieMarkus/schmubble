FROM node:24.11.0-alpine AS build
WORKDIR /schmubble
RUN npm cache clean --force
COPY website/ .
COPY nginx.conf .
RUN npm install
RUN npm run build


FROM nginx:alpine AS nginx
COPY --from=build /schmubble/dist/frontend/browser /usr/share/nginx/html
COPY /nginx.conf  /etc/nginx/conf.d/default.conf
EXPOSE 3000
CMD ["nginx", "-g", "daemon off;"]