# Build stage
FROM maven:3.9.9-eclipse-temurin-17-alpine AS build
WORKDIR /app

COPY pom.xml ./
COPY libs/ ./libs/
COPY services/ ./services/
RUN mvn -B -pl services/eureka-service -am package -DskipTests

# Runtime stage
FROM openjdk:17-slim
WORKDIR /app

# Copy the jar from the build stage
COPY --from=build /app/services/eureka-service/target/eureka-service-*.jar app.jar

EXPOSE 8761
CMD ["java", "-jar", "app.jar"]