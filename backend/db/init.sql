-- db/init.sql
--
-- Esquema y seed idempotente para GymApp (FEAT-001, Bloque 1).
-- Idempotente por diseño (NFR-02 / AC-07): CREATE ... IF NOT EXISTS para el
-- esquema, INSERT ... ON CONFLICT (id) DO NOTHING con UUIDs fijos para el
-- seed. Ejecutarlo N veces deja exactamente los mismos registros.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS clientes (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre         VARCHAR(120) NOT NULL,
    email          VARCHAR(160) NOT NULL UNIQUE,
    telefono       VARCHAR(30) NOT NULL,
    codigo_acceso  CHAR(6) NOT NULL UNIQUE,
    estado         VARCHAR(20) NOT NULL DEFAULT 'activo'
                       CHECK (estado IN ('activo', 'inactivo', 'moroso')),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS pagos (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cliente_id         UUID NOT NULL REFERENCES clientes(id),
    plan_id            INTEGER NOT NULL, -- sin FK a planes(id) todavía: se agrega en el futuro
                                          -- ticket de pagos admin (RF-15 a RF-17, ver
                                          -- prd-FEAT-008.md "Out of Scope")
    monto              NUMERIC(10, 2) NOT NULL CHECK (monto > 0),
    fecha_pago         DATE NOT NULL,
    metodo_pago        VARCHAR(20) NOT NULL
                           CHECK (metodo_pago IN ('efectivo', 'tarjeta', 'transferencia')),
    fecha_vencimiento  DATE NOT NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_pagos_cliente_fecha ON pagos (cliente_id, fecha_pago DESC);

CREATE TABLE IF NOT EXISTS planes (
    id             SERIAL PRIMARY KEY,
    nombre         VARCHAR(80) NOT NULL,
    precio         NUMERIC(10, 2) NOT NULL CHECK (precio > 0),
    duracion_dias  INTEGER NOT NULL CHECK (duracion_dias > 0),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Seed de planes con ids fijos 1/2 (FEAT-010): debe insertarse ANTES del
-- seed de `pagos` de más abajo, que referencia plan_id 1/2 y ahora está
-- respaldado por la FK fk_pagos_plan agregada al final de este archivo. El
-- setval es necesario porque planes.id es SERIAL: insertar ids explícitos
-- (1, 2) no avanza la secuencia interna, y sin este ajuste el próximo
-- INSERT sin id explícito (p. ej. desde POST /api/v1/planes, FEAT-008)
-- intentaría reusar el id 1 y fallaría contra el PRIMARY KEY.
INSERT INTO planes (id, nombre, precio, duracion_dias)
VALUES
    (1, 'Mensual', 5000.00, 30),
    (2, 'Trimestral', 12000.00, 90)
ON CONFLICT (id) DO NOTHING;

SELECT setval(pg_get_serial_sequence('planes', 'id'), GREATEST((SELECT MAX(id) FROM planes), 1));

-- Seed: UUIDs fijos + ON CONFLICT (id) DO NOTHING → idempotente (AC-07).
--
-- Socio A (AAA111): 2 pagos.
-- Socio B (BBB222): 5 pagos con fecha_pago distintas y espaciadas, para
--                    poder verificar el orden descendente y la paginación.
-- Socio C (CCC333): 0 pagos (historial vacío).

INSERT INTO clientes (id, nombre, email, telefono, codigo_acceso, estado)
VALUES
    ('11111111-1111-1111-1111-111111111111', 'Socio A', 'socio.a@example.com', '+54-11-0000-0001', 'AAA111', 'activo'),
    ('22222222-2222-2222-2222-222222222222', 'Socio B', 'socio.b@example.com', '+54-11-0000-0002', 'BBB222', 'activo'),
    ('33333333-3333-3333-3333-333333333333', 'Socio C', 'socio.c@example.com', '+54-11-0000-0003', 'CCC333', 'activo')
ON CONFLICT (id) DO NOTHING;

-- Socio A: 2 pagos.
INSERT INTO pagos (id, cliente_id, plan_id, monto, fecha_pago, metodo_pago, fecha_vencimiento)
VALUES
    ('a1a1a1a1-0001-0001-0001-a1a1a1a1a1a1', '11111111-1111-1111-1111-111111111111', 1, 5000.00, '2026-06-01', 'efectivo', '2026-07-01'),
    ('a1a1a1a1-0002-0002-0002-a1a1a1a1a1a1', '11111111-1111-1111-1111-111111111111', 1, 5000.00, '2026-07-01', 'tarjeta', '2026-08-01')
ON CONFLICT (id) DO NOTHING;

-- Socio B: 5 pagos con fechas distintas y espaciadas (para orden y paginación).
INSERT INTO pagos (id, cliente_id, plan_id, monto, fecha_pago, metodo_pago, fecha_vencimiento)
VALUES
    ('b2b2b2b2-0001-0001-0001-b2b2b2b2b2b2', '22222222-2222-2222-2222-222222222222', 2, 4000.00, '2026-02-01', 'efectivo', '2026-03-01'),
    ('b2b2b2b2-0002-0002-0002-b2b2b2b2b2b2', '22222222-2222-2222-2222-222222222222', 2, 4000.00, '2026-03-01', 'tarjeta', '2026-04-01'),
    ('b2b2b2b2-0003-0003-0003-b2b2b2b2b2b2', '22222222-2222-2222-2222-222222222222', 2, 4000.00, '2026-04-01', 'transferencia', '2026-05-01'),
    ('b2b2b2b2-0004-0004-0004-b2b2b2b2b2b2', '22222222-2222-2222-2222-222222222222', 2, 4000.00, '2026-05-01', 'efectivo', '2026-06-01'),
    ('b2b2b2b2-0005-0005-0005-b2b2b2b2b2b2', '22222222-2222-2222-2222-222222222222', 2, 4000.00, '2026-06-01', 'tarjeta', '2026-07-01')
ON CONFLICT (id) DO NOTHING;

-- Socio C: sin pagos (historial vacío deliberado).

-- FK pagos.plan_id -> planes.id (FEAT-010, FR-06): cierra la deuda de
-- integridad referencial diferida en FEAT-008. Va al final del archivo
-- porque valida las filas ya insertadas de `pagos` contra `planes`, que para
-- entonces ya tiene las filas 1/2 sembradas arriba. Postgres no soporta
-- ADD CONSTRAINT IF NOT EXISTS; este bloque DO $$ con pg_constraint es el
-- único guard idempotente real.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'fk_pagos_plan'
    ) THEN
        ALTER TABLE pagos
            ADD CONSTRAINT fk_pagos_plan
            FOREIGN KEY (plan_id) REFERENCES planes(id)
            ON DELETE RESTRICT;
    END IF;
END $$;
