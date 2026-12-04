# Demo del Hito 2

Guía para mostrar la gestión de usuarios contra PostgreSQL, los casos de fallo de autenticación y
autorización, los logs por petición y la auditoría. Todo pasa por el frontend (`127.0.0.1:5160`),
que reenvía `/api` al backend, igual que el navegador.

La clave de las cuentas del seed está en `.env.demo` (`SEED_CLAVE_DEMO`), que no se versiona y se
comparte por fuera del repo. No se muestra en pantalla: los comandos la leen de ese archivo.

## 1. Levantar el stack

```bash
cp .env.example .env   # una vez: completar POSTGRES_PASSWORD y, si se quiere, JWT_PRIVATE_KEY
docker compose --profile dev up -d --build
docker compose ps -a   # migrate y seed terminan con Exited (0)
```

Variables para los comandos siguientes:

```bash
B=http://127.0.0.1:5160
CLAVE=$(grep '^SEED_CLAVE_DEMO=' .env.demo | cut -d= -f2-)
entrar() { curl -s -c "$1.txt" -H 'Content-Type: application/json' -w ' → %{http_code}\n' \
  -d "$(printf '{"correo":"%s@base-tecnica.test","clave":"%s"}' "$1" "$CLAVE")" "$B/api/sesiones"; }
```

## 2. Autenticación y casos de fallo

```bash
curl -s -o /dev/null -w 'sin sesión → %{http_code}\n' "$B/api/usuarios"                   # 401
curl -s -o /dev/null -w 'clave incorrecta → %{http_code}\n' -H 'Content-Type: application/json' \
  -d '{"correo":"admin@base-tecnica.test","clave":"incorrecta"}' "$B/api/sesiones"          # 401
entrar admin                                                                                # 200, rol y permisos
entrar operador
```

## 3. CRUD contra PostgreSQL con permisos

```bash
curl -s -b admin.txt "$B/api/roles"                                                         # catálogo real
curl -s -b admin.txt "$B/api/usuarios"                                                      # cuentas del seed

curl -s -b admin.txt -H 'Content-Type: application/json' -w ' → %{http_code}\n' \
  -d '{"correo":"Ana.Demo@base-tecnica.test","nombre":"Ana Demo","clave":"clave-de-ana","rol":"operador"}' \
  "$B/api/usuarios"                                                                         # 201, correo en minúsculas
ID=$(curl -s -b admin.txt "$B/api/usuarios" | grep -o '"id":"[^"]*","correo":"ana.demo[^"]*' | cut -d'"' -f4)

curl -s -b admin.txt -H 'Content-Type: application/json' -o /dev/null -w 'duplicado → %{http_code}\n' \
  -d '{"correo":"ANA.DEMO@base-tecnica.test","nombre":"Otra","clave":"clave-de-ana","rol":"operador"}' \
  "$B/api/usuarios"                                                                         # 409
curl -s -b operador.txt -H 'Content-Type: application/json' -o /dev/null -w 'operador crea → %{http_code}\n' \
  -d '{"correo":"otro@base-tecnica.test","nombre":"Otro","clave":"clave-de-otro","rol":"operador"}' \
  "$B/api/usuarios"                                                                         # 403
curl -s -b admin.txt -X PATCH -H 'Content-Type: application/json' -d '{"nombre":"Ana Renombrada"}' \
  "$B/api/usuarios/$ID"                                                                     # 200
curl -s -b admin.txt -X PATCH -H 'Content-Type: application/json' -d '{"activo":false}' \
  "$B/api/usuarios/$ID"                                                                     # 200, conserva nombre y rol
```

Una cuenta desactivada no puede iniciar sesión, y si ya tenía sesión, su siguiente petición recibe
`401`. Nadie puede desactivarse ni quitarse el rol a sí mismo (`422`).

## 4. Logs por petición

```bash
curl -s -o /dev/null -H 'X-Request-Id: demo-hito-2' -b admin.txt "$B/api/usuarios"
docker compose logs --no-log-prefix backend | grep demo-hito-2
```

Cada línea es JSON con `servicio`, `version`, `request_id`, `metodo`, `ruta` (el patrón, sin ids),
`estado` y `duracion_ms`. Sin claves, tokens, cookies ni cuerpos.

## 5. Auditoría

```bash
set -a; . ./.env; set +a
docker compose exec postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
  "SELECT u.correo AS quien, a.accion, a.detalle, a.creado_en FROM auditoria a
   LEFT JOIN usuarios u ON u.id = a.usuario_id ORDER BY a.creado_en"
```

## 6. Pruebas y umbrales

- E2E con el binario real y PostgreSQL en Testcontainers: `pnpm test:e2e:api`. El reporte
  determinista queda en `apps/api/e2e/testdata/salud.golden.md` y la matriz de acceso por rol en
  `apps/api/e2e/acceso_test.go`.
- Trivy y SonarQube corren en cada PR y en `main` (jobs `seguridad`, `imagen` y `calidad`). Enlaces
  en el README.

## 7. Limpiar

```bash
rm -f admin.txt operador.txt; unset CLAVE
docker compose --profile dev down        # agregar -v para borrar también la base
```
