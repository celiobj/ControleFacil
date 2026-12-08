# Estado da migração do backend

## Objetivo e limites

O backend Go foi desenvolvido em paralelo ao NestJS para permitir uma migração
gradual. A Fase 11 ativou o Go no alvo PRD deste ambiente; a Fase 10 continua
oferecendo um modo explícito e isolado de teste, sem mudar os builds normais do
frontend. Os contratos inventariados estão em
[`../docs/API_CONTRACTS.md`](../docs/API_CONTRACTS.md).

## Situação das fases

| Fase | Escopo | Situação |
|---|---|---|
| 1 | Base Go, configuração, autenticação, usuários e runner PostgreSQL | Implementada e validada |
| 2 | Imóveis, importação CAIXA, status, histórico, prazos e checklist inicial | Implementada e validada |
| 3 | Aquisições, parceiros e leilões | Implementada, validada e aprovada pelo usuário |
| 4 | Despesas, reformas e vendas | Implementada, validada e aprovada pelo usuário |
| 5 | Serviço financeiro e cenários de venda | Implementada, validada e aprovada pelo usuário |
| 6 | Dashboard, relatórios e exportação CSV | Implementada e validada |
| 7 | Documentos, upload, download e arquivos | Implementada e validada |
| 8 | Eventos, checklists completos, regularização e posse | Implementada, validada e aprovada |
| 9 | Paridade completa e operação local | Implementada e validada; [relatório](phase9-parity-report.md) |
| 10 | Preparação reversível para troca em ambiente de teste | Implementada e validada; [relatório](phase10-test-validation-report.md); NestJS permanece padrão |
| 11 | Ativação em ambiente escolhido e eventual encerramento do NestJS | Go ativado em PRD; validação e rollback em [relatório](phase11-activation-report.md) |

As Fases 1–11 foram implementadas e validadas dentro dos escopos autorizados.
O Go atende PRD em `:3000` e o frontend em `:4173`; HML não foi acessado. Nenhuma
migração foi executada em PRD/HML. Consulte o [relatório da Fase 11](phase11-activation-report.md)
para validações e rollback.

## Operação local em paralelo

`scripts/start-migration-backends.ps1` inicia somente os backends NestJS e Go
(Go em um container Docker isolado), em `127.0.0.1:3330` e `127.0.0.1:3332`.
O launcher exige duas URLs PostgreSQL
diferentes, ambas locais e com nome terminado em `_test`, além de
`MIGRATION_TEST_JWT_SECRET` (mínimo de 32 caracteres). Os processos usam
`APP_ENV=local`, diretórios de upload separados em `%TEMP%` e não carregam
arquivos `.env.prd`, `.env.hml` ou `.env`.

O launcher compila os dois backends, não executa migrações, não inicia o
frontend e confirma que cada rota protegida responde `401` sem token antes de
retornar sucesso. Prepare o schema somente nos bancos descartáveis fornecidos
ao launcher. Para encerrar os processos e remover logs e arquivos temporários,
execute `scripts/stop-migration-backends.ps1`. Os ambientes PRD e
HML continuam exclusivamente nos scripts já existentes e não são iniciados
por esse fluxo.

## Fase 10 — frontend de teste reversível

`scripts/start-phase10-test.ps1` cria um PostgreSQL `postgres:16` descartável
com armazenamento `tmpfs`, dois bancos `_test` separados, aplica as migrações
somente nesses bancos e inicia os dois backends. O script exige que a imagem já
esteja disponível localmente; não baixa imagens automaticamente. O frontend de
teste roda isolado em `127.0.0.1:5174`; NestJS e Go permanecem em
`127.0.0.1:3330` e `127.0.0.1:3332`. Os backends usam `APP_ENV=local` e pastas
de upload separadas. A configuração Vite de Fase 10 não carrega arquivos
`.env`; os destinos são fixados pelo processo de teste.

Inicie apontando para NestJS (padrão do teste):

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\start-phase10-test.ps1 -ApiTarget nestjs
```

Para alternar o frontend sem reiniciar os backends nem o PostgreSQL:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\stop-phase10-test-frontend.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\start-phase10-test-frontend.ps1 -ApiTarget go
```

Retorne ao NestJS repetindo o procedimento com `-ApiTarget nestjs`. O modo de
teste exibe o destino no login, oculta o seletor PRD/HML e usa uma chave de
token `localStorage` separada por backend. O modo só é habilitado com
`--mode phase10`; `npm run dev --prefix frontend` e os builds de produção
mantêm o comportamento normal.

