CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE employee (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    dni VARCHAR(20) NOT NULL UNIQUE,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TABLE hourly_rate (
    employee_id UUID PRIMARY KEY REFERENCES employee(id),
    amount_per_hour NUMERIC(10,2) NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TABLE work_shift (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id UUID NOT NULL REFERENCES employee(id),
    work_date DATE NOT NULL,
    check_in_at TIMESTAMP NOT NULL,
    check_out_at TIMESTAMP,
    allowance NUMERIC(10,2),
    created_at TIMESTAMP NOT NULL DEFAULT now(),

    CONSTRAINT unique_shift_per_day UNIQUE (employee_id, work_date),
    CONSTRAINT check_checkout_after_checkin
        CHECK (check_out_at IS NULL OR check_out_at > check_in_at),
    CONSTRAINT check_allowance_amount
        CHECK (allowance IS NULL OR allowance >= 0)
);

CREATE INDEX IF NOT EXISTS idx_employee_dni_active ON employee (dni) WHERE active = true;

CREATE UNIQUE INDEX IF NOT EXISTS ux_work_shift_emp_date ON work_shift (employee_id, work_date);

CREATE INDEX IF NOT EXISTS idx_hourly_rate_emp_updated ON hourly_rate (employee_id, updated_at DESC);

ALTER TABLE employee
ADD COLUMN has_allowance boolean NOT NULL DEFAULT false;

ALTER TABLE public.work_shift DROP CONSTRAINT check_allowance_amount;
ALTER TABLE public.work_shift DROP COLUMN allowance;