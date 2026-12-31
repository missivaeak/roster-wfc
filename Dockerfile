FROM node:22-bookworm-slim AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build -- --outDir /out/static

FROM golang:1.27.5-bookworm AS backend
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/rostrum .

FROM scratch
WORKDIR /app
COPY --from=backend /out/rostrum ./
COPY --from=frontend /out/static ./static
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app/rostrum"]
