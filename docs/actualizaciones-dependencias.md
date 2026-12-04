# Actualizaciones de dependencias

Versiones que cambiamos respecto de las que fija el DAS, y al final, otras diferencias con el DAS. Ayudantes indicaron en la reunión del 13 de noviembre
que el DAS quedó desactualizado y que hay que subir las versiones.

## Go: 1.26.5 → 1.26.11

- Dónde: `toolchain` en `apps/api/go.mod` y la imagen `golang` de `apps/api/Dockerfile`.
- Motivo: govulncheck encontró 12 vulnerabilidades de la biblioteca estándar que usa el servicio
  (net/http, crypto/tls, crypto/x509, net/textproto y encoding/asn1), corregidas hasta la 1.26.11.
- Imagen: `golang:1.26.11-alpine3.23@sha256:db99415e2625ce0ee03eed09edf7f32ae8c58dc399f28cc602a87fe7238119e4`

## golang.org/x/text: v0.29.0 → v0.41.0

- Dependencia indirecta: la usan pgx y Huma.
- Motivo: corrige GO-2026-6629 y GO-2026-5970.

## golang.org/x/sync: v0.17.0 → v0.22.0

- Dependencia indirecta: la exige `golang.org/x/text` v0.41.0.

## Dependencias de las pruebas e2e (las trae testcontainers-go v0.43.0)

- Motivo: Trivy encontró vulnerabilidades HIGH con corrección disponible. El DAS pide actualizar
  la dependencia en ese caso.
- `golang.org/x/crypto`: v0.51.0 → v0.55.0 (10 CVE en `x/crypto/ssh`).
- `github.com/klauspost/compress`: v1.18.5 → v1.18.7 (1 CVE).
- `github.com/moby/go-archive`: v0.2.0 → v0.3.0 (1 CVE).
- Solo se usan al correr las pruebas: no quedan dentro de la imagen de la API.

## Goose v3.24.1 → v3.30.1

- Trivy detectó 29 hallazgos HIGH o CRITICAL con corrección disponible en la imagen de `migrate`.
- En la prueba con v3.30.1, Con Trivy se reportaron 0 hallazgos con ese filtro y la migración funcionó.

## Vite 8.1.5 → 8.1.6

- Corrige el hallazgo de severidad alta GHSA-587h-7wmj-h5pm detectado por `pnpm audit`.

# Otras diferencias con el DAS

## Imagen de `migrate`: alpine 3.23.7 → distroless `static-debian13:nonroot`

- Dónde: etapa final de `apps/api/Dockerfile.migrate`.
- Motivo: con la base `alpine` el job `imagen` falló por hallazgos HIGH de Trivy en los paquetes
  del sistema. Goose se compila con `CGO_ENABLED=0`, así que no necesita nada de alpine.
- Se usa la misma imagen y digest que el DAS fija para el runtime de api y web:
  `gcr.io/distroless/static-debian13:nonroot@sha256:f7f8f729987ad0fdf6b05eeeae94b26e6a0f613bdf46feea7fc40f7bd72953e6`.
- Efecto: la imagen no tiene shell y corre como `nonroot`. La cadena de conexión llega por
  `GOOSE_DRIVER` y `GOOSE_DBSTRING` (ver `docker-compose.yaml`) en vez de ir en el comando.

## Gitleaks: CLI en Docker en vez de `gitleaks/gitleaks-action`

- Dónde: job `seguridad` de `.github/workflows/ci.yaml`.
- Motivo: `gitleaks-action` exige una licencia en cuentas de organización y el repo pasó a
  `PINGESO-EJECU`.
- Se mantiene la versión del DAS (8.30.1) con la imagen oficial fijada por digest:
  `zricethezav/gitleaks:v8.30.1@sha256:c00b6bd0aeb3071cbcb79009cb16a60dd9e0a7c60e2be9ab65d25e6bc8abbb7f`.

## SHA de `trivy-action` y `pnpm/action-setup`

- Misma versión que el DAS (v0.36.0 y v6.1.0), con otro SHA.
- El DAS anotó el SHA del objeto del tag anotado; `ci.yaml` usa el commit al que apunta ese tag,
  como pide la regla de fijar las acciones por SHA de commit. Verificado con
  `git ls-remote <repo> refs/tags/<tag> 'refs/tags/<tag>^{}'`:

| Acción                              | SHA del tag (DAS)                          | SHA del commit (`ci.yaml`)                 |
| ----------------------------------- | ------------------------------------------ | ------------------------------------------ |
| `aquasecurity/trivy-action` v0.36.0 | `a9c7b0f06e461e9d4b4d1711f154ee024b8d7ab8` | `ed142fd0673e97e23eac54620cfb913e5ce36c25` |
| `pnpm/action-setup` v6.1.0          | `d9184bf108216479bc5a137cc391f4d7b14c870b` | `ea17c68df8912ef543352723c149a84f56e3d413` |

## `github/codeql-action/upload-sarif`

- El DAS no la lista. Sube los SARIF de Trivy a Code Scanning y está fijada como las demás:
  `915412ff23e8b7659517e607487dbeae018f2934` (v4.39.5).

## Excepción de oasdiff para la gestión de usuarios

- Dónde: `contracts/oasdiff-ignore.txt`, usado por el paso "contrato compatible con main".
- Motivo: `/api/usuarios` y `/api/roles` pasaron de anónimos a exigir sesión y permiso. Antes solo
  existían simulados en `dev` y `test`, nunca en producción. El archivo explica cada línea; desde
  que ese contrato está en `main` las líneas ya no se aplican y se pueden borrar.
