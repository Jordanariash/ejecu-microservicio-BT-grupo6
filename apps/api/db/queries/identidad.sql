-- name: BuscarUsuarioParaLogin :one
SELECT u.id, u.correo, u.clave_hash, u.activo, u.rol_id, r.nombre AS rol
FROM usuarios AS u
JOIN roles AS r ON r.id = u.rol_id
WHERE lower(u.correo) = lower(sqlc.arg(correo)::text);

-- name: ListarPermisosDelRol :many
SELECT p.codigo
FROM roles_permisos AS rp
JOIN permisos AS p ON p.id = rp.permiso_id
WHERE rp.rol_id = sqlc.arg(rol_id)
ORDER BY p.codigo;

-- name: ListarUsuarios :many
SELECT u.id, u.correo, u.nombre, r.nombre AS rol, u.activo,
       u.creado_en, u.actualizado_en
FROM usuarios u
INNER JOIN roles r ON u.rol_id = r.id
ORDER BY u.correo;

-- name: BuscarUsuarioPorID :one
SELECT u.id, u.correo, u.nombre, r.nombre AS rol, u.activo,
       u.creado_en, u.actualizado_en
FROM usuarios u
INNER JOIN roles r ON u.rol_id = r.id
WHERE u.id = sqlc.arg(id);

-- name: BuscarRolPorNombre :one
SELECT id
FROM roles
WHERE nombre = sqlc.arg(nombre);

-- name: CrearUsuario :one
INSERT INTO usuarios (correo, nombre, clave_hash, rol_id)
VALUES (
    sqlc.arg(correo),
    sqlc.arg(nombre),
    sqlc.arg(clave_hash),
    sqlc.arg(rol_id)
)
RETURNING id;

-- name: ActualizarUsuario :one
UPDATE usuarios u
SET nombre = COALESCE(sqlc.narg(nombre)::text, u.nombre),
    rol_id = COALESCE(sqlc.narg(rol_id)::uuid, u.rol_id),
    activo = COALESCE(sqlc.narg(activo)::boolean, u.activo),
    actualizado_en = now()
WHERE u.id = sqlc.arg(id)
RETURNING u.id;

-- name: ListarRolesConPermisos :many
SELECT r.id, r.nombre, r.descripcion,
       COALESCE(
           ARRAY_AGG(p.codigo ORDER BY p.codigo) FILTER (WHERE p.codigo IS NOT NULL),
           ARRAY[]::text[]
       )::text[] AS permisos
FROM roles r
LEFT JOIN roles_permisos rp ON r.id = rp.rol_id
LEFT JOIN permisos p ON rp.permiso_id = p.id
GROUP BY r.id, r.nombre, r.descripcion
ORDER BY r.nombre;

-- name: RegistrarAuditoria :exec
INSERT INTO auditoria (usuario_id, accion, recurso, recurso_id, detalle)
VALUES (
    sqlc.narg(usuario_id),
    sqlc.arg(accion),
    sqlc.arg(recurso),
    sqlc.narg(recurso_id),
    sqlc.arg(detalle)
);

-- Permisos actuales de quien pide: un rol cambiado o una cuenta desactivada
-- se aplican de inmediato, aunque su token siga vigente.
-- name: BuscarPermisosVigentes :one
SELECT u.activo,
       COALESCE(
           ARRAY_AGG(p.codigo ORDER BY p.codigo) FILTER (WHERE p.codigo IS NOT NULL),
           ARRAY[]::text[]
       )::text[] AS permisos
FROM usuarios u
LEFT JOIN roles_permisos rp ON rp.rol_id = u.rol_id
LEFT JOIN permisos p ON p.id = rp.permiso_id
WHERE u.id = sqlc.arg(id)
GROUP BY u.id;
