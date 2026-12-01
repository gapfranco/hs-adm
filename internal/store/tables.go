package store

// Nomes das tabelas que o ERP/DBA cria. O serviço não aplica DDL.

const (
	TableTbsg23Login     = "tbsg23_login"
	TableTbsgAdmUsuario  = "tbsg_adm_usuario"
	TableTbsg20Solucao   = "tbsg20_solucao"
	TableTbsg14Perfil    = "tbsg14_perfil"
	TableTbsg02Aplicacao = "tbsg02_aplicacao"
	SolucaoHSADM         = "HS/ADM"
)

const (
	ColSg23IDUsu      = "sg23id_usu"
	ColSg23Email      = "sg23email"
	ColSg23Senha      = "sg23senha"
	ColSgAdmIDUsuario = "id_usuario"
	ColSg20IDSol      = "sg20id_sol"
	ColSg20DescrSol   = "sg20descr_sol"
)
