# Base Técnica · Grupo 6

Microservicio central de identidad, autenticación (JWT `EdDSA` + JWKS), roles y permisos para los servicios de Ejecución, construido desde las reglas del DAS[cite: 1].


## Requisitos

Go 1.26.11, Node 22.22.0, pnpm 10.13.1, Docker iniciado y Gitleaks 8.30.1[cite: 1]. Las versiones se fijan exactamente; los parches de seguridad respecto al DAS original quedan registrados en los commits de actualización de dependencias[cite: 1].

## Preparación

    pnpm install --frozen-lockfile
    pnpm exec lefthook install
    cd apps/api && go mod download && cd ../..

Copiar `.env.example` a `.env` y reemplazar usuario, contraseña, base y URLs[cite: 1]. Los valores de `DATABASE_URL` deben coincidir con `POSTGRES_USER`, `POSTGRES_PASSWORD` y `POSTGRES_DB`[cite: 1]. No subir `.env` al repositorio[cite: 1].

    COMPOSE_PROFILES=dev docker compose up -d --build

- **Web:** http://127.0.0.1:5160
- **API:** http://127.0.0.1:5161
- **Documentación OpenAPI (`dev`):** http://127.0.0.1:5161/api/docs[cite: 1]
- **Claves públicas JWKS:** http://127.0.0.1:5161/.well-known/jwks.json
- **Mailpit (`dev`):** http://127.0.0.1:8025[cite: 1]

## Validación

    pnpm verify
    pnpm codegen
    pnpm test:e2e:api

El E2E levanta un contenedor PostgreSQL real mediante Testcontainers (o `TEST_DATABASE_URL`), inicia el binario real compilado con `-cover` y compara el reporte determinista contra `apps/api/e2e/testdata/salud.golden.md`[cite: 1]. La cobertura de Go se exporta a `coverage.out` y la del frontend se obtiene desde Vitest (`apps/web/coverage/lcov.info`)[cite: 1].

`pnpm codegen` genera `contracts/openapi.yaml` y `apps/web/src/tipos-api.d.ts`; ambos archivos se commitean[cite: 1]. El backend sigue la arquitectura estricta `Handler → Service → Store`[cite: 1] con repositorios SQL generados por `sqlc` en `apps/api/internal/repository/`. Los endpoints `/healthz` y `/readyz` exponen el estado del proceso y la conectividad con PostgreSQL sin requerir autenticación[cite: 1].

## Autenticación, JWKS y Contratos Externos

- **Emisión y firma:** Este servicio actúa como proveedor de identidad y emite tokens JWT firmados con `EdDSA` (`Ed25519`) en la cookie `sesion` (`HttpOnly`, `Secure`, `SameSite=Lax`)[cite: 1].
- **Distribución de claves:** Los microservicios consumidores validan los tokens apuntando su variable `AUTH_JWKS_URL` a `GET /.well-known/jwks.json`[cite: 1]. El detalle del esquema de _claims_ y reglas de validación está documentado en `docs/contrato-jwt-jwks.md`.
- **Contratos externos:** Los contratos OpenAPI publicados por los demás grupos de Ejecución se almacenan sin modificar en `contracts/externos/<servicio>.yaml` para generar sus clientes tipados con `oapi-codegen` y `openapi-typescript`[cite: 1].

## GitHub y SonarQube

La CI ejecuta los jobs obligatorios `calidad`, `seguridad` e `imagen` en cada Pull Request y push a `main`[cite: 1]. No se omite SonarQube: el gate de calidad exige cobertura sobre código nuevo (≥ 60%), cero bugs/vulnerabilidades nuevas y revisión de _security hotspots_[cite: 1].

La rama `main` está protegida exigiendo Pull Request, al menos una aprobación de otro integrante del grupo y los tres checks requeridos en verde antes del merge[cite: 1].

## Estado de Hitos

- **Completado (Hito 0 y avances Hito 1):**
  - Estructura base, Dockerfiles multi-stage `nonroot` fijados por digest y pipeline CI (`calidad`, `seguridad`, `imagen`)[cite: 1].
  - Migraciones de esquema (`roles`, `permisos`, `roles_permisos`, `usuarios`, `auditoria`) y `seed` idempotente bajo perfil `dev` (`apps/api/db/seed/dev.sql`)[cite: 1].
  - Catálogo de roles y permisos base, firma JWT `EdDSA` (`golang-jwt/jwt/v5`) y endpoint público `GET /.well-known/jwks.json`[cite: 1].
- **Pendiente (cierre Hito 1 y Hito 2):**
  - Middleware de logs estructurados JSON (`slog`) por petición y propagación de `X-Request-Id`[cite: 1].
  - Incorporar contratos externos de los demás grupos de Ejecución en `contracts/externos/` y registrar sus permisos.
  - Reemplazar mocks por persistencia real en PostgreSQL (`sqlc`), hash de contraseñas (`golang.org/x/crypto`) y auditoría de cambios[cite: 1].
  - Matriz de autorización probada por rol en `acceso_test.go`[cite: 1].
  - Publicación del paquete de microcomponentes UI, SBOM CycloneDX y firma de imágenes con Cosign[cite: 1].

## Referencias

- **Lineamientos del curso:** DAS — Desarrollo de Microservicios[cite: 1].
- **Análisis de resiliencia:** `docs/modos-de-falla.md`[cite: 1].
