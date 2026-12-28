FROM --platform=$BUILDPLATFORM node:24 AS web-builder
WORKDIR /app
COPY . .
ARG APP_VERSION=0.0.0-dev
ENV CONTAINERISED_BUILD=true
RUN make install-deps-web build-web APP_VERSION="${APP_VERSION}"

FROM --platform=$BUILDPLATFORM golang:1.27 AS server-builder
WORKDIR /app
COPY . .
ARG APP_VERSION=0.0.0-dev
COPY --from=web-builder /app/web/dist web/dist
RUN make build-server@linux APP_VERSION="${APP_VERSION}"

FROM alpine
WORKDIR /app
ARG TARGETOS
ARG TARGETARCH
COPY --from=server-builder /app/out/$TARGETOS-$TARGETARCH/* .
ENV DRPS_CONTAINERISED=true
ENTRYPOINT ["./drps"]
EXPOSE 8040