Rollback completo:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\stop-phase10-test.ps1
```

Esse comando encerra somente os processos registrados da Fase 10, remove o
container PostgreSQL temporário (e seus dados `tmpfs`) e apaga logs e uploads
de teste. Não altera configurações PRD/HML, frontend padrão, publicação ou
migrações de ambientes persistentes.

## Fase 11 — ativação PRD

O launcher `scripts\start-prd.cmd` ativa a API Go em `0.0.0.0:3000` com
`APP_ENV=prd` e serve o build normal do frontend em `0.0.0.0:4173`. O
`scripts\start-production.cmd` delega ao mesmo launcher. O processo Go carrega
`backend\.env.prd`; nenhum segredo ou valor de conexão é copiado para os
scripts. A inicialização valida `GET /users` sem token (`401`) e a página do
frontend (`200`). Ela não executa migrações nem cria dados de teste.

Para voltar ao NestJS, primeiro pare somente os processos registrados do Go e
do frontend, depois inicie o launcher de rollback:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\stop-go-prd.ps1
scripts\start-prd-nestjs.cmd
```

O rollback não foi executado nesta ativação; detalhes e evidências estão no
[relatório da Fase 11](phase11-activation-report.md).

## Implementado

- **Fase 1:** estrutura do serviço Go, executáveis separados para API e
  migrações, configuração PostgreSQL/JWT e ambientes `prd`/`hml`. As portas
  padrão Go (`3002`/`3003`) não conflitam com as portas NestJS (`3000`/`3001`).
  Rotas de autenticação (`POST /auth/login`, `POST /auth/register`) e usuários
  (`GET /users`, `PATCH /users/:id`, `PATCH /users/:id/password`,
  `DELETE /users/:id`) usam as tabelas existentes. Senhas são armazenadas com
  bcrypt; JWT Bearer tem validade de oito horas; erros seguem o formato NestJS.
- **Fase 2:** imóveis com listagem, paginação, filtros, consulta, criação,
  atualização e remoção lógica; parser de texto CAIXA; códigos `CF-####`;
  checklist inicial de 56 itens; histórico e eventos de status; cancelamento
  de negociações vencidas na inicialização e periodicamente.
- **Fase 3:** aquisições (`GET/POST /acquisitions`, consulta por ID e
  atualização parcial), parceiros (CRUD e filtros) e leilões (`GET/POST
  /auctions`, upsert por imóvel). Os fluxos verificam tipos de parceiro,
  normalizam campos opcionais vazios, mantêm os formatos Decimal/DataTime do
  Prisma e atualizam status, histórico e evento do imóvel transacionalmente.
  Cada upsert de leilão registra `ARREMATACAO`; histórico de status só é
  adicionado quando o status muda.
- **Fase 4:** despesas (`GET/POST /expenses`, atualização de status e remoção),
  reformas (`GET/POST /renovations`) e vendas (`GET/POST /sales`, upsert por
  imóvel). Foram preservados filtros, relações, valores Decimal, datas,
  enums/defaults e validações de tipo de empreiteira/comprador. A venda
  atualiza o imóvel para `VENDIDO` e grava histórico apenas na transição,
  além de registrar evento `VENDA` em cada upsert, dentro da transação.

  **Compatibilidade de caminho para reformas:** o frontend
  `PropertyOperationTab.tsx` envia `POST /operations/renovations`, enquanto o
  NestJS atual expõe `POST /renovations` sem prefixo global. Conforme
  autorização explícita do usuário, o Go expõe ambos os caminhos de POST com
  a mesma autenticação, handler, serviço/repositório e contrato. NestJS e
  frontend não foram alterados.

**Fase 5:** `GET /properties/:propertyId/financial` consolida os custos e
resultado financeiro; cenários de venda oferecem listagem, criação,
atualização, exclusão e seleção transacional. Foram preservadas as regras
observadas no NestJS: aquisição efetiva sobrepõe valor do leilão; todas as
despesas entram no custo, inclusive `PENDENTE`; reforma soma `actualAmount`,
enquanto apenas `PLANEJADA` soma `plannedAmount` ao custo previsto; lucro e ROI
usam o custo realizado. Cenários preferem corretagem explícita, caso
informada, ou calculam percentual arredondado a duas casas; ROI de cenário é
arredondado a quatro casas e fica zero sem capital investido. Criar/selecionar
um cenário `SELECTED` rebaixa os demais selecionados do imóvel para `ACTIVE`
na mesma transação.

