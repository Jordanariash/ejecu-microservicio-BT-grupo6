# Contrato de Autenticación JWT y JWKS

Este documento define el estándar criptográfico y la estructura de _claims_ de los tokens de sesión emitidos por la **Base Técnica (Grupo 6)** para que los microservicios de dominio puedan validar sesiones de forma autónoma.

## 1. Descubrimiento de claves públicas (JWKS)

- **Endpoint:** `GET /.well-known/jwks.json`
- **Autenticación:** Pública (sin cookie ni token requerido).
- **Algoritmo:** `ES256` (ECDSA sobre curva NIST P-256 con SHA-256).
- **Formato:** RFC 7517 (`application/json`).

  {
  "keys": [
  {
  "kty": "EC",
  "crv": "P-256",
  "kid": "identificador-de-clave",
  "use": "sig",
  "alg": "ES256",
  "x": "<coordenada-x-base64url>",
  "y": "<coordenada-y-base64url>"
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

1. Obtener y cachear el conjunto de claves desde `GET /.well-known/jwks.json` (refrescando si llega un `kid` desconocido).
2. Verificar la firma `ES256` utilizando la clave pública correspondiente al `kid` del encabezado del JWT.
3. Comprobar que `iss == "base-tecnica-grupo6"` y que `exp` sea mayor al instante actual en UTC.
4. Autorizar la operación verificando que el arreglo `permisos` contenga el código `<recurso>:<accion>` requerido por el endpoint.
