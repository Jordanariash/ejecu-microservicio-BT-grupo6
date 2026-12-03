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
