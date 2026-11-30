-- +goose Up
INSERT INTO roles (nombre, descripcion) VALUES
    ('operador', 'Consulta sesiones y usuarios');

INSERT INTO permisos (codigo, descripcion) VALUES
    ('sesiones:leer', 'Ver la sesión actual'),
    ('usuarios:leer', 'Listar y consultar usuarios');

INSERT INTO roles_permisos (rol_id, permiso_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permisos p
WHERE r.nombre = 'operador'
  AND p.codigo IN ('sesiones:leer', 'usuarios:leer');

-- +goose Down
DELETE FROM roles WHERE nombre = 'operador';
DELETE FROM permisos WHERE codigo IN ('sesiones:leer', 'usuarios:leer');