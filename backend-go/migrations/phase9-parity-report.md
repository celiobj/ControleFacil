# Revisão de paridade e operação local — Fase 9

## Resultado

A comparação normalizada encontrou as **58 rotas de negócio** do
`API_CONTRACTS.md` nos dois backends: 58 rotas NestJS e 58 rotas Go
correspondentes. Não foi identificada rota de contrato ausente no Go. O Go
registra uma rota adicional, `POST /operations/renovations`, já autorizada
como compatibilidade para o caminho usado pelo frontend.

Esta revisão não encontrou campo de request/response ou comportamento de
negócio documentado faltando no Go. A evidência de comportamento é composta
pelos testes atuais e pelas comparações runtime específicas das fases
anteriores; esta fase não repetiu todos os fluxos autenticados de escrita das
58 rotas em um único harness.

## Matriz de rotas

As contagens abaixo somam as 58 linhas da tabela de rotas do contrato. Os
parâmetros de query permanecem descritos no contrato e não são tratados como
parte do caminho ao comparar registros de rota.

| Domínio | Qtde. | Rotas do contrato | NestJS | Go |
|---|---:|---|---|---|
| Autenticação | 2 | `POST /auth/login`; `POST /auth/register` | Presente | Presente |
| Usuários | 4 | `GET /users`; `PATCH /users/:id`; `PATCH /users/:id/password`; `DELETE /users/:id` | Presente | Presente |
| Imóveis | 6 | `GET /properties`; `POST /properties`; `GET/PATCH/DELETE /properties/:id`; `POST /properties/import/caixa/text` | Presente | Presente |
| Aquisições | 4 | `GET /acquisitions` (filtro `propertyId`); `GET /acquisitions/:id`; `POST /acquisitions`; `PATCH /acquisitions/:id` | Presente | Presente |
| Despesas | 4 | `GET /expenses` (filtro `propertyId`); `POST /expenses`; `PATCH /expenses/:id/status`; `DELETE /expenses/:id` | Presente | Presente |
| Reformas | 2 | `GET /renovations` (filtro `propertyId`); `POST /renovations` | Presente | Presente |
| Leilões | 2 | `GET /auctions`; `POST /auctions` | Presente | Presente |
| Vendas | 2 | `GET /sales`; `POST /sales` | Presente | Presente |
| Parceiros | 4 | `GET /partners` (filtros `type`, `search`); `POST /partners`; `PATCH /partners/:id`; `DELETE /partners/:id` | Presente | Presente |
| Dashboard e relatórios | 4 | `GET /dashboard`; `GET /reports/profit`; `GET /reports/expenses`; `GET /reports/profit.csv` | Presente | Presente |
| Financeiro por imóvel | 1 | `GET /properties/:propertyId/financial` | Presente | Presente |
| Documentos | 5 | `GET/POST /properties/:propertyId/documents`; `GET /documents/:id/download`; `PATCH/DELETE /documents/:id` | Presente | Presente |
| Eventos | 2 | `GET/POST /properties/:propertyId/events` | Presente | Presente |
| Checklist | 3 | `GET /properties/:propertyId/checklist`; `POST /properties/:propertyId/checklist/items`; `PATCH /checklist/items/:itemId` | Presente | Presente |
| Regularização | 6 | `GET/POST /properties/:propertyId/regularization`; `PATCH /regularization/:id`; `GET/POST /properties/:propertyId/regularization/tasks`; `PATCH /regularization/tasks/:id` | Presente | Presente |
| Posse | 3 | `GET/POST /properties/:propertyId/possession`; `PATCH /possession/:id` | Presente | Presente |
| Cenários | 4 | `GET/POST /properties/:propertyId/scenarios`; `PATCH/DELETE /scenarios/:id` | Presente | Presente |
| **Total** | **58** |  | **58** | **58** |

### Rotas auxiliares fora da tabela

- `POST /operations/renovations`: existe somente no Go, com a mesma
  autenticação e implementação de `POST /renovations`. O contrato registra
  que o frontend usa esse caminho, embora o NestJS exponha somente
  `/renovations`. A divergência preexistente foi mantida sem alterar o NestJS
  nem o frontend.
- O bootstrap NestJS também publica Swagger em `/docs` e `/docs-json`; não são
  rotas de negócio listadas no contrato e não há equivalente Swagger no Go.
  CORS/preflight e conteúdo estático servido pelo NestJS também são
  comportamentos fora do inventário da API.

