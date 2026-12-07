# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS build
WORKDIR /src

COPY go/go.mod go/go.sum ./
RUN go mod download

COPY go/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/iam-box .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/iam-box /iam-box
EXPOSE 8080
ENTRYPOINT ["/iam-box"]
CMD ["server"]
