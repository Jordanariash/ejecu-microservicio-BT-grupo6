# Contrato de Autenticación JWT y JWKS

Este documento define el estándar criptográfico y la estructura de _claims_ de los tokens de sesión emitidos por la **Base Técnica (Grupo 6)** conforme al DAS para que los microservicios de dominio puedan validar sesiones de forma autónoma.

## 1. Descubrimiento de claves públicas (JWKS)

- **Endpoint:** `GET /.well-known/jwks.json`
- **Variable de configuración en servicios consumidores:** `AUTH_JWKS_URL` (por ejemplo, `http://backend:8080/.well-known/jwks.json` dentro de Compose o `http://127.0.0.1:5161/.well-known/jwks.json` en local).
- **Autenticación:** Pública (sin cookie ni token requerido).
- **Algoritmo:** `EdDSA` sobre curva `Ed25519` (RFC 8037).
- **Formato:** RFC 7517 (`application/json`).

  {
  "keys": [
  {
  "kty": "OKP",
  "crv": "Ed25519",
  "kid": "identificador-de-clave",
  "use": "sig",
  "alg": "EdDSA",
  "x": "<clave-publica-base64url>"
  }
  ]
  }

## 2. Transporte y Claims del JWT

Al iniciar sesión mediante `POST /api/sesiones`, la Base Técnica entrega el JWT en la cookie `sesion` (`HttpOnly`, `Secure`, `SameSite=Lax`).

### Estructura del Payload

| Claim      | Tipo            | Descripción                                             | Ejemplo                                            |
| :--------- | :-------------- | :------------------------------------------------------ | :------------------------------------------------- |
| `iss`      | `string`        | Emisor del token (siempre `base-tecnica-grupo6`)        | `"base-tecnica-grupo6"`                            |
| `sub`      | `string (uuid)` | Identificador único del usuario autenticado             | `"4472ad91-292f-492b-8bba-99ebb11133b5"`           |
| `correo`   | `string`        | Correo electrónico del usuario                          | `"operador@base-tecnica.test"`                     |
| `rol`      | `string`        | Rol principal asignado                                  | `"operador"`                                       |
| `permisos` | `string[]`      | Lista de códigos `<recurso>:<accion>` autorizados       | `["sesiones:leer", "usuarios:leer", "roles:leer"]` |
| `iat`      | `number`        | Marca de tiempo Unix (segundos) de emisión              | `1795996800`                                       |
| `exp`      | `number`        | Marca de tiempo Unix (segundos) de expiración (8 horas) | `1796025600`                                       |

## 3. Reglas de validación para microservicios externos

1. Configurar `AUTH_JWKS_URL` apuntando a `GET /.well-known/jwks.json` del servicio de identidad y cachear el conjunto de claves (refrescando si llega un `kid` desconocido; en Go usar `github.com/MicahParks/keyfunc/v3`).
2. Verificar la firma `EdDSA` (`Ed25519`) utilizando la clave pública `x` correspondiente al `kid` del encabezado del JWT.
3. Comprobar que `iss == "base-tecnica-grupo6"` y que `exp` sea mayor al instante actual en UTC.
4. Autorizar la operación verificando que el arreglo `permisos` contenga el código `<recurso>:<accion>` requerido por el endpoint.

## 4. Origen de los datos y vigencia de la sesión

- `POST /api/sesiones` valida el correo (sin distinguir mayúsculas) y la clave contra la tabla `usuarios` de PostgreSQL. La clave se compara con su hash bcrypt (costo 12); nunca se guarda ni se registra en claro.
- `rol` y `permisos` se copian al token desde el catálogo `roles` / `roles_permisos` en el momento del inicio de sesión.
- Correo inexistente, clave incorrecta y cuenta con `activo = false` responden igual: `401` con el mismo mensaje.
- bcrypt solo considera los primeros 72 bytes. El contrato admite hasta 128 caracteres en el login, pero una clave de más de 72 bytes siempre responde `401`; el alta de usuarios la rechaza con `422`.
- **Los cambios no alcanzan a un token ya emitido.** Si se desactiva una cuenta o cambian los permisos de su rol, el token vigente conserva los datos anteriores hasta su `exp` (8 horas). `GET /api/sesiones/actual` responde con los datos del token, y los servicios que validan con JWKS ven lo mismo. Revocar tokens queda como mejora posterior.
- La excepción es la gestión de usuarios de este servicio (`/api/usuarios`, `/api/roles`): cada operación revisa su permiso contra el estado actual de la cuenta en PostgreSQL. Una cuenta desactivada recibe `401` y una sin el permiso, `403`, aunque su token siga vigente. El permiso de cada operación está declarado en `contracts/openapi.yaml` (esquema de seguridad `sesion`).
