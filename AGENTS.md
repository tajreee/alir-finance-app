# Repository Guidelines

## Project Purpose & Architecture

This workspace is for building a personal finance tracking application and learning microservice tools and service-to-service communication. Keep services independently understandable and deployable, with clear ownership of their data and responsibilities. Avoid sharing internal code or databases across services; communicate through explicit, versioned API or messaging contracts. The frontend choice is deferred; Vue is a possibility, not a settled requirement.

## Project Structure & Module Organization

`user-service/` is the only directory currently present, and it has no source files or manifest yet. Add each service in its own clearly named directory as the architecture grows, with its implementation, tests, and service-specific configuration together. Keep frontend code in a separate app directory once selected. Document any shared contracts or local infrastructure in dedicated, clearly named locations.

## Planned Technology & Commands

The backend plan uses Go and Java with Spring Boot across services; decide which service uses each language based on its responsibility. No stack, build, test, or development commands are configured yet. Once scaffolding is added, document exact commands for each service and run checks from that service's directory. Choose the frontend framework later; do not assume Vue is final.

## Coding Style & Testing

Follow the established conventions and formatter for each language: use `gofmt` for Go and standard Java formatting agreed by the project. Use descriptive names tied to domain behavior. Add focused unit and integration tests with each service, especially for API contracts, validation, persistence boundaries, and communication failures. Document test commands and required local dependencies; no coverage target is configured yet.

## Decoupling & Communication

Keep services loosely coupled: depend on published contracts rather than another service's implementation or storage. Prefer explicit APIs for synchronous requests and introduce messaging only where asynchronous workflows are useful. Define timeouts, error behavior, and compatibility rules for every cross-service interaction. Avoid creating distributed transactions; make retries safe and operations idempotent where appropriate.

## Security & Configuration

Treat security as a requirement at every service boundary. Validate input, enforce authentication and authorization, use TLS for network traffic, and grant each service only the access it needs. Store secrets outside source control, provide safe example configuration, and document required variables. Avoid logging credentials, tokens, or sensitive financial data. Keep dependencies updated and review service-to-service trust and data exposure when changing contracts.

## Commit & Pull Request Guidelines

No Git history is available to establish a commit convention. Use short, imperative subjects, such as `Add transaction service API`. Pull requests should explain the change and motivation, describe affected services and contract changes, list checks and results, link related issues when relevant, and include screenshots for user-facing changes.
