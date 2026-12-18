# ---- 构建阶段 ----
FROM docker.m.daocloud.io/library/node:20-alpine AS builder
WORKDIR /app
ENV NODE_OPTIONS=--max_old_space_size=4096
COPY package.json package-lock.json* ./
RUN npm config set registry https://registry.npmmirror.com && npm ci || npm install
COPY . .
RUN npm run build

# ---- 运行阶段:Nginx ----
# docker.m.daocloud.io 为国内镜像源;alpine 标签自动跟踪最新主线版本
FROM docker.m.daocloud.io/library/nginx:alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/dist /usr/share/nginx/html
EXPOSE 80
