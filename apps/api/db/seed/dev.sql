INSERT INTO usuarios (correo, nombre, clave_hash, activo, rol_id)
SELECT v.correo, v.nombre, v.clave_hash, true, r.id
FROM (VALUES
    ('admin@base-tecnica.test', 'Administradora Demo', '$2a$12$uX0JH6WcGAuBl8m3N0XgdubJE0DTRBG9KACuwD10z861dz/bPAjmq', 'administrador'),
    ('operador@base-tecnica.test', 'Operador Demo', '$2a$12$LsNtq0.7dTW46otd7QQBYu0H4LtXQI0Sjru24JvevtV7ssU00NFba', 'operador'),
    ('auditor@base-tecnica.test', 'Auditora Demo', '$2a$12$/EMyweZkHLcn.bD9vzk/wOPJJB8T76yIsCVM5Q2UormRWlHF0kGA2', 'auditor'),
    ('invitado@base-tecnica.test', 'Invitado Demo', '$2a$12$ve.DI4.QGRMv1Q/qXfSgU.cHSOlU7bhjg4EyV10h71Xil6ZGMEC1K', 'invitado')
) AS v (correo, nombre, clave_hash, rol)
JOIN roles r ON r.nombre = v.rol
ON CONFLICT (LOWER(correo)) DO NOTHING;
