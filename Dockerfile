FROM golang:1.27.5-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go test ./... && go vet ./... && CGO_ENABLED=0 go build -trimpath -o /pantauharta .

FROM scratch
COPY --from=build /pantauharta /pantauharta
ENV APP_ENV=local APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=4173 SEO_INDEXABLE=false OTEL_SDK_DISABLED=true
USER 65532:65532
EXPOSE 4173
ENTRYPOINT ["/pantauharta"]
