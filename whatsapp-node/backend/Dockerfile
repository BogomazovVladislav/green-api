FROM node:22-alpine

WORKDIR /app

# Копируем зависимости backend'а
COPY backend/package.json backend/package-lock.json* ./backend/

RUN cd backend && npm install --omit=dev

# Копируем код backend'а и фронтенд
COPY backend ./backend
COPY frontend ./frontend

WORKDIR /app/backend

EXPOSE 3000

CMD ["node", "server.js"]

