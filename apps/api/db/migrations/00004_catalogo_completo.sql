-- +goose Up
INSERT INTO roles (nombre, descripcion) VALUES
    ('administrador', 'Administración completa de identidad, cuentas, roles y auditoría'),
    ('auditor', 'Acceso de solo lectura para revisión de cuentas, roles y trazabilidad'),
    ('invitado', 'Cuenta autenticada básica sin acceso a administración del núcleo');

INSERT INTO permisos (codigo, descripcion) VALUES
    ('usuarios:crear', 'Registrar usuarios'),
    ('usuarios:editar', 'Modificar nombre, rol y estado de usuarios'),
    ('roles:leer', 'Listar roles y sus permisos'),
    ('auditoria:leer', 'Consultar el registro de auditoría');

INSERT INTO roles_permisos (rol_id, permiso_id)
SELECT r.id, p.id
FROM (VALUES
    ('administrador', 'sesiones:leer'),
    ('administrador', 'usuarios:leer'),
    ('administrador', 'usuarios:crear'),
    ('administrador', 'usuarios:editar'),
    ('administrador', 'roles:leer'),
    ('administrador', 'auditoria:leer'),
    ('operador', 'roles:leer'),
    ('auditor', 'sesiones:leer'),
    ('auditor', 'usuarios:leer'),
    ('auditor', 'roles:leer'),
    ('auditor', 'auditoria:leer'),
    ('invitado', 'sesiones:leer')
) AS v (rol, permiso)
JOIN roles r ON r.nombre = v.rol
JOIN permisos p ON p.codigo = v.permiso;

-- +goose Down
DELETE FROM roles WHERE nombre IN ('administrador', 'auditor', 'invitado');
DELETE FROM permisos
WHERE codigo IN ('usuarios:crear', 'usuarios:editar', 'roles:leer', 'auditoria:leer');
