FROM gcr.io/distroless/base-debian13:latest
ARG BINARY
COPY build/native/nativeCompile/${BINARY} /opt/application
CMD ["/opt/application"]
