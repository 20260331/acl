FROM golang:1.26.5-bookworm AS build
ENV GOTOOLCHAIN=local
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/app ./cmd/acl

FROM alpine:3.22
RUN adduser -D app
USER app
COPY --from=build /out/app /usr/local/bin/app
EXPOSE 8080
ENTRYPOINT ["app"]
