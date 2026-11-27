---
UseCase ID : DB-04
Title: Generate Projects with MyBatis-Plus Persistence
Depends On: [GEN-03, DB-02, DB-03, SEC-01, SEC-02]
Status: IN_PROGRESS
---

## Actors

- **Progen user**: someone creating a Spring Boot 4 project through the CLI or Progen Desktop.
- **Maintainer**: someone maintaining Progen's generated-project dependencies, templates, and supported combinations.

## Preconditions

- The user selects MyBatis-Plus as the project's persistence framework.
- The user selects Maven or Gradle, PostgreSQL, MySQL or MariaDB, and Flyway or Liquibase.

## UseCase Details

### Goal

Generate a Spring Boot 4 project using MyBatis-Plus as its only persistence framework, while preserving Progen's existing user, security, database, and frontend behavior.

### Trigger

The user chooses MyBatis-Plus in the CLI or Progen Desktop persistence options and generates the project.

### Main success path

1. The user selects MyBatis-Plus, a build tool, database, migration tool, frontend and optional features.
2. Progen validates the choices and generates the project for the selected combination.
3. The generated `UserService` uses the existing `UserRepository` boundary. A MyBatis-Plus-backed repository adapter implements that boundary using a mapper.
4. The generated project provides the same user registration, login, authentication and user-management behavior as projects using the existing persistence frameworks.
5. MyBatis-Plus pagination is configured for the selected database. Generated page results can be converted to Progen's shared paged-result format.
6. Updates to versioned records use optimistic locking. A stale update is not treated as successful if another update has changed the record since it was read.

### Supported combinations

- Both Maven and Gradle are supported.
- PostgreSQL, MySQL and MariaDB are supported with both Flyway and Liquibase.
- MyBatis-Plus works with every existing frontend: REST API only, Thymeleaf, JTE, Angular and React.
- The frontend's existing authentication mode remains in effect: session login for Thymeleaf and JTE, and JWT for REST APIs, Angular and React.

### Persistence and schema behavior

- MyBatis-Plus is mutually exclusive with Spring Data JPA, Spring JdbcClient and jOOQ in a generated project.
- Generated entities map to the selected database's existing Flyway or Liquibase schema, including primary keys, role, audit timestamps and the `version` column.
- `createdAt` and `updatedAt` are populated by the application. Their values are not accepted from client input.
- The generated `version` column starts at `0` and is used for optimistic locking.
- MyBatis-Plus versions are centrally managed. The Spring Boot 4 starter and pagination parser dependency use the same MyBatis-Plus version.
- Mapper scanning registers only interfaces marked as MyBatis mappers. Mappers extend `BaseMapper<T>` and use parameterized wrappers; they do not embed request-provided SQL fragments.
- `UserService` continues to depend on `UserRepository`, not on a MyBatis mapper. The adapter preserves the repository boundary while implementing its persistence operations with MyBatis-Plus.

### Pagination behavior

- The generated project includes the dependency and configuration needed for MyBatis-Plus pagination, including the dialect for the selected database.
- Page results can be converted to the shared paged-result type and then to response DTOs. Persistence entities and MyBatis-Plus page types are not exposed directly in HTTP responses.
- This use case adds pagination infrastructure only. It does not add a paginated HTTP endpoint.

### Optimistic-lock conflict behavior

- Updates use the version read from the database.
- If another update has changed the record, the stale update is not reported as successful.
- The conflict is not reported as a successful update. It follows the generated project's existing generic error handling: REST returns HTTP 500 and server-rendered pages show the generic 500 error page. No dedicated conflict exception or 409 handler is generated.

### Backward compatibility

- Existing `.progen.json` files that omit the persistence choice continue to generate Spring Data JPA projects.
- Existing desktop templates retain their current persistence choice.

### Failure behavior

- Invalid selections follow the existing project-config validation and config-file sanitization behavior.
- A stale optimistic-lock update follows the conflict behavior above.
- A generated project with a mapper or entity mapping that does not match its selected migration schema fails its generated-project integration verification.

## Business Rules

1. A generated project selects exactly one persistence framework.
2. MyBatis-Plus support covers every build-tool, database, migration-tool and frontend combination listed above.
3. The Spring Boot 4 MyBatis-Plus starter and the pagination parser are pinned through Progen's existing dependency-version convention, with matching versions.
4. Pagination and optimistic-lock plugins are registered in the generated MyBatis-Plus interceptor configuration for the selected project.
5. A stale versioned update is never silently treated as successful and follows the existing generic server-error behavior.
6. Generated HTTP responses expose DTOs and the shared paged-result type, not persistence entities or MyBatis-Plus page objects.
7. `UserService` and controllers do not depend on MyBatis-Plus mapper APIs; only the repository adapter does.

## Acceptance Criteria

1. CLI and Desktop both offer MyBatis-Plus, and equivalent selections generate equivalent persistence behavior.
2. A config file without a persistence choice continues to select Spring Data JPA; existing desktop templates retain their existing selections.
3. Maven and Gradle projects use the Spring Boot 4 MyBatis-Plus starter and include no JPA, JDBC/JdbcClient or jOOQ persistence starter when MyBatis-Plus is selected.
4. The pagination parser dependency matches the managed MyBatis-Plus version, and the generated pagination configuration uses the selected database's dialect.
5. Generated projects support pagination result conversion without adding a new paginated HTTP endpoint or exposing persistence types in HTTP responses.
6. Generated entities and migration scripts agree for PostgreSQL, MySQL and MariaDB, including primary-key strategy, audit timestamps and the initial `version` value.
7. Generated user registration, login, authentication and user-management behavior works for REST API only, Thymeleaf, JTE, Angular and React projects.
8. Two updates based on the same version cannot both be reported as successful. A stale update follows the existing generic error handling and returns HTTP 500; server-rendered pages show the generic 500 error page.
9. Generated-project verification covers Maven and Gradle, all three databases, both migration tools, and all frontend/authentication modes.

## In Scope

- MyBatis-Plus as a selectable persistence framework for Spring Boot 4 projects.
- Maven and Gradle dependencies and centrally managed versions.
- Entity and mapper generation, schema mapping and audit timestamp population.
- Pagination dependency, database dialect configuration and shared result conversion.
- Optimistic-lock plugin and generic server-error behavior for stale updates.
- Compatibility with the existing database, migration, frontend and authentication choices.
- CLI and Desktop configuration, validation, mapping, tests and documentation.

## Out of scope

- Selecting multiple persistence frameworks in one generated project.
- Adding a new paginated HTTP endpoint solely to demonstrate pagination.
- Adding database engines, migration tools, frontends or authentication modes.
- User-defined mapper SQL, mapper XML or runtime-loaded generator plugins.
