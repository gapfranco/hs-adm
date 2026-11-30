package store

// Nomes das tabelas que o ERP/DBA cria. O serviço não aplica DDL.

const (
	TableTbsg23Login     = "tbsg23_login"
	TableTbsgAdmUsuario  = "tbsg_adm_usuario"
	TableTbsg20Solucao   = "tbsg20_solucao"
	TableTbsg14Perfil    = "tbsg14_perfil"
	TableTbsg02Aplicacao = "tbsg02_aplicacao"
	TableTbsg07MovAcesso = "tbsg07_mov_acesso"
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

const (
	ColSg07ID      = "sg07id"
	ColSg07IDSol   = "sg07id_sol"
	ColSg07IDUsu   = "sg07id_usu"
	ColSg07DtSaida = "sg07dtsaida"
	ColSg07HhSaida = "sg07hhsaida"
	ColSg07Token   = "sg07token"
)
