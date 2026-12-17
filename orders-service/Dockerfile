# syntax=docker/dockerfile:1
# --- Stage 1: build the jar with a full JDK ---
FROM eclipse-temurin:21-jdk AS build
WORKDIR /src
# Gradle wrapper and build files first, so the dependency download layer is cached.
COPY gradlew settings.gradle.kts build.gradle.kts ./
COPY gradle gradle
RUN ./gradlew --no-daemon dependencies > /dev/null
COPY src src
RUN ./gradlew --no-daemon bootJar -x test \
 && java -Djarmode=tools -jar build/libs/orders-service-*.jar extract --layers --launcher --destination /out

# --- Stage 2: run on a JRE only, one layer per kind of content ---
# Dependencies change rarely and application classes often, so splitting
# them lets Docker reuse the big dependency layer on every rebuild.
FROM eclipse-temurin:21-jre
RUN useradd --system --uid 10001 app
WORKDIR /app
COPY --from=build /out/dependencies/ ./
COPY --from=build /out/spring-boot-loader/ ./
COPY --from=build /out/snapshot-dependencies/ ./
COPY --from=build /out/application/ ./
USER 10001
EXPOSE 8082
# Size the heap from the container's memory limit instead of the host's RAM.
ENV JAVA_TOOL_OPTIONS="-XX:MaxRAMPercentage=75"
ENTRYPOINT ["java", "org.springframework.boot.loader.launch.JarLauncher"]
