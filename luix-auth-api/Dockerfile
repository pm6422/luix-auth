FROM eclipse-temurin:25-jre-alpine AS jar-extractor
WORKDIR /extract
COPY target/*.jar app.jar
# Extract fat JAR into skinny app.jar + lib/ to eliminate nested zip index buffers in native RAM
RUN java -Djarmode=tools -jar app.jar extract --destination /extracted

FROM eclipse-temurin:25-jre-alpine
RUN apk add --no-cache tzdata bash && adduser -D -u 1000 app
WORKDIR /app

# Tune Java 25 on musl libc for low-RSS container execution (jOOQ without Hibernate/JPA)
ENV JAVA_OPTS="-Xms16m -Xmx128m -XX:MaxMetaspaceSize=160m -XX:ReservedCodeCacheSize=24m -XX:MaxDirectMemorySize=16m -XX:+UseSerialGC -XX:MinHeapFreeRatio=10 -XX:MaxHeapFreeRatio=20 -XX:TieredStopAtLevel=1 -XX:+UseCompactObjectHeaders -Xss256k -Dio.netty.allocator.numDirectArenas=1 -Dio.netty.allocator.numHeapArenas=1 -Dio.netty.allocator.maxOrder=3 -XX:+ExitOnOutOfMemoryError"

COPY --from=jar-extractor /extracted/ ./
USER 1000:1000
EXPOSE 3051

# Checks only the application itself, not PostgreSQL
HEALTHCHECK --interval=30s --timeout=5s --start-period=90s --retries=3 \
  CMD wget -q -O /dev/null "http://127.0.0.1:${SERVER_PORT:-3051}/management/health/liveness" || exit 1

# Clear any legacy _JAVA_OPTIONS (e.g., stale G1GC/2g flags) to avoid GC conflicts
ENTRYPOINT ["sh", "-c", "unset _JAVA_OPTIONS; exec java $JAVA_OPTS -jar app.jar"]
