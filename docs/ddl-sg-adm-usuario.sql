BEGIN;
CREATE UNIQUE INDEX idx_sg23_key1_novo
    ON public.tbsg23_login (sg23id_usu);
DROP INDEX public.idx_sg23_key1;
ALTER INDEX public.idx_sg23_key1_novo
    RENAME TO idx_sg23_key1;
COMMIT;

CREATE TABLE tbsg_adm_usuario (
                                  id_usuario bigint PRIMARY KEY REFERENCES tbsg23_login (sg23id_usu) ON DELETE CASCADE
);
