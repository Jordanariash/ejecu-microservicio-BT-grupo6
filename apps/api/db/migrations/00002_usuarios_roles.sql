-- +goose Up
CREATE TABLE roles (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre text NOT NULL UNIQUE,
    descripcion text NOT NULL DEFAULT ''
);

CREATE TABLE permisos (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    codigo text NOT NULL UNIQUE,
    descripcion text NOT NULL DEFAULT ''
);

CREATE TABLE roles_permisos (
    rol_id uuid NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permiso_id uuid NOT NULL REFERENCES permisos (id) ON DELETE CASCADE,
    PRIMARY KEY (rol_id, permiso_id)
);

CREATE TABLE usuarios (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    correo text NOT NULL,
    nombre text NOT NULL,
    clave_hash text NOT NULL,
    activo boolean NOT NULL DEFAULT true,
    rol_id uuid NOT NULL REFERENCES roles (id) ON DELETE RESTRICT,
    creado_en timestamptz NOT NULL DEFAULT NOW(),
    actualizado_en timestamptz NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX usuarios_correo_unico ON usuarios (LOWER(correo));

CREATE TABLE auditoria (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario_id uuid REFERENCES usuarios (id) ON DELETE SET NULL,
    accion text NOT NULL,
    recurso text NOT NULL,
    recurso_id text,
    detalle jsonb NOT NULL DEFAULT '{}'::jsonb,
    creado_en timestamptz NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS auditoria;
DROP TABLE IF EXISTS usuarios;
DROP TABLE IF EXISTS roles_permisos;
DROP TABLE IF EXISTS permisos;
DROP TABLE IF EXISTS roles;