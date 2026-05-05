# Stage 1: Build the frontend assets
FROM public.ecr.aws/docker/library/node:18-alpine AS builder

WORKDIR /app

# Copy package.json and install dependencies
COPY package.json ./
RUN npm config set registry https://registry.npmmirror.com && npm install

# Copy the source code
COPY . .

# Build the static files
RUN npm run build

# Stage 2: Serve with Nginx
FROM public.ecr.aws/docker/library/nginx:alpine

# Copy the custom nginx configuration
COPY nginx.conf /etc/nginx/conf.d/default.conf

# Copy the built static files from the builder stage
COPY --from=builder /app/dist /usr/share/nginx/html

# Expose port 80
EXPOSE 80

# Nginx runs in the foreground by default
CMD ["nginx", "-g", "daemon off;"]