## Campos e comportamentos revisados

- Filtros de lista permanecem nos handlers: imóveis (`city`, `neighborhood`,
  `status`, `type`, paginação), aquisições/despesas/reformas (`propertyId`) e
  parceiros (`type`, `search`).
- Autenticação JWT e formato geral de erros seguem o NestJS; não há
  autorização por papel em nenhum dos dois backends.
- Os contratos de enums, datas e valores Decimal, defaults e campos
  opcionais descritos nos DTOs foram mantidos. As comparações runtime
  anteriores cobrem fluxos de aquisições/parceiros/leilões, despesas/reformas/
  vendas, cálculos/cenários, dashboard/relatórios, documentos e
  eventos/checklist/regularização/posse.
- Permanecem comportamentos existentes, não lacunas introduzidas pelo Go:
  a exclusão de documento pode deixar a linha sem arquivo se a exclusão no
  banco falhar; a ordem das linhas CSV não é definida pelo NestJS; e não há
  autorização por papel.

## Launcher local

Os scripts
[`start-migration-backends.ps1`](../../scripts/start-migration-backends.ps1) e
[`stop-migration-backends.ps1`](../../scripts/stop-migration-backends.ps1)
foram executados com sucesso.

- NestJS: `127.0.0.1:3330`; Go: `127.0.0.1:3332`, em container Docker
  `golang:1.24`.
- A política de Controle de Aplicativo bloqueou a execução de um binário Go
  temporário no host Windows. O launcher executa o Go no container Docker
  isolado, sem contornar essa política.
- Exige duas URLs PostgreSQL diferentes, loopback e com database terminado em
  `_test`, além de segredo JWT temporário com pelo menos 32 caracteres.
- Usa `APP_ENV=local`, não carrega arquivos `.env`, mantém bancos e diretórios
  de upload separados e monta no container Go somente o código Go, as
  migrações Prisma e o diretório de uploads temporário.
- Não inicia o frontend, não executa migrações nem ativa o Go como API padrão.
  O launcher recusou corretamente uma configuração que apontava as duas APIs
  para o mesmo banco.
- A prontidão foi confirmada com `GET /users` retornando `401` sem token em
  cada backend. Um sweep adicional enviou requisições sem credenciais a todas
  as 56 rotas protegidas e `{}` às duas rotas públicas; não houve `404`,
  divergência de status público ou outra falha. O alias respondeu `404` no
  NestJS e `401` no Go, como esperado.
- O script de parada removeu os processos/contêiner e arquivos temporários;
  as portas `3330` e `3332` ficaram fechadas.

## Verificações

| Verificação | Resultado |
|---|---|
| `npm run build` no backend NestJS | Passou |
| `npm test -- --runInBand` | 11 suítes, 30 testes passaram |
| `go build ./...` e `go vet ./...` | Passaram no Windows |
| Go: pacotes exceto `internal/documents`, incluindo `migrations` com PostgreSQL | Passaram no Windows contra banco descartável |
| `go test ./internal/documents -count=1` | Passou em Linux |
| Comparação normalizada contrato ↔ rotas NestJS/Go | 58/58 em ambos; nenhuma rota de contrato ausente |
| Probe HTTP de autenticação | 56 rotas protegidas x 2 APIs e 2 rotas públicas x 2 APIs; sem divergências |
| Start/stop isolado dos backends | Passou; portas e temporários limpos |

Uma tentativa de `go test ./...` no Windows falhou somente porque a política de
permissões do sistema não permite criar o symlink usado por
`TestStorageRejectsTraversalAndSymlinkEscape`. O pacote de documentos passou
em Linux, onde o teste pode criar symlinks; os demais pacotes e a integração
PostgreSQL passaram no Windows. Nenhum teste usou dados persistentes.

## Limites e próxima decisão

- A revisão de rotas e a varredura de autenticação foram completas, mas os
  fluxos autenticados de criação/atualização não foram repetidos para cada
  rota nesta fase; a evidência está nos testes e comparações runtime
  específicas das fases anteriores.
- Não foi feito teste de navegador nem alteração de frontend.
- A Fase 10 não foi iniciada. Qualquer preparação de troca ou mudança de API
  padrão aguarda decisão explícita do usuário.
