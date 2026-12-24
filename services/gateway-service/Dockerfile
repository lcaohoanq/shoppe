# Build stage
FROM maven:3.9.9-eclipse-temurin-17-alpine AS build
WORKDIR /app

COPY pom.xml ./
COPY libs/ ./libs/
COPY services/ ./services/
RUN mvn -B -pl services/gateway-service -am package -DskipTests

# Runtime stage
FROM openjdk:17-slim
WORKDIR /app

# Copy the jar from the build stage
COPY --from=build /app/services/gateway-service/target/gateway-service-*.jar app.jar

# Add wait-for-it script to ensure database is ready
ADD https://raw.githubusercontent.com/vishnubob/wait-for-it/master/wait-for-it.sh /wait-for-it.sh
RUN chmod +x /wait-for-it.sh

EXPOSE 4003
# Wait for MySQL to be ready before starting the application
CMD ["java", "-jar", "app.jar"]