**Fase 6:** `GET /dashboard` e `GET /reports/profit` retornam o mesmo resumo
financeiro, com imóveis cancelados excluídos, contagens por status, operações,
lucro realizado e projeção conservadora com fallback de avaliação pelas notas
ou pelo leilão. `GET /reports/expenses` agrupa por categoria e status,
preservando a forma Prisma (`_sum.amount` como string decimal e `_count.id`).
`GET /reports/profit.csv` exporta os campos e cabeçalho atuais em CSV
UTF-8 separado por ponto e vírgula, com o nome `relatorio-lucro.csv`. Todas as
rotas exigem JWT. O frontend permaneceu inalterado; a tela de relatórios
continua usando o NestJS e seu botão de exportação ainda não tem handler de
download.

**Fase 7:** as cinco rotas autenticadas de documentos reproduzem listagem por
`uploadedAt`, upload multipart, download binário, atualização parcial de
metadados e remoção. O Go aceita os mesmos tipos de arquivo/MIME arbitrários,
sanitiza o nome original, grava nomes UUID dentro de `UPLOAD_DIR` usando
operações confinadas por `os.Root`, mantém metadados e enums, e aplica o limite
compatível com o Multer atual (tamanho igual ou superior a 25 MiB retorna 413).
Upload grava primeiro o arquivo e remove-o se a criação no banco falhar; delete
remove primeiro o arquivo e então a linha, preservando o resultado observado
quando a exclusão no banco falha. Não houve alteração de frontend ou schema.

**Fase 8:** as rotas autenticadas de eventos, checklist, regularização e posse
reutilizam as tabelas e enums Prisma existentes. A timeline lista por
`occurredAt`/`createdAt` decrescentes, projeta o autor e registra o usuário do
JWT; transições de status continuam gravando histórico e evento. O checklist
reconcilia os 56 itens padrão sem remover itens existentes, mantém aliases de
categoria/título, valida responsáveis ativos e calcula progresso excluindo
`NAO_APLICAVEL` do denominador. Regularização faz upsert, reconcilia 14 tarefas
padrão sem apagar tarefas atuais, mantém relações e custo Decimal, e registra
`completedAt` nas transições. Posse faz upsert por imóvel e inclui alerta
somente para ocupação `OCCUPIED`. Nenhuma migração de schema ou alteração no
frontend foi necessária.

As fases 1–8 reutilizam o schema e as migrações Prisma existentes. Nenhuma
tabela de negócio foi renomeada ou recriada e não foi necessária migração SQL
nova. A Fase 4 não alterou cálculos financeiros; a Fase 5 implementa os
cálculos reutilizando as tabelas atuais, sem mudança do schema. A Fase 6
também não alterou o schema.

## Runner de migrações PostgreSQL

O runner em `runner.go` lê as migrações versionadas em
`backend/prisma/migrations` e reutiliza `_prisma_migrations`. Ele obtém um
advisory lock, compara checksums SHA-256, ignora migrações já concluídas e
interrompe em estados inconsistentes (checksum divergente, migração incompleta,
lacunas ou histórico sem arquivo correspondente). Também recusa aplicar um
histórico vazio quando encontra tabelas da aplicação sem histórico Prisma.

O teste de integração exige `GO_TEST_DATABASE_URL`, valida um alvo PostgreSQL
local cujo nome contém `test`, aplica as migrações em banco vazio e executa
novamente o runner para confirmar que o histórico não muda. No schema isolado,
exercita usuários, imóveis e módulos das Fases 3–8: persistência,
relações, filtros, upsert de leilão e venda, efeitos no imóvel/histórico/
eventos, despesas, reformas, dashboard, relatórios agrupados, documentos,
metadados, operações de arquivo e efeitos de falha entre banco e armazenamento,
checklists, tarefas de regularização, posse, timeline, transições e relações
com `ON DELETE SET NULL`. Os dados de teste são removidos por limpeza com
cascata; os arquivos usam diretórios temporários.

## Validação concluída

Os testes que o Windows bloqueou pela política de Controle de Aplicativo foram
executados em um container Linux autorizado (`golang:1.24`), ligado a um
PostgreSQL 16 descartável com armazenamento `tmpfs`. O alvo foi criado para
teste e destruído ao final. `GO_TEST_DATABASE_URL` existiu apenas no ambiente
local desse container; seu valor e as credenciais sintéticas não foram
registrados neste documento. Nenhum banco PRD/HML nem PostgreSQL persistente
foi acessado.

