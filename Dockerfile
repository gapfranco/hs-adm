# Binário estático. O CSS entra no embed, então o Tailwind roda antes do go build.
FROM golang:1.27-bookworm AS build

WORKDIR /src

ARG TAILWIND_VERSION=v4.3.3
RUN curl -fsSL -o /tmp/tailwindcss \
      "https://github.com/tailwindlabs/tailwindcss/releases/download/${TAILWIND_VERSION}/tailwindcss-linux-x64" \
    && chmod +x /tmp/tailwindcss

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN mkdir -p ui/static/css \
    && /tmp/tailwindcss -i ./ui/input.css -o ./ui/static/css/styles.css --minify \
    && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
       go build -trimpath -ldflags="-s -w" -o /out/hs-adm ./cmd/hs-adm

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/hs-adm /hs-adm

ENV HTTP_ADDR=:8080
EXPOSE 8080

ENTRYPOINT ["/hs-adm"]
