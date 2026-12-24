FROM maven:3.10.3-eclipse-temurin-25 AS build
WORKDIR /src
COPY pom.xml ./
COPY src ./src
# The tests need a database, so dev.ps1 runs them instead.
RUN --mount=type=cache,target=/root/.m2 mvn -B -q package -DskipTests

# Only the Java runtime, without the compiler.
FROM eclipse-temurin:25-jre
COPY --from=build /src/target/report-service.jar /report-service.jar
USER nobody
EXPOSE 8004
# Java's own memory limit, as a share of the container's limit. The rest is for
# threads and Java itself.
ENTRYPOINT ["java", "-XX:MaxRAMPercentage=60", "-jar", "/report-service.jar"]
