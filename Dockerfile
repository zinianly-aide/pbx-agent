FROM golang:1.24 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/pbx-agent ./cmd/pbx-agent
FROM gcr.io/distroless/static-debian12
COPY --from=build /out/pbx-agent /pbx-agent
COPY configs/config.yaml /configs/config.yaml
EXPOSE 2112 8088
ENTRYPOINT ["/pbx-agent","-config","/configs/config.yaml"]
