FROM --platform=$BUILDPLATFORM node:24 AS web-builder
WORKDIR /app
COPY . .
ENV CONTAINERISED_BUILD=true
RUN make install-deps-web build-web

FROM --platform=$BUILDPLATFORM golang:1.27 AS server-builder
WORKDIR /app
COPY . .
COPY --from=web-builder /app/web/dist web/dist
RUN make build-server@linux

FROM alpine
WORKDIR /app
ARG TARGETOS
ARG TARGETARCH
COPY --from=server-builder /app/out/$TARGETOS-$TARGETARCH/* .
ENV DRPS_CONTAINERISED=true
ENTRYPOINT ["./drps"]
EXPOSE 8040
