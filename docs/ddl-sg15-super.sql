-- Aplicar uma vez no schema do ERP se tbsg15_painel_aplic ainda não tem sg15super.
-- A manutenção de acessos (/acessos) lê e grava essa coluna: 1 = super usuário, 0 = não.
BEGIN;

ALTER TABLE tbsg15_painel_aplic
    ADD COLUMN IF NOT EXISTS sg15super varchar DEFAULT '1';

COMMIT;
