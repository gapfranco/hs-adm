# HS-ADM

Serviço web da solução ERP `HS/ADM`. Usa a mesma interface visual do HS-Acesso e do HS-Financ, mas o acesso é feito só por e-mail e senha: não há entrada por SSO. A página inicial mostra o nome e a descrição da solução no ERP. A sessão administrativa tem escopo global.

## Configuração

Copie `.env.example` para `.env` e preencha `DATABASE_URL` com a conexão do PostgreSQL do ERP. Variáveis já exportadas têm precedência sobre o arquivo.

- `HTTP_ADDR` tem padrão `:4003`.
- `COOKIE_SECURE=true` ativa cookies seguros para ambientes HTTPS. No HTTP local, deixe vazio ou use `false`.
- `DATABASE_SSLMODE` substitui o modo SSL da URL. `DATABASE_CA_CERT` aceita o PEM da autoridade em `verify-ca` ou `verify-full`.
- `NOME_EMPRESA` define o nome exibido no login.

## Primeiro acesso administrativo

1. Antes de subir o serviço, o ERP ou DBA aplica [docs/ddl-sg-adm-usuario.sql](docs/ddl-sg-adm-usuario.sql) no mesmo schema de `tbsg23_login`, concede `SELECT` na nova tabela ao usuário de banco do `hs-adm` e cadastra a solução `HS/ADM` em `tbsg20_solucao`.
2. Para autorizar um administrador, insira em `tbsg_adm_usuario.id_usuario` o `sg23id_usu` da conta do ERP. Revise nominalmente os usuários com vínculos antigos do `HS/ADM` antes de conceder a autorização global.
3. O administrador entra em `/login` com o e-mail e a senha do ERP. O primeiro acesso funciona antes do cadastro de grupos, empresas ou filiais.

A senha é verificada com Argon2id. O `HS/ADM` verifica a autorização a cada novo login. Para revogar novos acessos, remova a linha do usuário da `tbsg_adm_usuario`. As sessões abertas expiram em até 24 horas ou quando o serviço reinicia. Os cookies do serviço são `hsadm_session` e `hsadm_csrf`. Os vínculos operacionais de outras soluções são cadastrados na `tbsg24_login_usu`.

## Soluções, perfis e aplicações

Abra `/solucoes` para cadastrar soluções e manter os perfis vinculados. As listas mostram 15 registros por página. Depois de salvar uma nova solução, a tela de alteração permite incluir seus perfis. O nome `HS/ADM` identifica a solução administrativa e é protegido contra alteração e exclusão.

Na edição do perfil, o grid de aplicações mostra 10 registros por página. O grid de `/acessos` mostra 6 registros por página, com controle de paginação completo (Primeira, Anterior, números em janela deslizante, Próxima e Última, mais "Página X de Y" e o total de registros), e o filtro (grupo, empresa, filial, solução e perfil) fica guardado na sessão do usuário: vale ao trocar de página, ao voltar de incluir, alterar ou excluir e ao reabrir a tela, até ele escolher outro filtro ou clicar em Limpar. A ordenação também vale em todas as páginas. Ali é possível incluir, alterar e excluir as aplicações vinculadas ao perfil.

O usuário de banco do serviço precisa de `SELECT`, `INSERT`, `UPDATE` e `DELETE` em `tbsg20_solucao`, `tbsg14_perfil` e `tbsg02_aplicacao` para a manutenção. A inclusão usa os IDs gerados pelo PostgreSQL. Se `sg20id_sol` ainda não tem geração automática, o DBA pode aplicar [docs/ddl-id-solucao.sql](docs/ddl-id-solucao.sql) no schema do ERP. A migração inicia a sequência acima dos IDs cadastrados. As inclusões do ERP também devem usar o gerador para manter a sequência alinhada.

O menu carrega os vínculos do ERP a cada página autenticada. O perfil é vinculado à solução por `tbsg14_perfil.sg14id_sol` e a aplicação ao perfil por `tbsg02_aplicacao.sg02id_perfil`. A aplicação aparece quando `sg02habilitado = 1`. O campo **Rota** grava `sg02rota_web` e aceita caminhos internos como `/solucoes`. Aplicações com rota em branco abrem a página de função ainda em desenvolvimento.

## Subir localmente

```sh
make build
./build/hs-adm
```

Acesse `http://localhost:4003`. O build gera e incorpora o CSS Tailwind ao binário. `GET /healthz` indica que o servidor HTTP está respondendo.

## Testes

Execute `make test`. Para executar também os testes de integração, use dois bancos PostgreSQL isolados de teste em `TEST_DATABASE_URL` e `TEST_DATABASE_URL_EMPTY`. Os testes recriam as tabelas no primeiro banco a partir de [docs/ddl-provisorio.sql](docs/ddl-provisorio.sql) e [docs/ddl-sg-adm-usuario.sql](docs/ddl-sg-adm-usuario.sql) e verificam o comportamento do serviço diante do segundo banco vazio. O serviço verifica o schema na inicialização. O ERP ou DBA é responsável pelo schema e pelos cadastros.
