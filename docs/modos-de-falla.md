# Modos de falla

## Sesiones simuladas

| Falla                                           | Prevención                                                | Verificación                                       |
| ----------------------------------------------- | --------------------------------------------------------- | -------------------------------------------------- |
| Inicio con credenciales incorrectas             | Se responde `401`.                                        | El E2E envía una clave incorrecta.                 |
| Consulta sin sesión                             | Se responde `401` si falta la cookie o no coincide.       | El E2E consulta antes de iniciar sesión.           |
| La cookie sigue activa al cerrar                | La respuesta expira la cookie con el mismo nombre y ruta. | El E2E consulta después del cierre y espera `401`. |
| El inicio simulado queda expuesto en producción | Las rutas se registran solo en `dev` y `test`.            | La prueba de arranque en `prod` espera `404`.      |

## Esquema de usuarios y roles

| Falla                                    | Prevención                                             | Verificación                                           |
| ---------------------------------------- | ------------------------------------------------------ | ------------------------------------------------------ |
| Dos usuarios con el mismo correo         | Índice único sobre `lower(correo)`.                    | Se insertan `Ana@x.cl` y `ana@x.cl`; la segunda falla. |
| Usuario sin rol o con un rol inexistente | `rol_id` es `NOT NULL` con clave foránea a `roles`.    | Se prueban ambos casos y los dos fallan.               |
| Borrar un rol que tiene usuarios         | `usuarios.rol_id` usa `ON DELETE RESTRICT`.            | Se borra un rol en uso y falla.                        |
| Rol o permiso duplicado                  | `roles.nombre` y `permisos.codigo` son `UNIQUE`.       | Se insertan duplicados y fallan.                       |
| Mismo permiso dos veces en un rol        | Clave primaria `(rol_id, permiso_id)`.                 | Se repite la pareja y falla.                           |
| Permisos huérfanos al borrar un rol      | `roles_permisos` usa `ON DELETE CASCADE`.              | Se borra un rol sin usuarios y no quedan filas.        |
| Clave guardada en texto plano            | Columna `clave_hash`; el servicio guarda solo el hash. | El e2e del alta comprueba que no se guarda la clave.   |
| Migración que no se puede revertir       | Cada migración tiene su sección `Down`.                | Se ejecuta `down` y luego `up` sin errores.            |
