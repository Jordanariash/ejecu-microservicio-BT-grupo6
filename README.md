# Base Técnica · Grupo 6

Microservicio central de identidad, autenticación (JWT `EdDSA` + JWKS), roles y permisos para los servicios de Ejecución, construido desde las reglas del DAS.

## Requisitos

Go 1.26.11, Node 22.22.0, pnpm 10.13.1, Docker iniciado y Gitleaks 8.30.1. Las versiones se fijan exactamente; los parches de seguridad respecto al DAS original quedan registrados en los commits de actualización de dependencias.

## Preparación

    pnpm install --frozen-lockfile
    pnpm exec lefthook install
    cd apps/api && go mod download && cd ../..

Copiar `.env.example` a `.env` y reemplazar usuario, contraseña, base y URLs. Los valores de `DATABASE_URL` deben coincidir con `POSTGRES_USER`, `POSTGRES_PASSWORD` y `POSTGRES_DB`. No subir `.env` al repositorio.

    COMPOSE_PROFILES=dev docker compose up -d --build

- **Web:** http://127.0.0.1:5160
- **API:** http://127.0.0.1:5161
- **Documentación OpenAPI (`dev`):** http://127.0.0.1:5161/api/docs
- **Claves públicas JWKS:** http://127.0.0.1:5161/.well-known/jwks.json
- **Mailpit (`dev`):** http://127.0.0.1:8025

Con el perfil `dev`, el servicio `seed` se ejecuta después de `migrate` y carga cuatro cuentas ficticias, una por rol (`admin@`, `operador@`, `auditor@` e `invitado@base-tecnica.test`). Las claves se guardan solo como hash bcrypt y el seed es repetible: `ON CONFLICT DO NOTHING` no duplica cuentas ni reemplaza hashes existentes. La clave de demostración no se versiona; se entrega al equipo por un canal privado.

## Validación

    pnpm verify
    pnpm codegen
    pnpm test:e2e:api

El E2E levanta un contenedor PostgreSQL real mediante Testcontainers (o `TEST_DATABASE_URL`), inicia el binario real compilado con `-cover` y compara el reporte determinista contra `apps/api/e2e/testdata/salud.golden.md`. La cobertura de Go se exporta a `coverage.out` y la del frontend se obtiene desde Vitest (`apps/web/coverage/lcov.info`).

`pnpm codegen` genera `contracts/openapi.yaml` y `apps/web/src/tipos-api.d.ts`; ambos archivos se commitean. El backend sigue la arquitectura estricta `Handler → Service → Store` y repositorios SQL generados por `sqlc` en `apps/api/internal/repository/`. Las sesiones y la gestión de usuarios (`/api/usuarios`, `/api/roles`) trabajan contra PostgreSQL; cada operación de usuarios declara en el contrato el permiso que exige y deja su registro en la tabla `auditoria`. Los endpoints `/healthz` y `/readyz` exponen el estado del proceso y la conectividad con PostgreSQL sin requerir autenticación. Cada petición deja un log JSON con `request_id`, `metodo`, `ruta`, `estado` y `duracion_ms`; el id llega o se devuelve en la cabecera `X-Request-Id`.

La guía para mostrar el Hito 2 (CRUD contra PostgreSQL, casos de fallo, logs y auditoría) está en [`docs/demo-hito-2.md`](docs/demo-hito-2.md).

## Autenticación, JWKS y Contratos Externos

- **Emisión y firma:** Este servicio actúa como proveedor de identidad y emite tokens JWT firmados con `EdDSA` (`Ed25519`) en la cookie `sesion` (`HttpOnly`, `Secure`, `SameSite=Lax`).
- **Distribución de claves:** Los microservicios consumidores validan los tokens apuntando su variable `AUTH_JWKS_URL` a `GET /.well-known/jwks.json`. El detalle del esquema de _claims_ y reglas de validación está documentado en `docs/contrato-jwt-jwks.md`.
- **Contratos externos:** Los contratos OpenAPI publicados por los demás grupos de Ejecución se almacenarán sin modificar en `contracts/externos/<servicio>.yaml` para generar sus clientes tipados con `oapi-codegen` y `openapi-typescript`.

## GitHub y SonarQube

Evidencia de CI y seguridad:

- [Ejecuciones del pipeline](https://github.com/PINGESO-EJECU/ejecu-microservicio-BT-grupo6/actions/workflows/ci.yaml)
- [Hallazgos de Code Scanning (Trivy, SARIF)](https://github.com/PINGESO-EJECU/ejecu-microservicio-BT-grupo6/security/code-scanning)
- [Registro de correcciones de dependencias](docs/actualizaciones-dependencias.md)
- SonarQube: el análisis y el Quality Gate se ejecutan en el job `calidad`; cuando la instancia remota no está disponible, se respalda con un análisis local de la versión demostrada.

La CI ejecuta los jobs obligatorios `calidad`, `seguridad` e `imagen` en cada Pull Request y push a `main`. No se omite SonarQube: el gate de calidad exige cobertura sobre código nuevo (≥ 60%), cero bugs/vulnerabilidades nuevas y revisión de _security hotspots_.

La rama `main` está protegida exigiendo Pull Request, al menos una aprobación de otro integrante del grupo y los tres checks requeridos en verde antes del merge.

## Estado de Hitos

- **Completado (Hito 0 y avances Hito 1):**
  - Estructura base, Dockerfiles multi-stage `nonroot` fijados por digest y pipeline CI (`calidad`, `seguridad`, `imagen`).
  - Migraciones de esquema (`roles`, `permisos`, `roles_permisos`, `usuarios`, `auditoria`) y `seed` idempotente bajo perfil `dev` (`apps/api/db/seed/dev.sql`).
  - Catálogo de roles y permisos base, firma JWT `EdDSA` (`golang-jwt/jwt/v5`) y endpoint público `GET /.well-known/jwks.json`.
- **Pendiente (cierre Hito 1 y Hito 2):**
  - Middleware de logs estructurados JSON (`slog`) por petición y propagación de `X-Request-Id`.
  - Incorporar contratos externos de los demás grupos de Ejecución en `contracts/externos/` y registrar sus permisos.
  - Reemplazar mocks por persistencia real en PostgreSQL (`sqlc`), hash de contraseñas (`golang.org/x/crypto`) y auditoría de cambios.
  - Matriz de autorización probada por rol en `acceso_test.go`.
  - Publicación del paquete de microcomponentes UI, SBOM CycloneDX y firma de imágenes con Cosign.

## Referencias

- **Lineamientos del curso:** DAS — Desarrollo de Microservicios.
- **Análisis de resiliencia:** `docs/modos-de-falla.md`.
