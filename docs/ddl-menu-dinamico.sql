-- Aplicar uma vez no schema do ERP antes de publicar o HS-Acesso.
BEGIN;

ALTER TABLE tbsg14_perfil
    ADD COLUMN sg14id_sol integer,
    ADD CONSTRAINT fk_tbsg14_solucao FOREIGN KEY (sg14id_sol)
        REFERENCES tbsg20_solucao (sg20id_sol);

ALTER TABLE tbsg02_aplicacao
    ADD COLUMN sg02id_perfil bigint,
    ADD COLUMN sg02rota_web text,
    ADD CONSTRAINT fk_tbsg02_perfil FOREIGN KEY (sg02id_perfil)
        REFERENCES tbsg14_perfil (sg14id_reg);

CREATE INDEX idx_tbsg14_id_sol ON tbsg14_perfil (sg14id_sol);
CREATE INDEX idx_tbsg02_id_perfil ON tbsg02_aplicacao (sg02id_perfil);

COMMIT;
