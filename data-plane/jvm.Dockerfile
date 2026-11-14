# The JVM build of a data-plane app (`./gradlew installDist`), the alternative to the
# GraalVM native image of common.Dockerfile: built by CI to compare the two, and pushed
# to GHCR only.
FROM docker.io/library/eclipse-temurin:25-jre
ARG BINARY
ARG MAIN_CLASS
COPY build/install/${BINARY}/lib /opt/application/lib
# The JVM expands the classpath wildcard itself, so no shell is needed at start.
RUN printf -- '-cp /opt/application/lib/*\n%s\n' "${MAIN_CLASS}" > /opt/application/java.args
ENTRYPOINT ["java", "@/opt/application/java.args"]
