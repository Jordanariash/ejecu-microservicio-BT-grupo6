INSERT INTO usuarios (correo, nombre, clave_hash, activo, rol_id)
SELECT v.correo, v.nombre, v.clave_hash, true, r.id
FROM (VALUES
    ('admin@base-tecnica.test', 'Administradora Demo', '$2a$10$demoHashSoloDesarrolloNoUsarEnProduccion000000000001', 'administrador'),
    ('operador@base-tecnica.test', 'Operador Demo', '$2a$10$demoHashSoloDesarrolloNoUsarEnProduccion000000000002', 'operador'),
    ('auditor@base-tecnica.test', 'Auditora Demo', '$2a$10$demoHashSoloDesarrolloNoUsarEnProduccion000000000003', 'auditor'),
    ('invitado@base-tecnica.test', 'Invitado Demo', '$2a$10$demoHashSoloDesarrolloNoUsarEnProduccion000000000004', 'invitado')
) AS v (correo, nombre, clave_hash, rol)
JOIN roles r ON r.nombre = v.rol
ON CONFLICT (LOWER(correo)) DO NOTHING;