| Verificação | Resultado |
|---|---|
| `go test ./... -count=1` | Exit code 0; todos os pacotes passaram, incluindo a integração em PostgreSQL descartável e a segunda execução do runner no banco já migrado. |
| `go vet ./...` | Exit code 0 |
| `go build ./...` | Exit code 0 |
| Testes direcionados NestJS de aquisições, DTO, parceiros e operações | 4 suítes, 11 testes passaram |
| Testes direcionados NestJS financeiros e cenários | 2 suítes, 6 testes passaram |
| `npm test -- --runInBand src/dashboard/dashboard.service.spec.ts` | 1 suíte, 2 testes passaram |
| `npm run build` no NestJS | Exit code 0 |
| Comparação HTTP da Fase 3 | Passou; detalhes em [runtime-validation-report.md](runtime-validation-report.md) |
| Comparação HTTP da Fase 4 | Passou; detalhes em [phase4-runtime-validation-report.md](phase4-runtime-validation-report.md) |
| Comparação HTTP da Fase 5 | Passou para cálculos financeiros, fallback de aquisição e cenários de venda; resumo acima |
| Comparação HTTP da Fase 6 | Passou para dashboard, lucro, grupos de despesas e CSV; detalhes em [phase6-runtime-validation-report.md](phase6-runtime-validation-report.md) |
| Testes direcionados NestJS de documentos | 1 suíte, 2 testes passaram |
| Comparação HTTP da Fase 7 | Passou para upload, listagem, metadados, download, remoção, limite de tamanho, caminhos e falhas banco/armazenamento; detalhes em [phase7-runtime-validation-report.md](phase7-runtime-validation-report.md) |
| Testes direcionados NestJS de checklist e regularização | 2 suítes, 2 testes passaram |
| Comparação HTTP da Fase 8 | Passou para eventos, checklist, regularização, posse, relações, transições, histórico, autenticação e validação de enums/assignees; detalhes em [phase8-runtime-validation-report.md](phase8-runtime-validation-report.md) |
| `go test ./... -count=1` da Fase 8 | Exit code 0 em container Linux Go 1.24 com PostgreSQL 16 descartável e vazio; integração também validou reconciliação, transições, relações e histórico. |
| `go vet ./...` e `go build ./...` da Fase 8 | Exit code 0 em container Linux Go 1.24. |
| Build/vet e compilação de testes no Windows | Passaram; a execução dos binários de teste no Windows continuou bloqueada pela política de Controle de Aplicativo. |

A comparação HTTP da Fase 3 validou registro/login NestJS e aceitação do mesmo
JWT pelo Go, normalização de campos vazios de parceiro, criação e serialização
de aquisição (Decimal e datas), conflito de aquisição duplicada, criação/
upsert de leilão, parceiro inválido e leitura do imóvel após a transição para
`ARREMATADO`. A comparação da Fase 4 validou despesas, reformas e vendas,
incluindo a rota de compatibilidade de reformas. Ambas usaram PostgreSQL
descartável, encerraram as APIs e removeram o container ao final. As rotas
protegidas sem credenciais responderam `401`, como esperado.

Na Fase 5, a comparação autenticada em runtime usou o mesmo PostgreSQL
descartável para dados equivalentes nas APIs NestJS e Go. Comparou os dez
campos financeiros em imóvel com aquisição, despesas pendentes/efetivadas,
reformas planejadas/concluídas e venda; imóvel sem aquisição com fallback do
leilão; e imóvel com valores zerados. Também comparou corretagem percentual e
fixa, lucro/ROI de cenários e as transições transacionais de `SELECTED`.

Os testes Jest do NestJS são unitários com dependências simuladas; os fluxos
runtime das Fases 5–8 também foram comparados com persistência real no banco
descartável. A comparação da Fase 7 usou a mesma pasta temporária para as duas
APIs e cobriu a falha de criação no banco e a falha de remoção da linha após a
exclusão do arquivo. As comparações não validam a interface React nem os
módulos das fases futuras.

## Escopo restante

A ativação da Fase 11 foi concluída em PRD e aguarda revisão do usuário. Nenhuma
fase posterior foi iniciada; HML não foi acessado e nenhuma migração foi
executada em ambientes persistentes.
